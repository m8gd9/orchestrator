package downloader

import (
    "context"
    "fmt"
    "io"
    "net/http"
    "os"
    "path/filepath"
    "strings"
    "time"

    "orchestrator/internal/logger"
)

type APKDownloader struct {
    log      *logger.Logger
    cacheDir string
    client   *http.Client
}

func NewAPKDownloader(cacheDir string, log *logger.Logger) *APKDownloader {
    return &APKDownloader{
        log:      log,
        cacheDir: cacheDir,
        client: &http.Client{
            Timeout: 10 * time.Minute,
        },
    }
}

func (d *APKDownloader) Download(ctx context.Context, url string, packageID string) (string, error) {
    // Создаем директорию кэша
    if err := os.MkdirAll(d.cacheDir, 0755); err != nil {
        return "", fmt.Errorf("failed to create cache dir: %w", err)
    }

    // Генерируем имя файла
    filename := fmt.Sprintf("%s.apk", packageID)
    if strings.Contains(url, "/") {
        parts := strings.Split(url, "/")
        last := parts[len(parts)-1]
        if strings.HasSuffix(last, ".apk") {
            filename = last
        }
    }

    localPath := filepath.Join(d.cacheDir, filename)

    // Проверяем кэш
    if _, err := os.Stat(localPath); err == nil {
        d.log.Log(logger.Info, "APK found in cache", map[string]string{
            "path": localPath,
        })
        return localPath, nil
    }

    d.log.Log(logger.Info, "Downloading APK", map[string]string{
        "url": url,
    })

    req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
    if err != nil {
        return "", fmt.Errorf("failed to create request: %w", err)
    }

    req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")

    resp, err := d.client.Do(req)
    if err != nil {
        return "", fmt.Errorf("download failed: %w", err)
    }
    defer resp.Body.Close()

    if resp.StatusCode != http.StatusOK {
        return "", fmt.Errorf("download failed with status: %s", resp.Status)
    }

    file, err := os.Create(localPath)
    if err != nil {
        return "", fmt.Errorf("failed to create file: %w", err)
    }
    defer file.Close()

    if _, err := io.Copy(file, resp.Body); err != nil {
        return "", fmt.Errorf("download write failed: %w", err)
    }

    d.log.Log(logger.Info, "Download complete", map[string]string{
        "path": localPath,
    })

    return localPath, nil
}
