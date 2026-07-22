package executor

import (
    "context"
    "fmt"

    "orchestrator/internal/downloader"
    "orchestrator/internal/logger"
    "orchestrator/pkg/types"
)

type AndroidManagerWithDownloader struct {
    *AndroidManager
    downloader *downloader.APKDownloader
}

func NewAndroidManagerWithDownloader(serial string, log *logger.Logger, d *downloader.APKDownloader) *AndroidManagerWithDownloader {
    return &AndroidManagerWithDownloader{
        AndroidManager: NewAndroidManager(serial, log),
        downloader:     d,
    }
}

// Переопределяем Install для загрузки APK перед установкой
func (a *AndroidManagerWithDownloader) Install(ctx context.Context, pkg types.Package) error {
    apkURL, ok := pkg.Managers["android_apk"]
    if !ok {
        return fmt.Errorf("no android_apk URL for package %s", pkg.ID)
    }

    // Скачиваем APK
    apkPath, err := a.downloader.Download(ctx, apkURL, pkg.ID)
    if err != nil {
        return fmt.Errorf("failed to download APK: %w", err)
    }

    // Создаем копию пакета с локальным путем
    pkgCopy := pkg
    pkgCopy.Managers["android_apk"] = apkPath

    // Вызываем базовый Install
    return a.AndroidManager.Install(ctx, pkgCopy)
}

// Все остальные методы наследуются от AndroidManager
