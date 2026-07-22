package executor

import (
    "context"
    "fmt"

    "orchestrator/internal/detector"
    "orchestrator/internal/downloader"
    "orchestrator/internal/logger"
    "orchestrator/pkg/types"
)

type PackageManager interface {
    Install(ctx context.Context, pkg types.Package) error
    Uninstall(ctx context.Context, id string) error
    Update(ctx context.Context) error
    IsInstalled(ctx context.Context, id string) (bool, error)
}

type ManagerFactory struct {
    platform      *detector.Platform
    caps          *detector.Capabilities
    log           *logger.Logger
    androidSerial string
    apkDownloader *downloader.APKDownloader
}

func NewManagerFactory(p *detector.Platform, c *detector.Capabilities, log *logger.Logger) *ManagerFactory {
    return &ManagerFactory{
        platform: p,
        caps:     c,
        log:      log,
        apkDownloader: downloader.NewAPKDownloader("/tmp/orchestrator_apk_cache", log),
    }
}

func (f *ManagerFactory) SetAndroidSerial(serial string) {
    f.androidSerial = serial
}

// getFirstAndroidDevice находит первое подключенное устройство
func (f *ManagerFactory) getFirstAndroidDevice(ctx context.Context) (string, error) {
    tempMgr := NewAndroidManager("", f.log)
    devices, err := tempMgr.ListDevices(ctx)
    if err != nil {
        return "", fmt.Errorf("failed to list Android devices: %w", err)
    }
    if len(devices) == 0 {
        return "", fmt.Errorf("no Android devices found. Connect a device via USB or Wi-Fi")
    }
    return devices[0], nil
}

func (f *ManagerFactory) GetManager(pkg types.Package) (PackageManager, error) {
    // ANDROID
    if f.platform.IsMobile || f.platform.OS == "android" {
        if !f.caps.ADB {
            return nil, fmt.Errorf("ADB not available")
        }

        // Если серийный номер не указан, ищем устройство
        if f.androidSerial == "" {
            ctx := context.Background()
            serial, err := f.getFirstAndroidDevice(ctx)
            if err != nil {
                return nil, err
            }
            f.androidSerial = serial
            f.log.Log(logger.Info, "Auto-selected Android device", map[string]string{
                "serial": f.androidSerial,
            })
        }

        return NewAndroidManagerWithDownloader(f.androidSerial, f.log, f.apkDownloader), nil
    }

    // WINDOWS
    if f.platform.OS == "windows" {
        if f.caps.WinGet {
            return NewWinGetManager(), nil
        }
        if f.caps.Chocolatey {
            return NewChocoManager(), nil
        }
        return nil, fmt.Errorf("no package manager for Windows")
    }

    // LINUX
    if f.platform.OS == "linux" {
        if f.caps.Apt {
            return NewAptManager(), nil
        }
        if f.caps.Pacman {
            return NewPacmanManager(), nil
        }
        if f.caps.Dnf {
            return NewDnfManager(), nil
        }
        return nil, fmt.Errorf("no package manager for Linux distro: %s", f.platform.Distro)
    }

    return nil, fmt.Errorf("unsupported OS: %s", f.platform.OS)
}
