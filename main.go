package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sync"
)

var (
	videoPath string
	mu        sync.RWMutex
)

type UploadRequest struct {
	Path string `json:"path"`
}

func uploadHandler(w http.ResponseWriter, r *http.Request) {
	var req UploadRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", 400)
		return
	}

	if req.Path == "" {
		http.Error(w, "path required", 400)
		return
	}

	absPath, err := filepath.Abs(req.Path)
	if err != nil {
		http.Error(w, "invalid path", 400)
		return
	}

	if _, err := os.Stat(absPath); err != nil {
		http.Error(w, "file does not exist", 404)
		return
	}

	mu.Lock()
	videoPath = absPath
	mu.Unlock()

	log.Println("Video path registered:", absPath)
	w.Write([]byte("path registered"))
}

func watchHandler(w http.ResponseWriter, r *http.Request) {
	mu.RLock()
	path := videoPath
	mu.RUnlock()

	if path == "" {
		http.Error(w, "no video registered", 404)
		return
	}

	file, err := os.Open(path)
	if err != nil {
		http.Error(w, "cannot open video", 500)
		return
	}
	defer file.Close()

	stat, _ := file.Stat()

	w.Header().Set("Content-Type", "video/mp4")
	w.Header().Set("Accept-Ranges", "bytes")

	http.ServeContent(w, r, stat.Name(), stat.ModTime(), file)
}

func main() {
	http.HandleFunc("/upload", uploadHandler)
	http.HandleFunc("/watch", watchHandler)

	log.Println("Server running on :8000")
	log.Fatal(http.ListenAndServe(":8000", nil))
}
