package main

import (
	"fmt"
	"io"
	"io/fs"
	"io/ioutil"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	_ "embed"

	"github.com/remeh/sizedwaitgroup"
	"github.com/rjeczalik/notify"
	"github.com/russross/blackfriday/v2"
	"gopkg.in/yaml.v2"
)

//go:embed README.md
var README string
var version = "0.1.0"

// config is a YAML file that contains the configuration for the site.
type SiteConfigStruct struct {
	MaxProcessFileSize         int64             `yaml:"max_process_file_size"`
	NeverConvertIndexToSubdirs bool              `yaml:"never_convert_index_to_subdirs"`
	GlobalFrontMatter          map[string]string `yaml:"global_front_matter"`
	PostBuildCommand           string            `yaml:"post_build_command"`
	ProcessedExtensions        []string          `yaml:"processed_extensions"`
	TrimTrailingWhitespace     bool              `yaml:"trim_trailing_whitespace"`
}

var (
	ConfigDir       string
	ConfigFilename  string
	SiteConfig      SiteConfigStruct
	SiteConfigMutex sync.Mutex
)

// adjust this to your filesystem speed
const MAX_CONCURRENT_PAGES = 10

// starts a listener for the writtenFilenames channel and writes the filenames
// to the global finalFilenames slice.

// initialize the finalFilenames slice
var finalFilenames []string
var finalFilenamesMutex sync.Mutex

type FileMetadata struct {
	Info fs.FileInfo
	Path string
}

func FindFiles(dir string) (*[]FileMetadata, error) {
	files := &[]FileMetadata{}
	// This is a Go 1.16 feature.
	if _, err := os.Stat(dir); err != nil {
		log.Fatal(Red + err.Error() +
			"\n" + "Please create the src/ directory." + Reset)
	}
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			// temp file might have disappeared during write
			log.Println(Orange + "error during FindFiles(1): " + err.Error() + Reset)
			return nil
		}
		*files = append(*files, FileMetadata{Info: info, Path: path})
		return nil
	})
	if err != nil {
		log.Fatal(Red + "error during FindFiles(2): " + err.Error() + Reset)
	}
	return files, nil
}

// final step to remove old files from the final directory if they are not
// in the finalFilenames slice.
func removeOldHtmlFiles(finalDir string) {

	files, err := FindFiles(finalDir)
	if err != nil {
		log.Fatal(Red + "error during removeOldHtmlFiles(1): " + err.Error() + Reset)
	}

	for _, file := range *files {

		if file.Path == finalDir {
			continue
		}

		remove := false
		filename := file.Info.Name()
		fullFilename := file.Path
		finalFilenamesMutex.Lock()
		if !contains(finalFilenames, fullFilename) {
			remove = true
			log.Println(Orange+"[-]", fullFilename+Reset)
		}
		finalFilenamesMutex.Unlock()
		if remove {
			fmt.Println(Orange+"[-]", filename+Reset)
			if file.Info.IsDir() {
				os.RemoveAll(file.Path)
				continue
			}
			err := os.Remove(fullFilename)
			if err != nil {
				fmt.Println(Red+"[-]"+Reset, "couldn't", err.Error()+Reset)
			}
		}
	}
}

// replacePlaceholders replaces the placeholders in the content with the
// corresponding values from the front matter and parts.
func replacePlaceholders(content string, frontMatter map[string]string, parts map[string]string) string {

	for {

		currentContent := content

		for key, value := range parts {

			keyName := "{{" + key + "}}"

			// if the content contains the placeholder, replace it with the
			// corresponding value
			if strings.Contains(content, keyName) {

				// for every match of keyName in the content, replace it with the
				// corresponding properly indented value, without modifying value
				// itself. loop until there are no more matches or until the
				// content is unchanged.

				// get the identation of the line BEFORE the line containing keyName
				indent := getIndent(content, keyName)

				// indent the value by the number of spaces in the indent string
				indentedValue := indentContent(value, indent)

				// replace the placeholder with the indented value
				content = strings.Replace(content, keyName, indentedValue, 1)

			}
		}

		// break if the content is unchanged
		if currentContent == content {
			break
		}

	}

	// Replace placeholders in content with the corresponding values from front matter.
	for key, value := range frontMatter {
		keyName := "{{" + key + "}}"
		content = strings.Replace(content, keyName, value, -1)
	}

	// replace the GlobalFrontMatter placeholders last (if they still exist)
	SiteConfigMutex.Lock()
	for key, value := range SiteConfig.GlobalFrontMatter {
		content = strings.ReplaceAll(content, "{{"+key+"}}", value)
	}
	SiteConfigMutex.Unlock()

	return content
}

