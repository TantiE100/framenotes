package server

import (
	"net/http"
	"os"
	"path/filepath"

	"framenotes/internal/httpx"
	"framenotes/internal/messages"
	"framenotes/internal/review"
)

type Options struct {
	Review   *review.Handler
	WebDir   string
	MediaDir string
}

func New(opts Options) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", health)
	opts.Review.Register(mux)
	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteError(w, http.StatusNotFound, messages.RouteNotFound)
	})
	if isDir(opts.MediaDir) {
		mux.Handle("GET /media/", http.StripPrefix("/media/", http.FileServer(http.Dir(opts.MediaDir))))
	}
	if fileExists(filepath.Join(opts.WebDir, "index.html")) {
		mux.Handle("/", singlePage(opts.WebDir))
	}
	return httpx.Recover(httpx.Logger(mux))
}

func health(w http.ResponseWriter, r *http.Request) {
	httpx.JSON(w, http.StatusOK, map[string]any{"ok": true})
}

func singlePage(dir string) http.Handler {
	files := http.FileServer(http.Dir(dir))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
			return
		}
		if r.URL.Path != "/" && !fileExists(filepath.Join(dir, filepath.FromSlash(filepath.Clean("/"+r.URL.Path)))) {
			http.ServeFile(w, r, filepath.Join(dir, "index.html"))
			return
		}
		files.ServeHTTP(w, r)
	})
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}
