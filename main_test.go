package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseArgsRecognizesSupportedFlags(t *testing.T) {
	got, err := parseArgs([]string{"htmlrocket", "--setup", "--once", "--help"})
	if err != nil {
		t.Fatalf("parseArgs() error = %v", err)
	}

	if !got.Setup || !got.Once || !got.Help {
		t.Fatalf("parseArgs() = %+v, want all supported flags enabled", got)
	}
}

func TestParseArgsRejectsUnknownFlags(t *testing.T) {
	_, err := parseArgs([]string{"htmlrocket", "--wat"})
	if err == nil {
		t.Fatal("parseArgs() expected error for unknown flag")
	}

	if !strings.Contains(err.Error(), "unknown argument") {
		t.Fatalf("parseArgs() error = %v, want unknown argument error", err)
	}
}

func TestGetUsageMentionsAllFlags(t *testing.T) {
	usage := getUsage()
	for _, flag := range []string{"--setup", "--once", "--help"} {
		if !strings.Contains(usage, flag) {
			t.Fatalf("usage missing %q: %s", flag, usage)
		}
	}
}

func TestGenerateOutputFilename(t *testing.T) {
	tmpDir := t.TempDir()
	finalDir := filepath.Join(tmpDir, "final")

	SiteConfig = SiteConfigStruct{}

	finalFilenamesMutex.Lock()
	finalFilenames = nil
	finalFilenamesMutex.Unlock()

	got := generateOutputFilename(finalDir, "/about.md")
	want := filepath.Join(finalDir, "about", "index.html")
	if got != want {
		t.Fatalf("generateOutputFilename() = %q, want %q", got, want)
	}

	if _, err := os.Stat(filepath.Join(finalDir, "about")); err != nil {
		t.Fatalf("expected nested output directory to be created: %v", err)
	}

	SiteConfig.NeverConvertIndexToSubdirs = true
	got = generateOutputFilename(finalDir, "/about.md")
	want = filepath.Join(finalDir, "about.html")
	if got != want {
		t.Fatalf("generateOutputFilename() with subdirs disabled = %q, want %q", got, want)
	}
}

func TestReplacePlaceholdersReachesFixedPoint(t *testing.T) {
	SiteConfig = SiteConfigStruct{
		GlobalFrontMatter: map[string]string{
			"site_name": "htmlRocket",
		},
	}

	content := "{{shell}}\n<footer>{{site_name}}</footer>"
	frontMatter := map[string]string{
		"title": "Hello World",
	}
	parts := map[string]string{
		"shell": "<article>\n\t{{body}}\n</article>",
		"body":  "<h1>{{title}}</h1>",
	}

	got := replacePlaceholders(content, frontMatter, parts)
	want := "<article>\n\t<h1>Hello World</h1>\n</article>\n<footer>htmlRocket</footer>"
	if got != want {
		t.Fatalf("replacePlaceholders() = %q, want %q", got, want)
	}
}

func TestReplacePlaceholdersPreservesSpaceIndentation(t *testing.T) {
	SiteConfig = SiteConfigStruct{}

	content := "<section>\n    {{body}}\n</section>"
	parts := map[string]string{
		"body": "<div>\n<p>Hello</p>\n</div>",
	}

	got := replacePlaceholders(content, nil, parts)
	want := "<section>\n    <div>\n    <p>Hello</p>\n    </div>\n</section>"
	if got != want {
		t.Fatalf("replacePlaceholders() with spaces = %q, want %q", got, want)
	}
}

func TestGetFrontMatterParsesSimpleBlock(t *testing.T) {
	src := `---
# comment
title:  Hello World
slug: test-page
---
<p>{{title}}</p>`

	frontMatter, content := getFrontMatter("src/page.md", src)

	if frontMatter["title"] != "Hello World" {
		t.Fatalf("title = %q, want %q", frontMatter["title"], "Hello World")
	}

	if frontMatter["slug"] != "test-page" {
		t.Fatalf("slug = %q, want %q", frontMatter["slug"], "test-page")
	}

	if content != "<p>{{title}}</p>" {
		t.Fatalf("content = %q, want %q", content, "<p>{{title}}</p>")
	}
}