// getFrontMatter gets the front matter from the content.
func getFrontMatter(srcName, content string) (map[string]string, string) {

	// remove any leading '---' or whitespace
	content = strings.TrimLeft(content, " \t	\r	\n")
	content = strings.TrimPrefix(content, "---")

	// abort if there is no --- in the content
	if !strings.Contains(content, "---") {
		return nil, content
	}

	// Get the front matter and the content from the markdown file.
	frontMatter := make(map[string]string)
	lines := strings.Split(content, "\n")
	for i, line := range lines {

		if strings.TrimRight(string(line), " \t	\r	\n") == "---" {
			lines = lines[i+1:]
			break
		}

		line = strings.TrimLeft(line, " \t	\r	\n")
		if strings.HasPrefix(line, "#") {
			continue
		}

		if strings.Contains(line, ":") || strings.Contains(line, "=") {
			keyValue := strings.SplitN(line, ":", 2)
			if len(keyValue) == 2 {
				frontMatter[keyValue[0]] = strings.TrimLeft(keyValue[1], " ")
				if keyValue[0] == "title" {
					frontMatter["title"] = strings.Trim(keyValue[1], " ")
				}

			} else {
				keyValue := strings.SplitN(line, "=", 2)
				if len(keyValue) == 2 {
					frontMatter[keyValue[0]] = strings.TrimLeft(keyValue[1], " ")
					if keyValue[0] == "title" {
						frontMatter["title"] = strings.Trim(keyValue[1], " ")
					}
				} else {
					if strings.HasSuffix(srcName, ".md") || strings.HasSuffix(srcName, ".html") {
						break
					} else {
						fmt.Println(Orange+"[!]"+Reset, Orange+"Invalid frontmatter, line ", i, srcName+Reset)
						break
					}
				}
			}
		}
	}
	return frontMatter, strings.Join(lines, "\n")
}

// getPartials gets the parts from the parts directory.
func getPartials(partsDir string) map[string]string {

	var err error

	// Get the parts from the parts directory.
	parts := make(map[string]string)

	// read partsDir recursively, and use dirname.dirname.filename as the key
	err = filepath.Walk(partsDir, func(path string, info os.FileInfo, err error) error {

		// log.Println("path:", path)

		if err != nil {
			log.Fatal(Red+"error during getPartials(1): "+err.Error()+Reset, "\n")
		}
		if info.IsDir() {
			return nil
		}

		// only process html and markdown files
		if filepath.Ext(path) == ".html" || filepath.Ext(path) == ".md" {

			// read the file
			content, err := ioutil.ReadFile(path)
			if err != nil {
				log.Fatal(Red+"error during getPartials(2): "+err.Error()+Reset, "\n")
			}

			// trim trailing whitespace from content if TrimTrailingWhitespace is enabled
			content = []byte(strings.TrimRight(string(content), " \t	"))
			SiteConfigMutex.Lock()
			if SiteConfig.TrimTrailingWhitespace {
				content = []byte(strings.TrimRight(string(content), " \t	\r	\n"))
			}
			SiteConfigMutex.Unlock()

			// convert markdown to html if the file extension is .md
			if filepath.Ext(path) == ".md" {
				content = []byte(convertToHtml(string(content)))
			}

			// trim html and md from the file name
			fileName := strings.TrimSuffix(path, ".html")
			fileName = strings.TrimSuffix(fileName, ".md")

			// create the key by removing the partsDir from the path
			// and replacing the slashes with periods
			fn := strings.TrimPrefix(fileName, partsDir)
			fn = strings.TrimPrefix(fn, "/")
			key := strings.Replace(fn, "/", ".", -1)

			// fmt.Println(Green, "[i] Read part:", Reset, key)

			// add the component to the parts map
			parts[key] = string(content)

		}
		return nil
	})
	if err != nil {
		log.Fatal(Red+"error during getPartials(3): "+err.Error()+Reset, "\n")
	}

	return parts

}

