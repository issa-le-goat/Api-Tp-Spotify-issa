package controller

import (
	"TpSpotify/fonctions"
	"fmt"
	"html/template"
	"net/http"
)

func renderTemplate(w http.ResponseWriter, filename string, data interface{}) {
	tmpl := template.Must(template.ParseFiles("template/" + filename))
	tmpl.Execute(w, data)
}

func Home(w http.ResponseWriter, r *http.Request) {
	var data = "bla bla bla"
	renderTemplate(w, "HomePage.html", data)
}

func Maladresse(w http.ResponseWriter, r *http.Request) {
	fonctions.GetKey ()
	fonctions.Type = 0
	fonctions.RecupsInfos("https://api.spotify.com/v1/tracks/67Pf31pl0PfjBfUmvYNDCL", fmt.Sprintf("%s", fonctions.AccesTokenVar.TypeToken), fmt.Sprintf("%s", fonctions.AccesTokenVar.KeyAcces))
	var data = fonctions.Data
	renderTemplate(w, "Maladresse.html", data)
}

func Damso(w http.ResponseWriter, r *http.Request) {
	fonctions.GetKey ()
	fonctions.Type = 1
	fonctions.RecupsInfos("https://api.spotify.com/v1/artists/2UwqpfQtNuhBwviIC0f2ie/albums", fmt.Sprintf("%s", fonctions.AccesTokenVar.TypeToken), fmt.Sprintf("%s", fonctions.AccesTokenVar.KeyAcces))
	var data = fonctions.Data
	renderTemplate(w, "tableau.html", data)
}

func Micheal(w http.ResponseWriter, r *http.Request) {
	fonctions.GetKey ()
	fonctions.Type = 1
	fonctions.RecupsInfos("https://api.spotify.com/v1/artists/3fMbdgg4jU18AjLCKBhRSm/albums", fmt.Sprintf("%s", fonctions.AccesTokenVar.TypeToken), fmt.Sprintf("%s", fonctions.AccesTokenVar.KeyAcces))
	var data = fonctions.Data
	renderTemplate(w, "Michael.html", data)
}

