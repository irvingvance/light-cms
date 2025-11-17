package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// The function saves file from post value and returns its path
func saveFile(mtx *sync.Mutex, r *http.Request) (string, error) {
	// Maximum upload of 30 MB file
	r.ParseMultipartForm(30 << 20)
	file, handler, err := r.FormFile("file")
	if err != nil {
		return "", err
	}
	defer file.Close()

	contentType := handler.Header.Get("Content-Type")
	if contentType != "image/jpeg" && contentType != "image/png" {
		return "", appErrWrongUploadType{contentType}
	}

	content, err := io.ReadAll(file)
	if err != nil {
		return "", err
	}
	bytes := bytes.NewReader(content)
	hasher := sha256.New()
	_, err = io.Copy(hasher, bytes)
	if err != nil {
		return "", err
	}
	pth := filepath.Join("web", "uploads", fmt.Sprintf("%x", hasher.Sum(nil)))
	mtx.Lock()
	if err := os.WriteFile(pth, content, 0666); err != nil {
		return "", err
	}
	mtx.Unlock()
	pth, _ = strings.CutPrefix(pth, "web")
	pth = strings.ReplaceAll(pth, `\`, `/`)
	return pth, nil
}