func checkTimeElapsed(start time.Time, srcName string) {
	elapsed := time.Since(start)
	if elapsed.Seconds() > 1 {
		fmt.Println(Orange+"[!]", elapsed.Seconds(), "seconds elapsed processing", srcName, Reset)
	}
}

// processPage processes the srcName.
func processPage(srcListing *[]FileMetadata, srcDir, filePath string, file fs.FileInfo, finalDir string, parts map[string]string, swg *sizedwaitgroup.SizedWaitGroup) {

	// begin tracking time elapsed
	start := time.Now()

	var err error
	srcName := filePath
	baseFilename := file.Name()
	extension := filepath.Ext(srcName)
	_ = baseFilename
	finalFilename := generateOutputFilename(finalDir, strings.TrimPrefix(srcName, srcDir))

	// get the content from the srcName
	defer swg.Done()
	defer checkTimeElapsed(start, srcName)

	// add the finalFilename to the finalFilenames slice
	finalFilenamesMutex.Lock()
	finalFilenames = append(finalFilenames, finalFilename)
	finalFilenamesMutex.Unlock()

	// if filename is not html, css, js, or md, or if the file is larger than
	// MaxProcessFileSize, just copy it to the final directory
	if file.IsDir() || !contains(SiteConfig.ProcessedExtensions, extension) || file.Size() > SiteConfig.MaxProcessFileSize {
		err = copyFile(srcName, finalFilename)
		if err != nil {
			fmt.Println(Red+"[!]", "copying file:", srcName, err, Reset)
		}
		return
	}

	// Read the content from the srcName file
	contentBytes, err := ioutil.ReadFile(srcName)
	if err != nil {
		log.Fatal(Red + "error during processPage(1): " + err.Error() + Reset)
	}

	// split the front matter and the content
	// frontMatter is a map of key-value pairs and content is a string of the
	// markdown content. Note that CSS and JS files can also have front matter.
	frontMatter, content := getFrontMatter(srcName, string(contentBytes))
	if frontMatter != nil {
		addToFrontMatterDatabase(srcName, frontMatter)
	}

	// convert markdown to html
	// do this BEFORE replacing parts which may contain structural
	// HTML that should not be converted to markdown
	if filepath.Ext(srcName) == ".md" {
		content = convertToHtml(content)
		// remove <p> and </p> tag prefix and suffix from the content
		content = strings.TrimPrefix(content, "<p>")
		content = strings.TrimSuffix(content, "</p>")
	}

	// replace the placeholders in the content with the corresponding values
	// only for html and md files
	content = replacePlaceholders(content, frontMatter, parts)

	// if src/ is in the final filename, but not at the beginning, then
	// create that child subdirectory in the final directory
	if strings.Contains(finalFilename, "/src/") {
		// fmt.Println(Orange+"[!]"+Reset, Orange+"src/ in finalFilename:", finalFilename+Reset)
		// create the directory
		err = os.MkdirAll(filepath.Dir(finalFilename), 0755)
		if err != nil {
			log.Fatal(Red + "error during processPage(2): " + err.Error() + Reset)
		}
	}

	// if the original file exists, read it and compare it to the content
	// if they are the same, do not write the file
	if _, err := os.Stat(finalFilename); err == nil {
		originalContentBytes, err := ioutil.ReadFile(finalFilename)
		if err != nil {
			log.Fatal(Red + "error during processPage(3): " + err.Error() + Reset)
		}
		originalContent := string(originalContentBytes)
		if originalContent == content {
			// fmt.Println(Green+"[=]"+Reset, Green+baseFilename+Reset)
			return
		}
	}

	// fmt.Println(Blue+"[+]"+Reset, Blue+baseFilename+Reset)

	// write the content to the finalFilename file
	err = ioutil.WriteFile(finalFilename, []byte(content), 0644)
	if err != nil {
		log.Println(Red + "error during processPage(4): " + err.Error() + "; this is frequently the case if the parent directory wasn't created." + Reset)
	}
}

