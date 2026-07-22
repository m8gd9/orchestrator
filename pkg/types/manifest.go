package types

type Manifest struct {
    Version   string   `json:"version"`
    TargetOS  []string `json:"target_os"`
    Packages  []Package `json:"packages"`
    Hooks     []Hook   `json:"hooks,omitempty"`
}

type Package struct {
    ID          string            `json:"id"`
    Name        string            `json:"name"`
    Managers    map[string]string `json:"managers"`
    PostInstall string            `json:"post_install,omitempty"`
    Required    bool              `json:"required"`
}

type Hook struct {
    When   string   `json:"when"`
    Cmd    string   `json:"cmd"`
    OS     []string `json:"os"`
    Args   []string `json:"args"`
}
