package controller

import (
	"html/template"
	"net/http"
)

func renderTemplate(w http.ResponseWriter, filename string, data interface{}) {
	tmpl := template.Must(template.ParseFiles("template/" + filename))
	tmpl.Execute(w, data)
}

func GamePage(w http.ResponseWriter, r *http.Request) {
	
	renderTemplate(w, "tableau.html", data)
}

