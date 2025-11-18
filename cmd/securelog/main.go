package main

import (
	"flag"
	"fmt"
	"os"
	"securelog/internal/watcher"
)

func main() {
	dir := flag.String("path", "/var/log", "Directory to monitor")
	out := flag.String("output", "securelog.log", "Output alert log file")
	baselinePath := flag.String("baseline", "baseline.json", "Path to baseline hash file")

	flag.Parse()

	if _, err := os.Stat(*dir); os.IsNotExist(err) {
		fmt.Println("Directory does not exist:", *dir)
		return
	}

	// Load or initialize baseline
	baseline, err := watcher.LoadBaseline(*baselinePath)
	if err != nil {
		fmt.Println("Error loading baseline:", err)
		return
	}

	if len(baseline) == 0 {
		fmt.Println("Creating baseline...")
		baseline, err = watcher.InitializeBaseline(*dir)
		if err != nil {
			fmt.Println("Error creating baseline:", err)
			return
		}
		watcher.SaveBaseline(*baselinePath, baseline)
	}

	fmt.Println("SecureLog is now monitoring:", *dir)
	fmt.Println("Logging alerts to:", *out)

	// Start watching
	err = watcher.WatchDirectory(*dir, baseline, *baselinePath, *out)
	if err != nil {
		fmt.Println("Watcher error:", err)
	}
}