func generateOutputFilename(finalDir, srcName string) string {

	// if it's README.md, then it will become index.html:
	if strings.HasSuffix(srcName, "/README.md") {
		// this may overwrite the index.html file if it exists
		srcName = strings.TrimSuffix(srcName, "/README.md") + "/index.html"
	}

	// if the string ends with .md, replace it with .html
	if strings.HasSuffix(srcName, ".md") {
		// this may overwrite the corresponding .html file if it exists
		srcName = strings.TrimSuffix(srcName, ".md") + ".html"
	}

	// if the (possibly new) srcName is not HTML, return unchanged
	if !strings.HasSuffix(srcName, ".html") {
		return finalDir + srcName
	}

	// check configuration to see if the srcName should be in a subdirectory
	SiteConfigMutex.Lock()
	neverConvertToSubdirs := SiteConfig.NeverConvertIndexToSubdirs
	SiteConfigMutex.Unlock()

	// if neverConvertToSubdirs is enabled, do not continue
	if neverConvertToSubdirs {
		return finalDir + srcName
	}

	// only continuing if the srcName ends with .html
	// and neverConvertToSubdirs is disabled.

	// convert the srcName to a subdirectory, but only if it's not index.html

	filename := strings.TrimSuffix(srcName, ".html")

	if strings.HasSuffix(filename, "/index") {
		return finalDir + srcName
	}

	// fmt.Println(Blue+"[d]"+Reset, Blue+filename+"/index.html"+Reset)

	// created a directory named the same as the filename,
	// but without the extension

	nestedDir := finalDir + filename

	// create the directory
	err := os.MkdirAll(nestedDir, 0755)
	if err != nil {
		log.Fatal(Red + "error during generateOutputFilename(1): " + err.Error() + Reset)
	}

	// add index.html to the filename
	srcName = filename + "/index.html"
	nestedFilename := finalDir + srcName

	// add the nestedFilename and nested directory to the finalFilenames slice
	finalFilenamesMutex.Lock()
	finalFilenames = append(finalFilenames, nestedDir)
	finalFilenames = append(finalFilenames, nestedFilename)
	finalFilenamesMutex.Unlock()

	return nestedFilename
}

func readSiteConfig() error {

	ConfigFilename = ConfigDir + "/config.yaml"

	// read the config YAML file and populate the config struct
	configFile, err := ioutil.ReadFile(ConfigFilename)

	if err != nil {
		// write to stderr
		// fmt.Fprintln(os.Stderr, Orange+"warning: "+err.Error()+Reset)
		return err
	}

	err = yaml.Unmarshal(configFile, &SiteConfig)
	if err != nil {
		log.Fatal(Red + "error during readSiteConfig(1): " + err.Error() + Reset)
	}

	return err

}

func processSiteConfig() error {
	return nil
}

func writeSiteConfig() error {

	if _, err := os.Stat(ConfigFilename); os.IsNotExist(err) {

		// write SiteConfig to the config file
		configFile, err := yaml.Marshal(&SiteConfig)
		if err != nil {
			fmt.Println(Red + "error during writeSiteConfig(1): " + err.Error() + Reset)
		}

		err = ioutil.WriteFile(ConfigFilename, configFile, 0644)
		if err != nil {
			fmt.Println(Red + "error during writeSiteConfig(2): " + err.Error() + Reset)
		}

		return err

	}

	return nil

}

func exitIfMissingDir(dirName string) {

	// print README to stdout
	fmt.Println(README)
	fmt.Println(Red + "error: " + dirName + " does not exist" + Reset)
	fmt.Println(getUsage())
	os.Exit(1)
}

type CLIOptions struct {
	Help  bool
	Once  bool
	Setup bool
}

func getUsage() string {
	return `usage: htmlrocket [--setup] [--once] [--help]

  --setup   create the expected site folders and starter files if missing
  --once    build once and exit without watching for changes
  --help    show this help text`
}

func parseArgs(args []string) (CLIOptions, error) {
	options := CLIOptions{}

	for _, arg := range args[1:] {
		switch arg {
		case "--help", "-h":
			options.Help = true
		case "--once":
			options.Once = true
		case "--setup":
			options.Setup = true
		default:
			return options, fmt.Errorf("unknown argument: %s", arg)
		}
	}

	return options, nil
}

