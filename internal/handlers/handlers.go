package handlers

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

const (
	indexHTMLPath = "index.html"
	uploadField   = "myFile"
	maxMemory     = 10 << 20
)

func RootHandler(w http.ResponseWriter, _ *http.Request) {
	page, err := os.ReadFile(indexHTMLPath)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(page)
}

func UploadHandler(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(maxMemory); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	file, header, err := r.FormFile(uploadField)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	converted, err := service.Convert(string(data))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	resultFileName := buildResultFilename(filepath.Ext(header.Filename))
	if err = os.WriteFile(resultFileName, []byte(converted), 0o644); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	_, _ = w.Write([]byte(converted))
}

func IndexHandler(w http.ResponseWriter, r *http.Request) {
	RootHandler(w, r)
}

func buildResultFilename(ext string) string {
	stamp := sanitizeFileName(time.Now().UTC().String())
	return fmt.Sprintf("%s%s", stamp, ext)
}

func sanitizeFileName(name string) string {
	replacer := strings.NewReplacer(
		" ", "_",
		":", "-",
		"/", "-",
		"\\", "-",
	)
	return replacer.Replace(name)
}
