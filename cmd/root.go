package cmd

import (
    "context"
    "encoding/json"
    "fmt"
    "os"
    "time"

    "github.com/spf13/cobra"
    "orchestrator/internal/detector"
    "orchestrator/internal/executor"
    "orchestrator/internal/logger"
    "orchestrator/pkg/types"
)

var (
    manifestPath   string
    dryRun         bool
    logJSON        bool
    androidSerial  string
    androidConnect string
)

var rootCmd = &cobra.Command{
    Use:   "orchestrator",
    Short: "Universal package orchestrator for Windows/Linux/Android",
    RunE: func(cmd *cobra.Command, args []string) error {
        return run()
    },
}

func Execute() {
    if err := rootCmd.Execute(); err != nil {
        os.Exit(1)
    }
}

func init() {
    rootCmd.Flags().StringVarP(&manifestPath, "manifest", "m", "manifests/default.json", "Path to manifest JSON")
    rootCmd.Flags().BoolVar(&dryRun, "dry-run", false, "Validate manifest without installing")
    rootCmd.Flags().BoolVar(&logJSON, "json", false, "Output logs in JSON format")
    rootCmd.Flags().StringVar(&androidSerial, "android-serial", "", "Android device serial (or IP:PORT for Wi-Fi)")
    rootCmd.Flags().StringVar(&androidConnect, "android-connect", "", "Connect to Android device via Wi-Fi (IP:PORT)")
}

func run() error {
    log := logger.NewLogger(!logJSON)

    // 1. Определяем платформу
    platform, err := detector.Detect()
    if err != nil {
        log.Log(logger.Error, "Failed to detect platform", map[string]string{"error": err.Error()})
        return err
    }
    log.Log(logger.Info, fmt.Sprintf("Detected platform: %s", platform.String()), nil)

    // 2. Проверяем возможности
    caps := detector.CheckCapabilities(platform)
    log.Log(logger.Info, "Capabilities", map[string]string{
        "winget": fmt.Sprintf("%v", caps.WinGet),
        "apt":    fmt.Sprintf("%v", caps.Apt),
        "pacman": fmt.Sprintf("%v", caps.Pacman),
        "adb":    fmt.Sprintf("%v", caps.ADB),
    })

    // 3. Обрабатываем Wi-Fi подключение для Android
    if androidConnect != "" {
        log.Log(logger.Info, "Connecting to Android via Wi-Fi", map[string]string{
            "address": androidConnect,
        })

        tempMgr := executor.NewAndroidManager(androidConnect, log)
        ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
        defer cancel()

        if err := tempMgr.Connect(ctx); err != nil {
            log.Log(logger.Error, "Wi-Fi connection failed", map[string]string{"error": err.Error()})
            return err
        }
        defer tempMgr.Disconnect(ctx)

        androidSerial = androidConnect
        log.Log(logger.Info, "Wi-Fi connection successful", map[string]string{
            "serial": androidConnect,
        })
    }

    // 4. Читаем манифест
    data, err := os.ReadFile(manifestPath)
    if err != nil {
        log.Log(logger.Error, "Failed to read manifest", map[string]string{"error": err.Error()})
        return err
    }

    var manifest types.Manifest
    if err := json.Unmarshal(data, &manifest); err != nil {
        log.Log(logger.Error, "Invalid manifest JSON", map[string]string{"error": err.Error()})
        return err
    }

    // 5. Проверяем, поддерживается ли ОС
    osSupported := false
    for _, targetOS := range manifest.TargetOS {
        if targetOS == platform.OS || (platform.IsMobile && targetOS == "android") {
            osSupported = true
            break
        }
    }
    if !osSupported {
        log.Log(logger.Warn, "Current OS not in manifest target list", map[string]string{"os": platform.OS})
        return nil
    }

    // 6. Инициализируем фабрику менеджеров
    factory := executor.NewManagerFactory(platform, caps, log)
    if androidSerial != "" {
        factory.SetAndroidSerial(androidSerial)
    }

    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
    defer cancel()

    // 7. Устанавливаем пакеты
    for _, pkg := range manifest.Packages {
        if dryRun {
            log.Log(logger.Info, fmt.Sprintf("[DRY-RUN] Would install: %s (%s)", pkg.Name, pkg.ID), nil)
            continue
        }

        mgr, err := factory.GetManager(pkg)
        if err != nil {
            log.Log(logger.Warn, "Skipping package: no manager available", map[string]string{
                "package": pkg.ID,
                "error":   err.Error(),
            })
            continue
        }

        installed, err := mgr.IsInstalled(ctx, pkg.ID)
        if err != nil {
            log.Log(logger.Warn, "Check installation failed, will attempt install", map[string]string{
                "package": pkg.ID,
                "error":   err.Error(),
            })
        }
        if installed {
            log.Log(logger.Info, fmt.Sprintf("Package already installed: %s", pkg.Name), map[string]string{"package": pkg.ID})
            continue
        }

        log.Log(logger.Info, fmt.Sprintf("Installing: %s", pkg.Name), map[string]string{"package": pkg.ID})
        if err := mgr.Install(ctx, pkg); err != nil {
            log.Log(logger.Error, "Installation failed", map[string]string{
                "package": pkg.ID,
                "error":   err.Error(),
            })
            if pkg.Required {
                return err
            }
        } else {
            log.Log(logger.Info, fmt.Sprintf("Successfully installed: %s", pkg.Name), map[string]string{"package": pkg.ID})
        }
    }

    log.Log(logger.Info, "Orchestration completed", nil)
    return nil
}
