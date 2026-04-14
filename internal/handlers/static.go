package handlers

import (
	"net/http"
	"os"
	"path/filepath"

	"soccer-stats/internal/debug"
)

type StaticHandler struct {
	staticDir string
}

func NewStaticHandler(staticDir string) *StaticHandler {
	return &StaticHandler{staticDir: staticDir}
}

func (h *StaticHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	requestPath := filepath.Clean(r.URL.Path)
	debug.Logf("servindo arquivo estatico path=%s", requestPath)
	if requestPath == "." || requestPath == "/" {
		h.serveIndex(w, r)
		return
	}

	fullPath := filepath.Join(h.staticDir, requestPath)
	if fileInfo, err := os.Stat(fullPath); err == nil && !fileInfo.IsDir() {
		http.FileServer(http.Dir(h.staticDir)).ServeHTTP(w, r)
		return
	}

	h.serveIndex(w, r)
}

func (h *StaticHandler) serveIndex(w http.ResponseWriter, r *http.Request) {
	indexPath := filepath.Join(h.staticDir, "index.html")
	if _, err := os.Stat(indexPath); err != nil {
		debug.Logf("index.html nao encontrado em %s: %v", indexPath, err)
		http.Error(w, "frontend build not found", http.StatusServiceUnavailable)
		return
	}

	debug.Logf("servindo index.html de %s", h.staticDir)
	http.ServeFile(w, r, indexPath)
}