func parseCommandLine() (CLIOptions, string, string, string) {

	var err error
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

	// if srcDir, partsDir, finalDir, or ConfigDir do not exist,
	// and if the user is not running the "--setup" command,
	// then exit with an error message and usage information
	// check for --setup
	if !options.Setup {
		for _, dir := range []string{srcDir, partsDir, finalDir, ConfigDir} {
			if _, err := os.Stat(dir); err != nil {
				exitIfMissingDir(dir)
			}
		}
	} else {

		// write README to README.md (overwrite if it already exists)
		err = ioutil.WriteFile("README.md", []byte(README), 0644)
		if err != nil {
			fmt.Println(Orange + "warning: " + err.Error() + Reset)
		}

		// also print README to stdout
		fmt.Println(README)

	}

	// write out a .gitignore if one doesn't exist:
	if _, err := os.Stat(".gitignore"); os.IsNotExist(err) {
		err = ioutil.WriteFile(".gitignore", []byte(`# .gitignore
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
vendor/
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

	if _, err := os.Stat(ConfigDir); err != nil {
		fmt.Println(OrangeBG+"warning:", ConfigDir, "does not exist, creating..", Reset)
		os.MkdirAll(ConfigDir, 0755)
	}

	if _, err := os.Stat(partsDir); err != nil {
		fmt.Println(OrangeBG+"warning:", partsDir, "does not exist, creating..", Reset)
		os.MkdirAll(partsDir, 0755)
	}

	if _, err := os.Stat(srcDir); err != nil {
		fmt.Println(OrangeBG+"warning:", srcDir, "does not exist, creating..", Reset)
		os.MkdirAll(srcDir, 0755)
	}

	if _, err := os.Stat(finalDir); err != nil {
		fmt.Println(OrangeBG+"warning:", finalDir, "does not exist, creating..", Reset)
		os.MkdirAll(finalDir, 0755)
	}

	// remove trailing slashes from the directories
	srcDir = strings.TrimSuffix(srcDir, "/")
	partsDir = strings.TrimSuffix(partsDir, "/")
	finalDir = strings.TrimSuffix(finalDir, "/")

	return options, srcDir, partsDir, finalDir
}

func mainProcessLoop(srcDir, partsDir, finalDir string) error {
	finalFilenamesMutex.Lock()
	finalFilenames = nil
	finalFilenamesMutex.Unlock()

	frontMatterLock.Lock()
	frontMatters = make(map[string]map[string]string)
	frontMatterLock.Unlock()

	// read the site config file (mutex not needed yet)
	SiteConfig = SiteConfigStruct{
		MaxProcessFileSize: 50000, // 50kb
		ProcessedExtensions: []string{
			".html",
			".md",
		},
	}
	readSiteConfig()
	err := processSiteConfig()
	if err != nil {
		fmt.Println(Orange + "warning: " + err.Error() + Reset)
	}
	err = writeSiteConfig()
	if err != nil {
		fmt.Println(Orange + "warning: " + err.Error() + Reset)
	}

	// prefix . to any extensions that don't have one
	for i, ext := range SiteConfig.ProcessedExtensions {
		if !strings.HasPrefix(ext, ".") {
			SiteConfig.ProcessedExtensions[i] = "." + ext
		}
	}

	PrettyPrint("SiteConfig", SiteConfig)
	// NeverConvertIndexToSubdirs bool              `yaml:"never_convert_index_to_subdirs"`
	// GlobalFrontMatter     map[string]string `yaml:"global_front_matter"`
	// PostBuildCommand      string            `yaml:"post_build_command"`
	fmt.Println(Orange+"[i] NeverConvertIndexToSubdirs: "+Reset, SiteConfig.NeverConvertIndexToSubdirs)
	fmt.Println(Orange+"[i] PostBuildCommand: "+Reset, SiteConfig.PostBuildCommand)
	for k, v := range SiteConfig.GlobalFrontMatter {
		fmt.Println(Orange+"[i] GlobalFrontMatter: "+Reset, k+":", v)
	}

	fmt.Println(Orange+"[i]"+Reset, Orange+"Getting partials..."+Reset)

	// Get the parts.
	parts := getPartials(partsDir)

	// Get the src listing
	fmt.Println(Orange+"[i]"+Reset, Orange+"Getting src listing..."+Reset)
	srcListing, err := FindFiles(srcDir)
	if err != nil {
		log.Fatal(Red + "error during FindFiles: " + err.Error() + Reset)
	}

	// Process the src concurrently, up to MAX_CONCURRENT_PAGES.
	swg := sizedwaitgroup.New(MAX_CONCURRENT_PAGES)

	// Create directories first
	for _, fileMetadata := range *srcListing {

		file := fileMetadata.Info
		filePath := fileMetadata.Path
		basePath := strings.TrimPrefix(filePath, srcDir+"/")

		// skip processing the src Directory itself
		if file.Name() == srcDir {
			continue
		}

		// create directory in finalDir if this is a directory
		if file.IsDir() {
			// fmt.Println(Green+"[d]"+Reset, Green+basePath+Reset)
			err := os.MkdirAll(finalDir+"/"+basePath, 0755)
			if err != nil {
				log.Fatal(Red + "error during mainProcessLoop(2): " + err.Error() + Reset)
			}
			continue
		} else {
			// fmt.Println(Green+"[f]"+Reset, Green+basePath+Reset)
		}
	}

	fmt.Println(Orange+"[i]"+Reset, Orange+"Processing Files..."+Reset)

	// finally, process the files concurrently
	for _, fileMetadata := range *srcListing {

		file := fileMetadata.Info
		filePath := fileMetadata.Path

		// skip processing the config file
		if file.Name() == "config.yaml" {
			continue
		}
		// skip if this is a previously-generated frontmatter database file
		if file.Name() == ConfigDir+"frontmatters.yaml" {
			continue
		}

		// skip if this is a dotfile
		if strings.HasPrefix(file.Name(), ".") {
			continue
		}

		// skip processing the src Directory itself
		if file.Name() == srcDir {
			continue
		}

		// skip processing the final Directory itself
		if file.Name() == finalDir {
			continue
		}

		swg.Add()

		go processPage(srcListing, srcDir, filePath, file, finalDir, parts, &swg)

	}
	swg.Wait()

	fmt.Println(Orange+"[i]"+Reset, Orange+"Cleaning up..."+Reset)

	// delete unused files from finalDir
	removeOldHtmlFiles(finalDir)

	// PrettyPrintMapOfMaps("frontMatters", frontMatters)
	writeFrontMatterDatabaseToSrcDir(srcDir)

	// execute the post-build command
	if SiteConfig.PostBuildCommand != "" {
		fmt.Println(Orange+"[i]"+Reset, Orange+"Executing post-build command..."+Reset)
		cmd := exec.Command("sh", "-c", SiteConfig.PostBuildCommand)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		err := cmd.Run()
		if err != nil {
			fmt.Println(Red + "error: " + err.Error() + Reset)
		}
	}

	return nil

}

// in-memory frontMatter database
var frontMatters = make(map[string]map[string]string)
var frontMatterLock sync.Mutex

func addToFrontMatterDatabase(srcName string, frontMatter map[string]string) {
	frontMatterLock.Lock()
	frontMatters[srcName] = frontMatter
	frontMatterLock.Unlock()
}

func writeFrontMatterDatabaseToSrcDir(srcDir string) {
	frontMatterLock.Lock()
	defer frontMatterLock.Unlock()
	frontMatterBytes, err := yaml.Marshal(frontMatters)
	if err != nil {
		log.Fatal(Red + "error during writeFrontMatterDatabaseToSrcDir(1): " + err.Error() + Reset)
	}
	err = ioutil.WriteFile(filepath.Join(ConfigDir, "frontmatters.yaml"), frontMatterBytes, 0644)
	if err != nil {
		log.Fatal(Red + "error during writeFrontMatterDatabaseToSrcDir(2): " + err.Error() + Reset)
	}
}

// check if the string is in the array
func contains(array []string, str string) bool {
	for _, a := range array {
		if a == str {
			return true
		}
	}
	return false
}

// given a multi-line string (content) containing another string (keyName),
// determine the identation of the line containing keyName.
func getIndent(content, keyName string) string {
	lines := strings.Split(content, "\n")
	for _, line := range lines {
		if strings.Contains(line, keyName) {
			return line[:len(line)-len(strings.TrimLeft(line, " \t"))]
		}
	}
	return ""
}

// indent the content by the number of spaces in the indent string
func indentContent(content, indent string) string {
	if indent == "" {
		return content
	}
	lines := strings.Split(content, string([]byte{'\n'}))
	for i, line := range lines {
		if i > 0 {
			lines[i] = indent + line
		}
	}
	indented := strings.Join(lines, "\n")
	return indented

}

// convertToHtml converts markdown to html.
func convertToHtml(markdown string) string {
	built := string(blackfriday.Run([]byte(markdown)))
	return built

}

func _copyFile(source, destination string) error {
	sourceFile, err := os.Open(source)
	if err != nil {
		return err
	}
	defer sourceFile.Close()

	destinationFile, err := os.Create(destination)
	if err != nil {
		return err
	}
	defer destinationFile.Close()

	_, err = io.Copy(destinationFile, sourceFile)
	if err != nil {
		return err
	}

	// slower, but more reliable
	if false {
		err = destinationFile.Sync()
		if err != nil {
			return err
		}
	}
	return nil
}

func copyFile(source, destination string) error {
	// copy file from source to destination, but only if the source file is newer
	// than the destination file.

	// get the source file info
	sourceInfo, err := os.Stat(source)
	if err != nil {
		return err
	}

	// if it's a directory, skip
	if sourceInfo.IsDir() {
		return nil
	}

	if !sourceInfo.Mode().IsRegular() {
		return fmt.Errorf("%s is not a regular file", source)
	}

	// create the destination subdirectories if they don't exist
	destinationDir := filepath.Dir(destination)
	if _, err := os.Stat(destinationDir); os.IsNotExist(err) {
		err = os.MkdirAll(destinationDir, 0755)
		if err != nil {
			return err
		}
	}

	// get the destination file info
	destinationInfo, err := os.Stat(destination)
	if err != nil {
		return _copyFile(source, destination)
	}

	// if the source file is newer than the destination file, copy it
	if sourceInfo.ModTime().After(destinationInfo.ModTime()) {
		return _copyFile(source, destination)
	}

	return nil
}

func main() {

	fmt.Println("\n"+Green+"[i] htmlrocket", version+Reset)
	fmt.Println("")

	// Get the src directory and the parts directory from the command line.
	options, srcDir, partsDir, finalDir := parseCommandLine()

	// start the main process loop
	err := mainProcessLoop(srcDir, partsDir, finalDir)
	if err != nil {
		log.Fatal(Red + "error during main(1): " + err.Error() + Reset)
	}

	if options.Once {
		fmt.Println(Orange+"[i]"+Reset, Orange+"Build finished; exiting because --once was set."+Reset)
		return
	}

	// watch for changes to the src or parts directory
	// and rebuild the site when changes are detected

	fmt.Println(Orange+"[i]"+Reset, Orange+"Watching for changes..."+Reset)

	// only process when the following events occur:
	//  * close_write
	//  * moved_to
	//  * moved_from
	//  * delete
	// unfortunately, these events don't exactly line up with fsnotify, and the author won't accept a PR to fix it

	// so, switching to the notify library, which does have the correct events
	// we need to watch only the src and parts directories, and not the final directory
	// also, ignore changes to dotfiles.

	c := make(chan notify.EventInfo, 1)

	// watch the src directory (recursively)
	if err := notify.Watch(srcDir+"/...", c, notify.InMovedFrom, notify.InMovedTo, notify.Remove, notify.InCloseWrite); err != nil {
		log.Fatal(Red + "error during NotifyWatch on srcDir: " + err.Error() + Reset)
	}
	defer notify.Stop(c)

	// watch the parts directory (recursively)
	if err := notify.Watch(partsDir+"/...", c, notify.InMovedFrom, notify.InMovedTo, notify.Remove, notify.InCloseWrite); err != nil {
		log.Fatal(Red + "error during NotifyWatch on partsDir: " + err.Error() + Reset)
	}
	defer notify.Stop(c)

	// Wait for events.
	for ei := range c {

		baseFilename := filepath.Base(ei.Path())

		// ignore dotfiles
		if strings.HasPrefix(baseFilename, ".") {
			continue
		}

		if strings.HasSuffix(baseFilename, "~") ||
			strings.HasSuffix(baseFilename, ".swp") ||
			strings.HasSuffix(baseFilename, ".swx") ||
			strings.HasSuffix(baseFilename, ".swo") ||
			strings.HasSuffix(baseFilename, ".swm") {
			// delay the rebuild, to allow for multiple changes to be detected
			time.Sleep(50 * time.Millisecond)
		}

		fmt.Println(Orange+"Detected event:", ei.Event(), "on file:", ei.Path()+Reset)

		// delay the build in order to allow things to "settle"
		time.Sleep(50 * time.Millisecond)

		// call the main process loop
		err := mainProcessLoop(srcDir, partsDir, finalDir)
		if err != nil {
			log.Fatal(Red + "error during main(2): " + err.Error() + Reset)
		}

	}

}
