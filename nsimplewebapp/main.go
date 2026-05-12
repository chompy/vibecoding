package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

const (
	webDir  = "web"
	dataDir = "data"
	port    = ":8080"
)

func main() {
	absWebDir, err := filepath.Abs(webDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error resolving web directory: %v\n", err)
		os.Exit(1)
	}

	absDataDir, err := filepath.Abs(dataDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error resolving data directory: %v\n", err)
		os.Exit(1)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/", handler(absWebDir, absDataDir))

	fmt.Printf("NSimpleWebApp listening on http://localhost%s\n", port)
	http.ListenAndServe(port, mux)
}

// isHidden checks if any path component starts with an underscore
func isHidden(path string) bool {
	for _, part := range strings.Split(strings.Trim(path, "/"), "/") {
		if strings.HasPrefix(part, "_") {
			return true
		}
	}
	return false
}

// handler determines request type based on file extension and delegates accordingly
func handler(webDir, dataDir string) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path

		// Block access to underscore-prefixed files/directories
		if isHidden(path) {
			http.NotFound(w, r)
			return
		}

		webPath := filepath.Join(webDir, path)

		// Root path serves index.jinja2
		if path == "/" {
			indexPath := filepath.Join(webDir, "index.jinja2")
			if fileExists(indexPath) {
				renderTemplate(w, r, indexPath)
				return
			}
		}

		// Check for .jinja2 template
		if strings.HasSuffix(path, ".jinja2") {
			renderTemplate(w, r, webPath)
			return
		}

		// Check for .lua script
		if strings.HasSuffix(path, ".lua") {
			executeLua(w, r, webPath, webDir, dataDir)
			return
		}

		// Try exact match first, then check for .jinja2 fallback, then serve static
		if fileExists(webPath) {
			serveStatic(w, r, webPath)
			return
		}

		// Check if URL maps to a .jinja2 template (e.g., /contact -> /web/contact.jinja2)
		templatePath := webPath + ".jinja2"
		if fileExists(templatePath) {
			renderTemplate(w, r, templatePath)
			return
		}

		// Check if URL maps to a .lua script (e.g., /contact/submit -> /web/contact/submit.lua)
		luaPath := webPath + ".lua"
		if fileExists(luaPath) {
			executeLua(w, r, luaPath, webDir, dataDir)
			return
		}

		http.NotFound(w, r)
	}
}

// fileExists checks if a file exists at the given path
func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

// serveStatic serves a static file with appropriate content type
func serveStatic(w http.ResponseWriter, r *http.Request, path string) {
	// Clean path to prevent directory traversal
	cleanPath := filepath.Clean(path)
	if strings.Contains(cleanPath, "..") {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	ext := strings.ToLower(filepath.Ext(path))
	contentType := "application/octet-stream"

	switch ext {
	case ".html":
		contentType = "text/html; charset=utf-8"
	case ".css":
		contentType = "text/css; charset=utf-8"
	case ".js":
		contentType = "application/javascript; charset=utf-8"
	case ".json":
		contentType = "application/json; charset=utf-8"
	case ".txt":
		contentType = "text/plain; charset=utf-8"
	case ".png":
		contentType = "image/png"
	case ".jpg", ".jpeg":
		contentType = "image/jpeg"
	case ".gif":
		contentType = "image/gif"
	case ".svg":
		contentType = "image/svg+xml"
	case ".ico":
		contentType = "image/x-icon"
	case ".pdf":
		contentType = "application/pdf"
	}

	w.Header().Set("Content-Type", contentType)
	http.ServeFile(w, r, path)
}

// renderTemplate renders a Jinja2 template using Gonja
func renderTemplate(w http.ResponseWriter, r *http.Request, templatePath string) {
	content, err := os.ReadFile(templatePath)
	if err != nil {
		http.Error(w, "Template not found", http.StatusNotFound)
		return
	}

	html, err := renderGonja(string(content), templatePath, r)
	if err != nil {
		http.Error(w, fmt.Sprintf("Template error: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(html))
}

// executeLua executes a Lua script and returns the result
func executeLua(w http.ResponseWriter, r *http.Request, luaPath, webDir, dataDir string) {
	result, err := runLuaScript(luaPath, r, webDir, dataDir)
	if err != nil {
		http.Error(w, fmt.Sprintf("Script error: %v", err), http.StatusInternalServerError)
		return
	}

	// Write result to response
	for key, value := range result.Headers {
		w.Header().Set(key, value)
	}

	if result.ContentType != "" {
		w.Header().Set("Content-Type", result.ContentType)
	}

	w.WriteHeader(result.StatusCode)
	io.WriteString(w, result.Body)
}
