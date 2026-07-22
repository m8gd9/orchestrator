package executor
import (
    "context"
    "fmt"
    "os/exec"
    "orchestrator/pkg/types"
)
type AptManager struct{}
func NewAptManager() *AptManager {
    return &AptManager{}
}
func (a *AptManager) Install(ctx context.Context, pkg types.Package) error {
    pkgName, ok := pkg.Managers["apt"]
    if !ok {
        return fmt.Errorf("no apt mapping for package %s", pkg.ID)
    }
    updateCmd := exec.CommandContext(ctx, "sudo", "apt", "update")
    if _, err := updateCmd.CombinedOutput(); err != nil {
        return fmt.Errorf("apt update failed: %w", err)
    }
    installCmd := exec.CommandContext(ctx, "sudo", "apt", "install", "-y", pkgName)
    if _, err := installCmd.CombinedOutput(); err != nil {
        return fmt.Errorf("apt install failed: %w", err)
    }
    return nil
}
func (a *AptManager) Uninstall(ctx context.Context, id string) error {
    cmd := exec.CommandContext(ctx, "sudo", "apt", "remove", "-y", id)
    if _, err := cmd.CombinedOutput(); err != nil {
        return fmt.Errorf("apt remove failed: %w", err)
    }
    return nil
}
func (a *AptManager) Update(ctx context.Context) error {
    cmd := exec.CommandContext(ctx, "sudo", "apt", "upgrade", "-y")
    if _, err := cmd.CombinedOutput(); err != nil {
        return fmt.Errorf("apt upgrade failed: %w", err)
    }
    return nil
}
func (a *AptManager) IsInstalled(ctx context.Context, id string) (bool, error) {
    cmd := exec.CommandContext(ctx, "dpkg", "-l", id)
    out, err := cmd.CombinedOutput()
    if err != nil && err.Error() != "exit status 1" {
        return false, fmt.Errorf("dpkg check failed: %w", err)
    }
    return len(out) > 0, nil
}
