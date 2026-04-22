package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type CLICommand string

const (
	CommandDev   CLICommand = "dev"
	CommandBuild CLICommand = "build"
	CommandServe CLICommand = "serve"
)

type CLIOptions struct {
	Command    CLICommand
	Help       bool
	Once       bool
	Setup      bool
	Host       string
	Port       int
	LiveReload bool
}

func getUsage() string {
	return `usage: htmlrocket [command] [flags]

commands:
  dev      build, watch, and serve locally (default)
  build    build once and exit
  serve    serve the existing final/ directory

flags:
  --setup             create the expected site folders and starter files if missing
  --once              build once and exit without watching or serving
  --host <address>    bind address for the built-in server (default: 0.0.0.0)
  --port <number>     port for the built-in server (default: 8080)
  --no-live-reload    disable dev-mode live reload injection
  --help              show this help text`
}

func parseArgs(args []string) (CLIOptions, error) {
	options := CLIOptions{
		Command:    CommandDev,
		Host:       "0.0.0.0",
		Port:       8080,
		LiveReload: true,
	}

	commandSet := false

	for i := 1; i < len(args); i++ {
		arg := args[i]

		switch arg {
		case "--help", "-h":
			options.Help = true
		case "--once":
			options.Once = true
		case "--setup":
			options.Setup = true
		case "--no-live-reload":
			options.LiveReload = false
		case "build", "dev", "serve":
			if commandSet {
				return options, fmt.Errorf("multiple commands provided: %s", arg)
			}
			options.Command = CLICommand(arg)
			commandSet = true
		default:
			if strings.HasPrefix(arg, "--host=") {
				options.Host = strings.TrimPrefix(arg, "--host=")
				continue
			}
			if strings.HasPrefix(arg, "--port=") {
				port, err := strconv.Atoi(strings.TrimPrefix(arg, "--port="))
				if err != nil || port <= 0 {
					return options, fmt.Errorf("invalid port: %s", arg)
				}
				options.Port = port
				continue
			}
			if arg == "--host" {
				i++
				if i >= len(args) {
					return options, fmt.Errorf("missing value for --host")
				}
				options.Host = args[i]
				continue
			}
			if arg == "--port" {
				i++
				if i >= len(args) {
					return options, fmt.Errorf("missing value for --port")
				}
				port, err := strconv.Atoi(args[i])
				if err != nil || port <= 0 {
					return options, fmt.Errorf("invalid port: %s", args[i])
				}
				options.Port = port
				continue
			}
			return options, fmt.Errorf("unknown argument: %s", arg)
		}
	}

	switch options.Command {
	case CommandBuild:
		options.Once = true
		options.LiveReload = false
	case CommandServe:
		if options.Setup {
			return options, fmt.Errorf("--setup cannot be used with serve")
		}
		if options.Once {
			return options, fmt.Errorf("--once cannot be used with serve")
		}
		options.LiveReload = false
	}

	if options.Host == "" {
		return options, fmt.Errorf("host cannot be empty")
	}

	return options, nil
}

func exitIfMissingDir(dirName string) {
	fmt.Println(README)
	fmt.Println(Red + "error: " + dirName + " does not exist" + Reset)
	fmt.Println(getUsage())
	os.Exit(1)
}

func ensureProjectFiles(options CLIOptions, srcDir, partsDir, finalDir string) {
	if !options.Setup {
		requiredDirs := []string{finalDir}
		if options.Command != CommandServe {
			requiredDirs = []string{srcDir, partsDir, finalDir, ConfigDir}
		}
		for _, dir := range requiredDirs {
			if _, err := os.Stat(dir); err != nil {
				exitIfMissingDir(dir)
			}
		}
		return
	}

	err := writeFileAtomically("README.md", []byte(README), 0644)
	if err != nil {
		fmt.Println(Orange + "warning: " + err.Error() + Reset)
	}

	fmt.Println(README)
}

func ensureScaffoldedFiles(options CLIOptions, partsDir, srcDir, finalDir string) {
	if _, err := os.Stat(".gitignore"); os.IsNotExist(err) {
		err = writeFileAtomically(".gitignore", []byte(`# .gitignore
# ignore final built directory
final/

# ignore backend configuration
backend.yaml

	# ignore cache, log, and temporary files
	cache/
	*.sw?
	*.DS_Store
	__MACOSX
	.bundle/
	*~
	*.log
	*.tmp
*.bak
*.orig
*.rej
*.pyc
*.pyo
`), 0644)
		if err != nil {
			fmt.Println(Orange + "warning: " + err.Error() + Reset)
		}
	}

	dirs := []string{finalDir}
	if options.Command != CommandServe {
		dirs = []string{ConfigDir, partsDir, srcDir, finalDir}
	}

	for _, dir := range dirs {
		if _, err := os.Stat(dir); err != nil {
			fmt.Println(OrangeBG+"warning:", dir, "does not exist, creating..", Reset)
			_ = os.MkdirAll(dir, 0755)
		}
	}
}

func parseCommandLine() (CLIOptions, string, string, string) {
	options, err := parseArgs(os.Args)
	if err != nil {
		fmt.Println(Red + err.Error() + Reset)
		fmt.Println(getUsage())
		os.Exit(1)
	}

	if options.Help {
		fmt.Println(README)
		fmt.Println(getUsage())
		os.Exit(0)
	}

	srcDir := "src/"
	partsDir := "parts/"
	finalDir := "final/"
	ConfigDir = "htmlrocket/"

	ensureProjectFiles(options, srcDir, partsDir, finalDir)
	ensureScaffoldedFiles(options, partsDir, srcDir, finalDir)

	srcDir = strings.TrimSuffix(srcDir, "/")
	partsDir = strings.TrimSuffix(partsDir, "/")
	finalDir = strings.TrimSuffix(finalDir, "/")

	return options, srcDir, partsDir, finalDir
}
