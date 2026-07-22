package executor

import (
    "context"
    "fmt"
    "os/exec"
    "orchestrator/pkg/types"
)

type DnfManager struct{}

func NewDnfManager() *DnfManager {
    return &DnfManager{}
}

func (d *DnfManager) Install(ctx context.Context, pkg types.Package) error {
    pkgName, ok := pkg.Managers["dnf"]
    if !ok {
        return fmt.Errorf("no dnf mapping for package %s", pkg.ID)
    }

    cmd := exec.CommandContext(ctx, "sudo", "dnf", "install", "-y", pkgName)
    if _, err := cmd.CombinedOutput(); err != nil {
        return fmt.Errorf("dnf install failed: %w", err)
    }
    return nil
}

func (d *DnfManager) Uninstall(ctx context.Context, id string) error {
    cmd := exec.CommandContext(ctx, "sudo", "dnf", "remove", "-y", id)
    if _, err := cmd.CombinedOutput(); err != nil {
        return fmt.Errorf("dnf remove failed: %w", err)
    }
    return nil
}

func (d *DnfManager) Update(ctx context.Context) error {
    cmd := exec.CommandContext(ctx, "sudo", "dnf", "upgrade", "-y")
    if _, err := cmd.CombinedOutput(); err != nil {
        return fmt.Errorf("dnf upgrade failed: %w", err)
    }
    return nil
}

func (d *DnfManager) IsInstalled(ctx context.Context, id string) (bool, error) {
    cmd := exec.CommandContext(ctx, "rpm", "-q", id)
    if err := cmd.Run(); err != nil {
        return false, nil
    }
    return true, nil
}
