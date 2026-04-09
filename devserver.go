package main

import (
	"bytes"
	"fmt"
	"io/ioutil"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const liveReloadEventsPath = "/__htmlrocket/events"
const liveReloadScriptPath = "/__htmlrocket/live-reload.js"

type devEvent struct {
	Name string
	Data string
}

type reloadHub struct {
	mu      sync.Mutex
	clients map[chan devEvent]struct{}
}

func newReloadHub() *reloadHub {
	return &reloadHub{clients: make(map[chan devEvent]struct{})}
}

func (h *reloadHub) subscribe() (chan devEvent, func()) {
	ch := make(chan devEvent, 8)

	h.mu.Lock()
	h.clients[ch] = struct{}{}
	h.mu.Unlock()

	cancel := func() {
		h.mu.Lock()
		if _, ok := h.clients[ch]; ok {
			delete(h.clients, ch)
			close(ch)
		}
		h.mu.Unlock()
	}

	return ch, cancel
}

func (h *reloadHub) broadcast(event devEvent) {
	h.mu.Lock()
	defer h.mu.Unlock()

	for ch := range h.clients {
		select {
		case ch <- event:
		default:
		}
	}
}

type DevServer struct {
	rootDir    string
	host       string
	port       int
	liveReload bool
	hub        *reloadHub
	server     *http.Server
}

func NewDevServer(rootDir, host string, port int, liveReload bool) *DevServer {
	ds := &DevServer{
		rootDir:    rootDir,
		host:       host,
		port:       port,
		liveReload: liveReload,
		hub:        newReloadHub(),
	}

	mux := http.NewServeMux()
	mux.HandleFunc(liveReloadEventsPath, ds.handleLiveReloadEvents)
	mux.HandleFunc(liveReloadScriptPath, ds.handleLiveReloadScript)
	mux.HandleFunc("/", ds.handleStatic)

	ds.server = &http.Server{
		Addr:    fmt.Sprintf("%s:%d", host, port),
		Handler: mux,
	}

	return ds
}

func (ds *DevServer) ListenAndServe() error {
	fmt.Println(Orange+"[i]"+Reset, Orange+"Serving final/ at "+ds.displayURL()+Reset)
	fmt.Println(Orange+"[i]"+Reset, Orange+"Listening on "+ds.server.Addr+Reset)
	return ds.server.ListenAndServe()
}

func (ds *DevServer) NotifyReload() {
	if !ds.liveReload {
		return
	}
	ds.hub.broadcast(devEvent{Name: "reload", Data: "reload"})
}

func (ds *DevServer) NotifyBuilding() {
	if !ds.liveReload {
		return
	}
	ds.hub.broadcast(devEvent{Name: "building", Data: "building"})
}

func (ds *DevServer) NotifyWatching() {
	if !ds.liveReload {
		return
	}
	ds.hub.broadcast(devEvent{Name: "watching", Data: "watching"})
}

func (ds *DevServer) NotifyBuildError(err error) {
	if !ds.liveReload {
		return
	}

	message := "build failed"
	if err != nil {
		message = err.Error()
	}
	ds.hub.broadcast(devEvent{Name: "build-error", Data: message})
}

func (ds *DevServer) displayURL() string {
	host := ds.host
	if host == "0.0.0.0" {
		host = "localhost"
	}
	return fmt.Sprintf("http://%s:%d/", host, ds.port)
}

func (ds *DevServer) handleLiveReloadEvents(w http.ResponseWriter, r *http.Request) {
	if !ds.liveReload {
		http.NotFound(w, r)
		return
	}

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	ch, cancel := ds.hub.subscribe()
	defer cancel()

	fmt.Fprintf(w, ": htmlrocket live reload\n\n")
	flusher.Flush()

	heartbeat := time.NewTicker(15 * time.Second)
	defer heartbeat.Stop()

	for {
		select {
		case <-r.Context().Done():
			return
		case <-heartbeat.C:
			fmt.Fprintf(w, ": keepalive\n\n")
			flusher.Flush()
		case event, ok := <-ch:
			if !ok {
				return
			}
			fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event.Name, sanitizeSSEData(event.Data))
			flusher.Flush()
		}
	}
}

