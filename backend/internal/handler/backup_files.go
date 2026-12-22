package handler

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// backupDirs hold the restorable files: the backups Jellystics writes, then the
// uploaded ones. A name is looked up in that order.
var backupDirs = []string{backupDir, importDir}

// backupNameMu serialises the choice of a new file name and its creation.
var backupNameMu sync.Mutex

// backupName reduces a request parameter or upload name to a bare .json file
// name: nothing outside the backup directories can be named.
func backupName(s string) (string, bool) {
	name := filepath.Base(s)
	return name, strings.HasSuffix(name, ".json")
}

// findBackupFile returns the path of the backup file called name.
func findBackupFile(name string) (string, bool) {
	for _, dir := range backupDirs {
		path := filepath.Join(dir, name)
		if info, err := os.Stat(path); err == nil && info.Mode().IsRegular() {
			return path, true
		}
	}
	return "", false
}

// freeBackupName is name, or "name (n).json" when a file is already called so.
// Call with backupNameMu held.
func freeBackupName(name string) string {
	stem := strings.TrimSuffix(name, ".json")
	for n := 1; ; n++ {
		if _, taken := findBackupFile(name); !taken {
			return name
		}
		name = fmt.Sprintf("%s (%d).json", stem, n)
	}
}

type backupFileInfo struct {
	Name        string `json:"name"`
	Size        int64  `json:"size"`
	DateCreated string `json:"datecreated"`
}

// listBackupFiles lists the restorable files of every backup directory.
func listBackupFiles() []backupFileInfo {
	files := []backupFileInfo{}
	seen := map[string]bool{}
	for _, dir := range backupDirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") || seen[e.Name()] {
				continue
			}
			info, err := e.Info()
			if err != nil {
				continue
			}
			seen[e.Name()] = true
			files = append(files, backupFileInfo{Name: e.Name(), Size: info.Size(), DateCreated: info.ModTime().UTC().Format(time.RFC3339)})
		}
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Name < files[j].Name })
	return files
}
