package config

import (
	"bufio"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Addr            string
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	ShutdownTimeout time.Duration
	LogLevel        string
	Ready           bool
}

func Load() Config {
	c := Config{Addr: ":8095", ReadTimeout: 5 * time.Second, WriteTimeout: 5 * time.Second, ShutdownTimeout: 10 * time.Second, LogLevel: "info", Ready: true}
	path := os.Getenv("CONFIG_FILE")
	if path == "" {
		path = "configs/config.yaml"
	}
	loadYAML(path, &c)
	if v := os.Getenv("SERVER_ADDR"); v != "" {
		c.Addr = v
	}
	if v := os.Getenv("LOG_LEVEL"); v != "" {
		c.LogLevel = v
	}
	if v := os.Getenv("READY"); v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			c.Ready = b
		}
	}
	return c
}

func loadYAML(path string, c *Config) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()
	section := ""
	scan := bufio.NewScanner(f)
	for scan.Scan() {
		raw := scan.Text()
		line := strings.TrimSpace(strings.SplitN(raw, "#", 2)[0])
		if line == "" {
			continue
		}
		if !strings.HasPrefix(raw, " ") && strings.HasSuffix(line, ":") {
			section = strings.TrimSuffix(line, ":")
			continue
		}
		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			continue
		}
		key, value := strings.TrimSpace(parts[0]), strings.Trim(strings.TrimSpace(parts[1]), "\"'")
		switch section + "." + key {
		case "server.addr":
			c.Addr = value
		case "server.read_timeout":
			if v, err := time.ParseDuration(value); err == nil {
				c.ReadTimeout = v
			}
		case "server.write_timeout":
			if v, err := time.ParseDuration(value); err == nil {
				c.WriteTimeout = v
			}
		case "server.shutdown_timeout":
			if v, err := time.ParseDuration(value); err == nil {
				c.ShutdownTimeout = v
			}
		case "log.level":
			c.LogLevel = value
		}
	}
}
