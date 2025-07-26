package helpers

import (
	"io/fs"
	"log"
	"net/http"
	"strconv"

	"groupie-tracker/project"
)

// serveError reads the error page template and writes it with the given status code.
func ServeError(w http.ResponseWriter, r *http.Request, status int) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	// Load and write the error page content
	data, err := fs.ReadFile(project.StaticFS, "frontEnd/templates/"+strconv.Itoa(status)+".html")
	if err != nil {

		data1, err1 := fs.ReadFile(project.StaticFS, "frontEnd/templates/500.html")
		if err1 != nil {
			log.Printf("500 internal error: %v", err)
			w.WriteHeader(http.StatusInternalServerError)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
		log.Printf("500 internal error: %v", err1)
		w.WriteHeader(http.StatusInternalServerError)
		w.Write(data1)
		return
	}
	w.Write(data)
}
