package executor
import (
    "context"
    "fmt"
    "os/exec"
    "orchestrator/pkg/types"
)
type PacmanManager struct{}
func NewPacmanManager() *PacmanManager {
    return &PacmanManager{}
}
func (p *PacmanManager) Install(ctx context.Context, pkg types.Package) error {
    pkgName, ok := pkg.Managers["pacman"]
    if !ok {
        return fmt.Errorf("no pacman mapping for package %s", pkg.ID)
    }
    updateCmd := exec.CommandContext(ctx, "sudo", "pacman", "-Sy")
    if _, err := updateCmd.CombinedOutput(); err != nil {
        return fmt.Errorf("pacman -Sy failed: %w", err)
    }
    installCmd := exec.CommandContext(ctx, "sudo", "pacman", "-S", "--noconfirm", pkgName)
    if _, err := installCmd.CombinedOutput(); err != nil {
        return fmt.Errorf("pacman install failed: %w", err)
    }
    return nil
}
func (p *PacmanManager) Uninstall(ctx context.Context, id string) error {
    cmd := exec.CommandContext(ctx, "sudo", "pacman", "-R", "--noconfirm", id)
    if _, err := cmd.CombinedOutput(); err != nil {
        return fmt.Errorf("pacman remove failed: %w", err)
    }
    return nil
}
func (p *PacmanManager) Update(ctx context.Context) error {
    cmd := exec.CommandContext(ctx, "sudo", "pacman", "-Syu", "--noconfirm")
    if _, err := cmd.CombinedOutput(); err != nil {
        return fmt.Errorf("pacman upgrade failed: %w", err)
    }
    return nil
}
func (p *PacmanManager) IsInstalled(ctx context.Context, id string) (bool, error) {
    cmd := exec.CommandContext(ctx, "pacman", "-Q", id)
    if err := cmd.Run(); err != nil {
        return false, nil
    }
    return true, nil
}
