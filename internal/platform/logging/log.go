package logging

import (
	"encoding/json"
	"log"
	"os"
	"sync"
	"time"
)

type Logger struct {
	mu    sync.Mutex
	base  *log.Logger
	level string
}

func New(level string) *Logger { return &Logger{base: log.New(os.Stdout, "", 0), level: level} }

func (l *Logger) write(level, msg string, fields map[string]any) {
	l.mu.Lock()
	defer l.mu.Unlock()
	p := map[string]any{"time": time.Now().UTC().Format(time.RFC3339Nano), "level": level, "msg": msg}
	for k, v := range fields {
		p[k] = v
	}
	b, _ := json.Marshal(p)
	l.base.Print(string(b))
}
func (l *Logger) Info(msg string, f map[string]any)  { l.write("info", msg, f) }
func (l *Logger) Error(msg string, f map[string]any) { l.write("error", msg, f) }
func (l *Logger) Warn(msg string, f map[string]any)  { l.write("warn", msg, f) }
