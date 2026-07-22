package logger
import (
    "encoding/json"
    "fmt"
    "io"
    "os"
    "time"
)
type Level string
const (
    Info  Level = "INFO"
    Error Level = "ERROR"
    Debug Level = "DEBUG"
    Warn  Level = "WARN"
)
type LogEntry struct {
    Timestamp time.Time `json:"timestamp"`
    Level     Level     `json:"level"`
    Message   string    `json:"message"`
    Package   string    `json:"package,omitempty"`
    Error     string    `json:"error,omitempty"`
}
type Logger struct {
    out   io.Writer
    human bool
}
func NewLogger(human bool) *Logger {
    return &Logger{
        out:   os.Stdout,
        human: human,
    }
}
func (l *Logger) Log(level Level, msg string, fields map[string]string) {
    entry := LogEntry{
        Timestamp: time.Now().UTC(),
        Level:     level,
        Message:   msg,
    }
    if fields != nil {
        if pkg, ok := fields["package"]; ok {
            entry.Package = pkg
        }
        if err, ok := fields["error"]; ok {
            entry.Error = err
        }
    }
    if l.human {
        fmt.Printf("[%s] %s: %s", entry.Timestamp.Format("15:04:05"), entry.Level, entry.Message)
        if entry.Package != "" {
            fmt.Printf(" (pkg=%s)", entry.Package)
        }
        if entry.Error != "" {
            fmt.Printf(" err=%s", entry.Error)
        }
        fmt.Println()
    } else {
        data, _ := json.Marshal(entry)
        fmt.Fprintln(l.out, string(data))
    }
}
