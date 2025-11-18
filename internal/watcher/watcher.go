package watcher

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/fsnotify/fsnotify"
	"securelog/internal/hasher"
)

type Baseline map[string]string

func LoadBaseline(path string) (Baseline, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return Baseline{}, nil
	}
	if err != nil {
		return nil, err
	}

	var b Baseline
	if err := json.Unmarshal(data, &b); err != nil {
		return nil, err
	}
	return b, nil
}

func SaveBaseline(path string, b Baseline) error {
	data, err := json.MarshalIndent(b, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

func InitializeBaseline(dir string) (Baseline, error) {
	b := Baseline{}

	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return nil
		}

		hash, err := hasher.HashFile(path)
		if err == nil {
			b[path] = hash
		}

		return nil
	})

	return b, err
}

func WatchDirectory(dir string, baseline Baseline, baselinePath string, output string) error {
	w, err := fsnotify.NewWatcher()
	if err != nil {
		return err
	}
	defer w.Close()

	err = w.Add(dir)
	if err != nil {
		return err
	}

	Log(output, "Started monitoring "+dir)

	for {
		select {
		case event := <-w.Events:
			if event.Op&(fsnotify.Write|fsnotify.Create|fsnotify.Remove|fsnotify.Chmod) != 0 {

				path := event.Name
				action := event.String()

				// If removed
				if event.Op&fsnotify.Remove != 0 {
					Log(output, fmt.Sprintf("[ALERT] File removed: %s", path))
					delete(baseline, path)
					SaveBaseline(baselinePath, baseline)
					continue
				}

				// Recompute hash
				newHash, err := hasher.HashFile(path)
				if err != nil {
					Log(output, fmt.Sprintf("[ERROR] Could not hash %s: %v", path, err))
					continue
				}

				oldHash := baseline[path]

				if oldHash != "" && newHash != oldHash {
					Log(output, fmt.Sprintf("[ALERT] Tampering detected: %s (changed)", path))
				}

				baseline[path] = newHash
				SaveBaseline(baselinePath, baseline)
			}

		case err := <-w.Errors:
			Log(output, fmt.Sprintf("[ERROR] %v", err))
		}
	}
}

func Log(output string, msg string) {
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	entry := fmt.Sprintf("[%s] %s\n", timestamp, msg)

	f, _ := os.OpenFile(output, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	defer f.Close()
	f.WriteString(entry)

	fmt.Print(entry)
}
