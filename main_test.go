package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseArgsRecognizesSupportedFlags(t *testing.T) {
	got, err := parseArgs([]string{"htmlrocket", "dev", "--setup", "--once", "--help", "--host", "127.0.0.1", "--port", "9090"})
	if err != nil {
		t.Fatalf("parseArgs() error = %v", err)
	}

	if got.Command != CommandDev || !got.Setup || !got.Once || !got.Help {
		t.Fatalf("parseArgs() = %+v, want dev command with supported flags enabled", got)
	}

	if got.Host != "127.0.0.1" || got.Port != 9090 {
		t.Fatalf("parseArgs() = %+v, want host/port overrides", got)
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
	for _, fragment := range []string{"build", "dev", "serve", "--setup", "--once", "--host", "--port", "--help"} {
		if !strings.Contains(usage, fragment) {
			t.Fatalf("usage missing %q: %s", fragment, usage)
		}
	}
}

func TestParseArgsBuildCommandForcesOnce(t *testing.T) {
	got, err := parseArgs([]string{"htmlrocket", "build"})
	if err != nil {
		t.Fatalf("parseArgs() error = %v", err)
	}

	if got.Command != CommandBuild || !got.Once {
		t.Fatalf("parseArgs() = %+v, want build command with once enabled", got)
	}
}

func TestParseArgsServeRejectsOnce(t *testing.T) {
	_, err := parseArgs([]string{"htmlrocket", "serve", "--once"})
	if err == nil {
		t.Fatal("parseArgs() expected error for serve --once")
	}
}

func TestParseArgsServeRejectsSetup(t *testing.T) {
	_, err := parseArgs([]string{"htmlrocket", "serve", "--setup"})
	if err == nil {
		t.Fatal("parseArgs() expected error for serve --setup")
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

	if options.Command != CommandDev || !options.Setup || !options.Once {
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

func TestDevServerResolvesCleanURLAndInjectsLiveReload(t *testing.T) {
	tmpDir := t.TempDir()
	finalDir := filepath.Join(tmpDir, "final")
	if err := os.MkdirAll(filepath.Join(finalDir, "about"), 0755); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}
	if err := os.WriteFile(filepath.Join(finalDir, "about", "index.html"), []byte("<html><body><h1>About</h1></body></html>"), 0644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	server := NewDevServer(finalDir, "127.0.0.1", 8080, true)
	req := httptest.NewRequest(http.MethodGet, "/about/", nil)
	rec := httptest.NewRecorder()

	server.server.Handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}

	body := rec.Body.String()
	if !strings.Contains(body, "<h1>About</h1>") {
		t.Fatalf("body missing page content: %q", body)
	}
	if !strings.Contains(body, liveReloadScriptPath) {
		t.Fatalf("body missing live reload injection: %q", body)
	}
}

func TestDevServerDoesNotListDirectories(t *testing.T) {
	tmpDir := t.TempDir()
	finalDir := filepath.Join(tmpDir, "final")
	if err := os.MkdirAll(filepath.Join(finalDir, "assets"), 0755); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}

	server := NewDevServer(finalDir, "127.0.0.1", 8080, false)
	req := httptest.NewRequest(http.MethodGet, "/assets/", nil)
	rec := httptest.NewRecorder()

	server.server.Handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
}

func TestDevServerServesExistingAssetWithoutInjection(t *testing.T) {
	tmpDir := t.TempDir()
	finalDir := filepath.Join(tmpDir, "final")
	if err := os.MkdirAll(finalDir, 0755); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}
	if err := os.WriteFile(filepath.Join(finalDir, "site.css"), []byte("body{color:red}"), 0644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	server := NewDevServer(finalDir, "127.0.0.1", 8080, true)
	req := httptest.NewRequest(http.MethodGet, "/site.css", nil)
	rec := httptest.NewRecorder()

	server.server.Handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if strings.Contains(rec.Body.String(), liveReloadScriptPath) {
		t.Fatalf("unexpected live reload injection in asset response: %q", rec.Body.String())
	}
}

func TestDevServerRejectsPathTraversal(t *testing.T) {
	tmpDir := t.TempDir()
	finalDir := filepath.Join(tmpDir, "final")
	if err := os.MkdirAll(finalDir, 0755); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}
	if err := os.WriteFile(filepath.Join(tmpDir, "secret.txt"), []byte("hidden"), 0644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	server := NewDevServer(finalDir, "127.0.0.1", 8080, false)
	_, err := server.resolveRequestPath("/../secret.txt")
	if err == nil {
		t.Fatal("resolveRequestPath() expected traversal to fail")
	}
}

func TestWriteFileAtomicallyUsesTempFileAndLeavesNoTmpArtifacts(t *testing.T) {
	tmpDir := t.TempDir()
	target := filepath.Join(tmpDir, "nested", "output.txt")

	if err := writeFileAtomically(target, []byte("hello"), 0640); err != nil {
		t.Fatalf("writeFileAtomically() error = %v", err)
	}

	content, err := os.ReadFile(target)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if string(content) != "hello" {
		t.Fatalf("content = %q, want %q", string(content), "hello")
	}

	matches, err := filepath.Glob(filepath.Join(filepath.Dir(target), ".htmlrocket-tmp-*"))
	if err != nil {
		t.Fatalf("Glob() error = %v", err)
	}
	if len(matches) != 0 {
		t.Fatalf("unexpected tmp files left behind: %v", matches)
	}
}

func TestCopyFileAtomicallyLeavesNoTmpArtifacts(t *testing.T) {
	tmpDir := t.TempDir()
	source := filepath.Join(tmpDir, "source.txt")
	target := filepath.Join(tmpDir, "out", "copied.txt")

	if err := os.WriteFile(source, []byte("copied"), 0644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	if err := copyFileAtomically(source, target, 0644); err != nil {
		t.Fatalf("copyFileAtomically() error = %v", err)
	}

	content, err := os.ReadFile(target)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if string(content) != "copied" {
		t.Fatalf("content = %q, want %q", string(content), "copied")
	}

	matches, err := filepath.Glob(filepath.Join(filepath.Dir(target), ".htmlrocket-tmp-*"))
	if err != nil {
		t.Fatalf("Glob() error = %v", err)
	}
	if len(matches) != 0 {
		t.Fatalf("unexpected tmp files left behind: %v", matches)
	}
}

func TestSanitizeSSEDataFlattensNewlines(t *testing.T) {
	got := sanitizeSSEData("line 1\r\nline 2\nline 3\rline 4")
	want := "line 1\\nline 2\\nline 3\\nline 4"
	if got != want {
		t.Fatalf("sanitizeSSEData() = %q, want %q", got, want)
	}
}

func TestLiveReloadScriptMentionsBuildLifecycleEvents(t *testing.T) {
	server := NewDevServer(t.TempDir(), "127.0.0.1", 8080, true)
	req := httptest.NewRequest(http.MethodGet, liveReloadScriptPath, nil)
	rec := httptest.NewRecorder()

	server.server.Handler.ServeHTTP(rec, req)

	body := rec.Body.String()
	for _, fragment := range []string{"building", "watching", "build-error", "reload", "swapStylesheet", "css updated"} {
		if !strings.Contains(body, fragment) {
			t.Fatalf("live reload script missing %q: %q", fragment, body)
		}
	}
}

func TestInferReloadHintUsesCSSSwapForSourceStylesheets(t *testing.T) {
	got := inferReloadHint("src", "parts", "final", filepath.Join("src", "css", "site.css"))
	want := "css:/css/site.css"
	if got != want {
		t.Fatalf("inferReloadHint() = %q, want %q", got, want)
	}
}

func TestInferReloadHintUsesFullReloadForPartsAndMarkdown(t *testing.T) {
	for _, changed := range []string{
		filepath.Join("parts", "layout.html"),
		filepath.Join("src", "post.md"),
		filepath.Join("src", "app.js"),
	} {
		if got := inferReloadHint("src", "parts", "final", changed); got != "reload" {
			t.Fatalf("inferReloadHint(%q) = %q, want reload", changed, got)
		}
	}
}
