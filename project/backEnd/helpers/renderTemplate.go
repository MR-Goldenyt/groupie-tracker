package helpers

import (
	"fmt"
	"net/http"
	"text/template"

	"groupie-tracker/project"
)

// renderTemplate parses and executes an HTML template with provided data.
func RenderTemplate(w http.ResponseWriter, r *http.Request, tplPath string, data interface{}) {
	tmpl, err := template.ParseFS(project.StaticFS, tplPath)
	if err != nil {
		fmt.Println("Template parse error:", err)
		ServeError(w, r, http.StatusInternalServerError)
		return
	}
	if err := tmpl.Execute(w, data); err != nil {
		fmt.Println("Template execute error:", err)
	}
}
