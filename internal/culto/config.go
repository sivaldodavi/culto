package culto

import (
	"os"
	"path/filepath"
)

type Config struct {
	BibleFile string
	MusicFile string
	PixFile   string
	SentFile  string
}

func DefaultConfig() Config {
	dir := findDataDir()
	if override := os.Getenv("CULTO_DIR"); override != "" {
		dir = override
	}
	return Config{
		BibleFile: envOr("CULTO_BIBLE_FILE", filepath.Join(dir, "biblia.json")),
		MusicFile: envOr("CULTO_MUSIC_FILE", filepath.Join(dir, "musicas.json")),
		PixFile:   envOr("CULTO_PIX_FILE", filepath.Join(dir, "pix-igreja.png")),
		SentFile:  envOr("CULTO_SENT_FILE", filepath.Join(os.TempDir(), "sent_presentation")),
	}
}

func findDataDir() string {
	candidates := []string{
		"data",
	}

	if exe, err := os.Executable(); err == nil {
		exeDir := filepath.Dir(exe)
		candidates = append(candidates,
			filepath.Join(exeDir, "data"),
			filepath.Join(exeDir, "..", "data"),
		)
	}

	if home, err := os.UserHomeDir(); err == nil && home != "" {
		candidates = append(candidates,
			filepath.Join(home, ".local", "dev", "culto", "data"),
			filepath.Join(home, "Dufs", "Igreja", "Projeção"),
		)
	}

	for _, cand := range candidates {
		if info, err := os.Stat(cand); err == nil && info.IsDir() {
			return cand
		}
	}

	return "data"
}

func envOr(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}
