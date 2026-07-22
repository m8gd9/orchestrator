package executor

import (
    "context"
    "fmt"
    "os/exec"
    "strings"

    "orchestrator/internal/logger"
    "orchestrator/pkg/types"
)

type AndroidManager struct {
    serial    string
    connected bool
    log       *logger.Logger
    adbPath   string
}

func NewAndroidManager(serial string, log *logger.Logger) *AndroidManager {
    return &AndroidManager{
        serial:  serial,
        log:     log,
        adbPath: "adb",
    }
}

// ListDevices возвращает список всех подключенных Android-устройств
func (a *AndroidManager) ListDevices(ctx context.Context) ([]string, error) {
    cmd := exec.CommandContext(ctx, a.adbPath, "devices")
    output, err := cmd.CombinedOutput()
    if err != nil {
        return nil, fmt.Errorf("adb devices failed: %w", err)
    }

    var devices []string
    lines := strings.Split(string(output), "\n")
    for _, line := range lines {
        line = strings.TrimSpace(line)
        if line == "" || strings.HasPrefix(line, "List of devices") {
            continue
        }
        parts := strings.Fields(line)
        if len(parts) >= 2 && parts[1] == "device" {
            devices = append(devices, parts[0])
        }
    }

    return devices, nil
}

func (a *AndroidManager) Connect(ctx context.Context) error {
    if a.serial == "" {
        return fmt.Errorf("no Android device serial specified")
    }

    // Проверяем, видно ли устройство
    cmd := exec.CommandContext(ctx, a.adbPath, "-s", a.serial, "shell", "echo", "connected")
    output, err := cmd.CombinedOutput()
    if err != nil {
        return fmt.Errorf("device %s not reachable: %w, output: %s", a.serial, err, string(output))
    }

    a.connected = true
    a.log.Log(logger.Info, "Connected to Android device", map[string]string{
        "serial": a.serial,
    })
    return nil
}

func (a *AndroidManager) Disconnect(ctx context.Context) error {
    a.connected = false
    return nil
}

func (a *AndroidManager) Install(ctx context.Context, pkg types.Package) error {
    if !a.connected {
        if err := a.Connect(ctx); err != nil {
            return err
        }
        defer a.Disconnect(ctx)
    }

    apkPath, ok := pkg.Managers["android_apk"]
    if !ok {
        return fmt.Errorf("no android_apk path for package %s", pkg.ID)
    }

    a.log.Log(logger.Info, "Installing APK", map[string]string{
        "package": pkg.ID,
        "path":    apkPath,
        "device":  a.serial,
    })

    cmd := exec.CommandContext(ctx, a.adbPath, "-s", a.serial, "install", "-r", "-d", apkPath)
    output, err := cmd.CombinedOutput()
    if err != nil {
        return fmt.Errorf("ADB install failed: %w, output: %s", err, string(output))
    }

    outputStr := string(output)
    if strings.Contains(outputStr, "Success") {
        a.log.Log(logger.Info, "APK installed successfully", map[string]string{
            "package": pkg.ID,
        })
        return nil
    }

    if strings.Contains(outputStr, "INSTALL_FAILED_ALREADY_EXISTS") {
        a.log.Log(logger.Info, "Package already installed", map[string]string{
            "package": pkg.ID,
        })
        return nil
    }

    return fmt.Errorf("installation failed: %s", outputStr)
}

func (a *AndroidManager) Uninstall(ctx context.Context, id string) error {
    if !a.connected {
        if err := a.Connect(ctx); err != nil {
            return err
        }
        defer a.Disconnect(ctx)
    }

    cmd := exec.CommandContext(ctx, a.adbPath, "-s", a.serial, "uninstall", id)
    output, err := cmd.CombinedOutput()
    if err != nil {
        return fmt.Errorf("ADB uninstall failed: %w, output: %s", err, string(output))
    }

    return nil
}

func (a *AndroidManager) Update(ctx context.Context) error {
    // Android обновляется через install -r
    return nil
}

func (a *AndroidManager) IsInstalled(ctx context.Context, id string) (bool, error) {
    if !a.connected {
        if err := a.Connect(ctx); err != nil {
            return false, err
        }
        defer a.Disconnect(ctx)
    }

    cmd := exec.CommandContext(ctx, a.adbPath, "-s", a.serial, "shell", "pm", "list", "packages", id)
    output, err := cmd.CombinedOutput()
    if err != nil {
        return false, fmt.Errorf("adb pm list failed: %w", err)
    }

    return strings.Contains(string(output), "package:"+id), nil
}
