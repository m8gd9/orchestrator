package executor

import (
    "context"
    "fmt"
    "os/exec"
    "orchestrator/pkg/types"
)

type ChocoManager struct{}

func NewChocoManager() *ChocoManager {
    return &ChocoManager{}
}

func (c *ChocoManager) Install(ctx context.Context, pkg types.Package) error {
    pkgName, ok := pkg.Managers["choco"]
    if !ok {
        return fmt.Errorf("no chocolatey mapping for package %s", pkg.ID)
    }

    cmd := exec.CommandContext(ctx, "choco", "install", pkgName, "-y", "--no-progress")
    if _, err := cmd.CombinedOutput(); err != nil {
        return fmt.Errorf("choco install failed: %w", err)
    }
    return nil
}

func (c *ChocoManager) Uninstall(ctx context.Context, id string) error {
    cmd := exec.CommandContext(ctx, "choco", "uninstall", id, "-y")
    if _, err := cmd.CombinedOutput(); err != nil {
        return fmt.Errorf("choco uninstall failed: %w", err)
    }
    return nil
}

func (c *ChocoManager) Update(ctx context.Context) error {
    cmd := exec.CommandContext(ctx, "choco", "upgrade", "all", "-y")
    if _, err := cmd.CombinedOutput(); err != nil {
        return fmt.Errorf("choco upgrade failed: %w", err)
    }
    return nil
}

func (c *ChocoManager) IsInstalled(ctx context.Context, id string) (bool, error) {
    cmd := exec.CommandContext(ctx, "choco", "list", id, "--local-only", "--limit-output")
    output, err := cmd.CombinedOutput()
    if err != nil {
        return false, nil
    }
    return len(output) > 0, nil
}
