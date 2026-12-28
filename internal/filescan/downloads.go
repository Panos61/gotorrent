package filescan

import (
	"bufio"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// DownloadsDir returns the current user's default download directory as an
// absolute path. It falls back to the home directory when no download
// directory exists, so the result is always somewhere writable.
func DownloadsDir() (string, error) {
	homePath, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	for _, dir := range downloadDirCandidates(homePath) {
		if dir == "" {
			continue
		}
		if d, err := os.Stat(dir); err == nil && d.IsDir() {
			return dir, nil
		}
	}

	return homePath, nil
}

// downloadDirCandidates lists the places a download directory may live, most
// authoritative first.
func downloadDirCandidates(homePath string) []string {
	if runtime.GOOS == "linux" {
		return []string{xdgDownloadDir(homePath), filepath.Join(homePath, "Downloads")}
	}

	// macOS shows a localized name in Finder but the directory on disk is
	// always "Downloads"; on Windows os.UserHomeDir reports %USERPROFILE%.
	return []string{filepath.Join(homePath, "Downloads")}
}

// xdgDownloadDir reads XDG_DOWNLOAD_DIR from the freedesktop user-dirs config,
// which is where Linux desktops record a moved or translated download
// directory. It returns "" when there is no such entry.
func xdgDownloadDir(homePath string) string {
	configHome := os.Getenv("XDG_CONFIG_HOME")
	if configHome == "" {
		configHome = filepath.Join(homePath, ".config")
	}

	file, err := os.Open(filepath.Join(configHome, "user-dirs.dirs"))
	if err != nil {
		return ""
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		value, ok := strings.CutPrefix(line, "XDG_DOWNLOAD_DIR=")
		if !ok {
			continue
		}
		value = strings.Trim(value, `"`)

		// The file stores paths as "$HOME/Downloads".
		if rest, ok := strings.CutPrefix(value, "$HOME"); ok {
			return filepath.Join(homePath, rest)
		}
		return value
	}
	if err := scanner.Err(); err != nil {
		return ""
	}

	return ""
}

// ShortenHome replaces the home directory prefix with "~" for display. The
// result is not a usable path.
func ShortenHome(path string) string {
	homePath, err := os.UserHomeDir()
	if err != nil || homePath == "" {
		return path
	}

	if path == homePath {
		return "~"
	}
	if rest, ok := strings.CutPrefix(path, homePath+string(os.PathSeparator)); ok {
		return "~" + string(os.PathSeparator) + rest
	}

	return path
}
