package filescan

import (
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// skipDirs are directory names never worth descending into when looking for
// torrents. Keys are lowercase: names are compared case-insensitively, since
// Windows and default macOS filesystems ignore case.
var skipDirs = map[string]bool{
	// version control
	".git": true,
	".hg":  true,
	".svn": true,

	// dependency / build output
	"node_modules": true,
	"vendor":       true,
	"__pycache__":  true,
	".venv":        true,
	"venv":         true,
	"target":       true,
	".gradle":      true,
	".next":        true,

	// toolchains / caches
	"go":      true,
	".cargo":  true,
	".rustup": true,
	".npm":    true,
	".m2":     true,
	".nvm":    true,
	".cache":  true,
	".docker": true,
}

// skipDirsByOS adds the per-platform directories that are large and never
// hold user downloads.
var skipDirsByOS = map[string]map[string]bool{
	"darwin": {
		"library":      true,
		"applications": true,
		".trash":       true,
	},
	"windows": {
		"appdata":          true,
		"application data": true, // legacy junctions into AppData
		"local settings":   true,
	},
	"linux": {
		".local": true,
		"snap":   true,
		".var":   true, // flatpak
	},
}

func shouldSkipDir(name string) bool {
	name = strings.ToLower(name)
	return skipDirs[name] || skipDirsByOS[runtime.GOOS][name]
}

func isTorrentFile(name string) bool {
	return strings.EqualFold(filepath.Ext(name), ".torrent")
}

// walkHome walks the user's home directory, skipping unreadable and
// uninteresting directories, and calls visit for every regular file.
// visit may return filepath.SkipAll to stop early.
func walkHome(visit func(path string, d fs.DirEntry) error) error {
	homePath, err := os.UserHomeDir()
	if err != nil {
		return err
	}

	return filepath.WalkDir(homePath, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			if d != nil && d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		if d.IsDir() {
			if path != homePath && shouldSkipDir(d.Name()) {
				return filepath.SkipDir
			}
			return nil
		}

		if !d.Type().IsRegular() {
			return nil
		}

		return visit(path, d)
	})
}

// FindFilePath returns the full path of the named torrent: the name as given if
// it exists, otherwise the first file with that name under the user's home
// directory. If nothing is found it returns an empty string.
func FindFilePath(name string) (string, error) {
	absPath, err := filepath.Abs(name)
	if err != nil {
		return "", err
	}

	if _, err := os.Stat(absPath); err == nil {
		return absPath, nil
	} else if !os.IsNotExist(err) {
		return "", err
	}

	base := filepath.Base(name)
	var filePath string

	err = walkHome(func(path string, d fs.DirEntry) error {
		if isTorrentFile(d.Name()) && strings.EqualFold(d.Name(), base) {
			filePath = path
			return filepath.SkipAll
		}
		return nil
	})

	return filePath, err
}

// ScanTorrentFiles walks the user's home directory and returns the full path
// of every .torrent file found.
func ScanTorrentFiles() ([]string, error) {
	var scannedFiles []string

	err := walkHome(func(path string, d fs.DirEntry) error {
		if isTorrentFile(d.Name()) {
			scannedFiles = append(scannedFiles, path)
		}
		return nil
	})

	return scannedFiles, err
}
