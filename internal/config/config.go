package config

import "os"

type Config struct {
	ListenAddr string
	SocketPath string
	DataDir    string
}

func Load() Config {
	return Config{
		ListenAddr: getEnv("PANEL_LISTEN_ADDR", ":8443"),
		SocketPath: getEnv("PANEL_SOCKET_PATH", "/run/panel/agent.sock"),
		DataDir:    getEnv("PANEL_DATA_DIR", "./data"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