func (ds *DevServer) handleLiveReloadScript(w http.ResponseWriter, r *http.Request) {
	if !ds.liveReload {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
	_, _ = w.Write([]byte(`(() => {
  const badge = document.createElement("div");
  badge.textContent = "htmlRocket: connecting";
  badge.setAttribute("data-htmlrocket-live-reload", "true");
  badge.style.cssText = "position:fixed;right:12px;bottom:12px;z-index:2147483647;padding:8px 10px;border-radius:999px;background:#111;color:#fff;font:12px/1.2 monospace;opacity:.85;box-shadow:0 4px 18px rgba(0,0,0,.2)";
  const setState = (text, ok) => {
    badge.textContent = text;
    badge.style.background = ok ? "#0b6e4f" : "#7a1f1f";
  };
  const mount = () => {
    if (!document.body || document.querySelector("[data-htmlrocket-live-reload]")) return;
    document.body.appendChild(badge);
  };
  mount();
  document.addEventListener("DOMContentLoaded", mount, { once: true });
  const stream = new EventSource("` + liveReloadEventsPath + `");
  stream.addEventListener("open", () => setState("htmlRocket: watching", true));
  stream.addEventListener("error", () => setState("htmlRocket: reconnecting", false));
  stream.addEventListener("building", () => setState("htmlRocket: building", true));
  stream.addEventListener("watching", () => setState("htmlRocket: watching", true));
  stream.addEventListener("build-error", (event) => {
    const detail = event.data ? ": " + event.data : "";
    setState("htmlRocket: build error" + detail, false);
  });
  stream.addEventListener("reload", () => {
    setState("htmlRocket: reloading", true);
    window.location.reload();
  });
})();`))
}

func (ds *DevServer) handleStatic(w http.ResponseWriter, r *http.Request) {
	resolvedPath, err := ds.resolveRequestPath(r.URL.Path)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	if strings.HasSuffix(strings.ToLower(resolvedPath), ".html") {
		ds.serveHTML(w, r, resolvedPath)
		return
	}

	http.ServeFile(w, r, resolvedPath)
}

func (ds *DevServer) serveHTML(w http.ResponseWriter, r *http.Request, filename string) {
	content, err := ioutil.ReadFile(filename)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	if ds.liveReload {
		content = injectLiveReload(content)
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	http.ServeContent(w, r, filename, time.Time{}, bytes.NewReader(content))
}

func injectLiveReload(content []byte) []byte {
	snippet := []byte(`<script src="` + liveReloadScriptPath + `"></script>`)
	lower := strings.ToLower(string(content))
	if strings.Contains(lower, liveReloadScriptPath) {
		return content
	}

	idx := strings.LastIndex(lower, "</body>")
	if idx == -1 {
		return append(content, snippet...)
	}

	injected := make([]byte, 0, len(content)+len(snippet))
	injected = append(injected, content[:idx]...)
	injected = append(injected, snippet...)
	injected = append(injected, content[idx:]...)
	return injected
}

func sanitizeSSEData(data string) string {
	data = strings.ReplaceAll(data, "\r\n", "\n")
	data = strings.ReplaceAll(data, "\r", "\n")
	data = strings.ReplaceAll(data, "\n", "\\n")
	return data
}

func (ds *DevServer) resolveRequestPath(requestPath string) (string, error) {
	cleanedURLPath := path.Clean("/" + requestPath)
	if strings.HasSuffix(requestPath, "/") && !strings.HasSuffix(cleanedURLPath, "/") {
		cleanedURLPath += "/"
	}

	candidatePaths := []string{}

	if strings.HasSuffix(cleanedURLPath, "/") {
		candidatePaths = append(candidatePaths, filepath.Join(ds.rootDir, filepath.FromSlash(strings.TrimPrefix(cleanedURLPath, "/")), "index.html"))
	} else {
		candidatePaths = append(candidatePaths, filepath.Join(ds.rootDir, filepath.FromSlash(strings.TrimPrefix(cleanedURLPath, "/"))))
		if path.Ext(cleanedURLPath) == "" {
			candidatePaths = append(candidatePaths, filepath.Join(ds.rootDir, filepath.FromSlash(strings.TrimPrefix(cleanedURLPath, "/")), "index.html"))
		}
	}

	rootAbs, err := filepath.Abs(ds.rootDir)
	if err != nil {
		return "", err
	}

	for _, candidate := range candidatePaths {
		candidateAbs, err := filepath.Abs(candidate)
		if err != nil {
			continue
		}
		if candidateAbs != rootAbs && !strings.HasPrefix(candidateAbs, rootAbs+string(filepath.Separator)) {
			continue
		}

		info, err := os.Stat(candidateAbs)
		if err != nil || info.IsDir() {
			continue
		}
		return candidateAbs, nil
	}

	return "", fmt.Errorf("not found")
}
