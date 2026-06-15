package main

import (
	"io"
	"log"
	"os"
	"path/filepath"

	"ipreport/tray"
)

func main() {
	// Setup logging to file next to the executable.
	exe, _ := os.Executable()
	logPath := filepath.Join(filepath.Dir(exe), "ipreport.log")
	f, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err == nil {
		log.SetOutput(io.MultiWriter(os.Stdout, f))
	} else {
		log.Printf("[ipreport] could not open log file: %v", err)
	}

	tray.Run()
}
