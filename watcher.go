package main

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/rjeczalik/notify"
)

func shouldIgnoreWatchEvent(filename string) bool {
	if strings.HasPrefix(filename, ".") {
		return true
	}

	for _, suffix := range []string{"~", ".swp", ".swx", ".swo", ".swm"} {
		if strings.HasSuffix(filename, suffix) {
			return true
		}
	}

	return false
}

func watchForChanges(srcDir, partsDir string, onChange func(notify.EventInfo) error) error {
	fmt.Println(Orange+"[i]"+Reset, Orange+"Watching for changes..."+Reset)

	c := make(chan notify.EventInfo, 1)

	if err := notify.Watch(srcDir+"/...", c, notify.InMovedFrom, notify.InMovedTo, notify.Remove, notify.InCloseWrite); err != nil {
		return fmt.Errorf("error during NotifyWatch on srcDir: %w", err)
	}
	defer notify.Stop(c)

	if err := notify.Watch(partsDir+"/...", c, notify.InMovedFrom, notify.InMovedTo, notify.Remove, notify.InCloseWrite); err != nil {
		return fmt.Errorf("error during NotifyWatch on partsDir: %w", err)
	}
	defer notify.Stop(c)

	for ei := range c {
		baseFilename := filepath.Base(ei.Path())
		if shouldIgnoreWatchEvent(baseFilename) {
			continue
		}

		fmt.Println(Orange+"Detected event:", ei.Event(), "on file:", ei.Path()+Reset)
		time.Sleep(50 * time.Millisecond)

		if err := onChange(ei); err != nil {
			return err
		}
	}

	return nil
}
