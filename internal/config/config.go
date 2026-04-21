package config

import "time"

type Config struct {
	RefreshInterval time.Duration
	DefaultTab      int // 0=GitHub 1=HN 2=devto
	DefaultLanguage string
}

func Default() Config {
	return Config{
		RefreshInterval: 60 * time.Second,
		DefaultTab:      0,
		DefaultLanguage: "all",
	}
}