func TestMainProcessLoopResetsStateAndCleansOutputs(t *testing.T) {
	tmpDir := t.TempDir()
	prevDir, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd() error = %v", err)
	}
	if err := os.Chdir(tmpDir); err != nil {
		t.Fatalf("Chdir(%q) error = %v", tmpDir, err)
	}
	defer func() {
		_ = os.Chdir(prevDir)
	}()

	for _, dir := range []string{"src", "parts", "final", "htmlrocket"} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatalf("MkdirAll(%q) error = %v", dir, err)
		}
	}

	ConfigDir = "htmlrocket"

	if err := os.WriteFile(filepath.Join("parts", "layout.html"), []byte("<main>{{body}}</main>"), 0644); err != nil {
		t.Fatalf("WriteFile(layout) error = %v", err)
	}
	if err := os.WriteFile(filepath.Join("parts", "body.html"), []byte("<h1>{{title}}</h1>"), 0644); err != nil {
		t.Fatalf("WriteFile(body) error = %v", err)
	}
	if err := os.WriteFile(filepath.Join("src", "about.md"), []byte("---\ntitle: About\n---\n{{layout}}"), 0644); err != nil {
		t.Fatalf("WriteFile(about) error = %v", err)
	}
	if err := os.WriteFile(filepath.Join("src", "asset.txt"), []byte("copied"), 0644); err != nil {
		t.Fatalf("WriteFile(asset) error = %v", err)
	}

	if err := mainProcessLoop("src", "parts", "final"); err != nil {
		t.Fatalf("mainProcessLoop() first run error = %v", err)
	}

	aboutOutput := filepath.Join("final", "about", "index.html")
	aboutBytes, err := os.ReadFile(aboutOutput)
	if err != nil {
		t.Fatalf("ReadFile(%q) error = %v", aboutOutput, err)
	}
	if !strings.Contains(string(aboutBytes), "<main>") || !strings.Contains(string(aboutBytes), "About") {
		t.Fatalf("unexpected about output: %q", string(aboutBytes))
	}

	assetBytes, err := os.ReadFile(filepath.Join("final", "asset.txt"))
	if err != nil {
		t.Fatalf("ReadFile(asset) error = %v", err)
	}
	if string(assetBytes) != "copied" {
		t.Fatalf("copied asset = %q, want %q", string(assetBytes), "copied")
	}

	if _, err := os.Stat(filepath.Join("htmlrocket", "config.yaml")); err != nil {
		t.Fatalf("expected config file to be created: %v", err)
	}

	if err := os.Remove(filepath.Join("src", "about.md")); err != nil {
		t.Fatalf("Remove(about) error = %v", err)
	}
	if err := os.WriteFile(filepath.Join("src", "contact.md"), []byte("---\ntitle: Contact\n---\n{{layout}}"), 0644); err != nil {
		t.Fatalf("WriteFile(contact) error = %v", err)
	}

	if err := mainProcessLoop("src", "parts", "final"); err != nil {
		t.Fatalf("mainProcessLoop() second run error = %v", err)
	}

	if _, err := os.Stat(aboutOutput); !os.IsNotExist(err) {
		t.Fatalf("expected stale output %q to be removed, got err=%v", aboutOutput, err)
	}

	frontMatterBytes, err := os.ReadFile(filepath.Join("htmlrocket", "frontmatters.yaml"))
	if err != nil {
		t.Fatalf("ReadFile(frontmatters) error = %v", err)
	}
	frontMatterDump := string(frontMatterBytes)
	if strings.Contains(frontMatterDump, "src/about.md") {
		t.Fatalf("stale front matter remained after rebuild: %q", frontMatterDump)
	}
	if !strings.Contains(frontMatterDump, "src/contact.md") {
		t.Fatalf("expected new front matter to be written: %q", frontMatterDump)
	}
}

func TestParseCommandLineCreatesSiteDuringSetupOnce(t *testing.T) {
	tmpDir := t.TempDir()
	prevDir, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd() error = %v", err)
	}
	prevArgs := os.Args
	defer func() {
		os.Args = prevArgs
		_ = os.Chdir(prevDir)
	}()

	if err := os.Chdir(tmpDir); err != nil {
		t.Fatalf("Chdir(%q) error = %v", tmpDir, err)
	}

	os.Args = []string{"htmlrocket", "--setup", "--once"}
	options, srcDir, partsDir, finalDir := parseCommandLine()

	if !options.Setup || !options.Once {
		t.Fatalf("options = %+v, want setup and once enabled", options)
	}

	if srcDir != "src" || partsDir != "parts" || finalDir != "final" {
		t.Fatalf("dirs = %q %q %q", srcDir, partsDir, finalDir)
	}

	for _, dir := range []string{"src", "parts", "final", "htmlrocket"} {
		if info, err := os.Stat(dir); err != nil || !info.IsDir() {
			t.Fatalf("expected %s to exist after setup: info=%v err=%v", dir, info, err)
		}
	}

	if _, err := os.Stat("README.md"); err != nil {
		t.Fatalf("expected README.md to be written during setup: %v", err)
	}

	if _, err := os.Stat(".gitignore"); err != nil {
		t.Fatalf("expected .gitignore to be written during setup: %v", err)
	}
}

func Example_getUsage() {
	fmt.Println(strings.Contains(getUsage(), "--once"))
	// Output:
	// true
}
