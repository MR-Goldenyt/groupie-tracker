package helpers

import (
	"net/http"
	"strings"

	"groupie-tracker/project"
)

func ServeEmbeddedFile(w http.ResponseWriter, r *http.Request, path string) {
	data, err := project.StaticFS.ReadFile(path)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	// Set content-type based on file extension (basic example)
	switch {
	case strings.HasSuffix(path, ".html"):
		w.Header().Set("Content-Type", "text/html")
	case strings.HasSuffix(path, ".css"):
		w.Header().Set("Content-Type", "text/css")
	}

	w.Write(data)
}
