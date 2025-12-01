package api

import (
	"path/filepath"
	"runtime"
)

// docsPagePath resolves to the docs HTML file regardless of the working dir.
var docsPagePath = func() string {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		return "docs/api.html"
	}
	return filepath.Join(filepath.Dir(file), "..", "..", "docs", "api.html")
}()
