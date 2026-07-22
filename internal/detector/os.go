package detector
import (
    "fmt"
    "runtime"
    "strings"

    "github.com/shirou/gopsutil/v4/host"
)
type Platform struct {
    OS           string
    Arch         string
    Distro       string
    DistroVersion string
    IsMobile     bool
}
func Detect() (*Platform, error) {
    p := &Platform{
        OS:   runtime.GOOS,
        Arch: runtime.GOARCH,
    }
    if p.OS == "linux" {
        info, err := host.Info()
        if err == nil {
            p.Distro = strings.ToLower(info.Platform)
            p.DistroVersion = info.PlatformVersion
        }
        if p.Distro == "android" || p.Distro == "anbox" {
            p.IsMobile = true
        }
    }
    if p.OS == "android" {
        p.IsMobile = true
    }
    return p, nil
}
func (p *Platform) String() string {
    return fmt.Sprintf("%s/%s (%s %s)", p.OS, p.Arch, p.Distro, p.DistroVersion)
}
