package detector
import (
    "os/exec"
)
type Capabilities struct {
    WinGet     bool
    Chocolatey bool
    Apt        bool
    Dnf        bool
    Pacman     bool
    ADB        bool
}
func CheckCapabilities(platform *Platform) *Capabilities {
    caps := &Capabilities{}
    if platform.OS == "windows" {
        caps.WinGet = commandExists("winget")
        caps.Chocolatey = commandExists("choco")
    }
    if platform.OS == "linux" {
        caps.Apt = commandExists("apt")
        caps.Dnf = commandExists("dnf")
        caps.Pacman = commandExists("pacman")
    }
    if platform.IsMobile || platform.OS == "android" {
        caps.ADB = commandExists("adb")
    }
    return caps
}
func commandExists(cmd string) bool {
    _, err := exec.LookPath(cmd)
    return err == nil
}
