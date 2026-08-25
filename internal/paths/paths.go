package paths

import (
	"os"
	"path/filepath"
)

func ConfigDir() string {
	if dir, err := os.UserConfigDir(); err == nil && dir != "" {
		return filepath.Join(dir, "holdamp")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "holdamp")
}

func StateFile() string {
	return filepath.Join(ConfigDir(), "state.json")
}

func LogFile() string {
	return filepath.Join(ConfigDir(), "holdamp.log")
}

func Socket() string {
	if dir := os.Getenv("XDG_RUNTIME_DIR"); dir != "" {
		return filepath.Join(dir, "holdamp.sock")
	}
	return filepath.Join(ConfigDir(), "holdamp.sock")
}
