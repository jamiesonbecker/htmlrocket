package main

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/rjeczalik/notify"
)

func runBuild(srcDir, partsDir, finalDir string) error {
	return mainProcessLoop(srcDir, partsDir, finalDir)
}

func runServe(finalDir string, options CLIOptions) error {
	server := NewDevServer(finalDir, options.Host, options.Port, options.LiveReload)
	err := server.ListenAndServe()
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

func runDev(options CLIOptions, srcDir, partsDir, finalDir string) error {
	server := NewDevServer(finalDir, options.Host, options.Port, options.LiveReload)

	server.NotifyBuilding()
	if err := runBuild(srcDir, partsDir, finalDir); err != nil {
		server.NotifyBuildError(err)
		return err
	}
	server.NotifyWatching()

	if options.Once {
		fmt.Println(Orange+"[i]"+Reset, Orange+"Build finished; exiting because --once was set."+Reset)
		return nil
	}

	go func() {
		err := watchForChanges(srcDir, partsDir, func(ei notify.EventInfo) error {
			reloadHint := inferReloadHint(srcDir, partsDir, finalDir, ei.Path())

			server.NotifyBuilding()

			if err := runBuild(srcDir, partsDir, finalDir); err != nil {
				server.NotifyBuildError(err)
				fmt.Println(Red + "error during rebuild: " + err.Error() + Reset)
				server.NotifyWatching()
				return nil
			}

			server.NotifyReloadPath(reloadHint)
			server.NotifyWatching()
			return nil
		})
		if err != nil {
			log.Fatal(Red + err.Error() + Reset)
		}
	}()

	err := server.ListenAndServe()
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

func inferReloadHint(srcDir, partsDir, _ string, changedPath string) string {
	if strings.HasPrefix(changedPath, partsDir+string(filepath.Separator)) || changedPath == partsDir {
		return "reload"
	}

	if !strings.HasPrefix(changedPath, srcDir+string(filepath.Separator)) && changedPath != srcDir {
		return "reload"
	}

	relativePath := strings.TrimPrefix(changedPath, srcDir)
	if relativePath == "" {
		return "reload"
	}

	ext := strings.ToLower(filepath.Ext(relativePath))
	switch ext {
	case ".css":
		return "css:" + filepath.ToSlash(filepath.Join("/", relativePath))
	case ".html", ".md", ".js":
		return "reload"
	default:
		return "reload"
	}
}

func main() {
	fmt.Println("\n"+Green+"[i] htmlrocket", version+Reset)
	fmt.Println("")

	options, srcDir, partsDir, finalDir := parseCommandLine()

	var err error
	switch options.Command {
	case CommandBuild:
		err = runBuild(srcDir, partsDir, finalDir)
	case CommandServe:
		err = runServe(finalDir, options)
	default:
		err = runDev(options, srcDir, partsDir, finalDir)
	}

	if err != nil {
		log.Fatal(Red + "error: " + err.Error() + Reset)
	}
}
