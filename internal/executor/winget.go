package executor
import (
    "context"
    "fmt"
    "os/exec"
    "strings"
    "orchestrator/pkg/types"
)
type WinGetManager struct{}
func NewWinGetManager() *WinGetManager {
    return &WinGetManager{}
}
func (w *WinGetManager) Install(ctx context.Context, pkg types.Package) error {
    pkgID, ok := pkg.Managers["winget"]
    if !ok {
        return fmt.Errorf("no winget mapping for package %s", pkg.ID)
    }
    cmd := exec.CommandContext(ctx, "winget", "install", "--id", pkgID, "--silent", "--accept-package-agreements", "--accept-source-agreements")
    output, err := cmd.CombinedOutput()
    if err != nil {
        return fmt.Errorf("winget install failed: %s, output: %s", err, string(output))
    }
    if pkg.PostInstall != "" {
        postCmd := exec.CommandContext(ctx, "powershell", "-Command", pkg.PostInstall)
        if out, err := postCmd.CombinedOutput(); err != nil {
            return fmt.Errorf("post-install hook failed: %s, output: %s", err, string(out))
        }
    }
    return nil
}
func (w *WinGetManager) Uninstall(ctx context.Context, id string) error {
    cmd := exec.CommandContext(ctx, "winget", "uninstall", "--id", id, "--silent")
    if _, err := cmd.CombinedOutput(); err != nil {
        return fmt.Errorf("winget uninstall failed: %w", err)
    }
    return nil
}
func (w *WinGetManager) Update(ctx context.Context) error {
    cmd := exec.CommandContext(ctx, "winget", "upgrade", "--all", "--silent")
    if _, err := cmd.CombinedOutput(); err != nil {
        return fmt.Errorf("winget update failed: %w", err)
    }
    return nil
}
func (w *WinGetManager) IsInstalled(ctx context.Context, id string) (bool, error) {
    cmd := exec.CommandContext(ctx, "winget", "list", "--id", id)
    out, err := cmd.CombinedOutput()
    if err != nil {
        if strings.Contains(string(out), "No installed package found") {
            return false, nil
        }
        return false, fmt.Errorf("winget list failed: %w, output: %s", err, string(out))
    }
    return true, nil
}
