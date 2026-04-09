package main

import (
	"errors"
	"fmt"
	"log"
	"net/http"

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
			server.NotifyBuilding()

			if err := runBuild(srcDir, partsDir, finalDir); err != nil {
				server.NotifyBuildError(err)
				fmt.Println(Red + "error during rebuild: " + err.Error() + Reset)
				server.NotifyWatching()
				return nil
			}

			server.NotifyReload()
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
