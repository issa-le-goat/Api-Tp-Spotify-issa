package routeur

import (
	"net/http"
	controller "TpSpotify/controller"
)

func New() *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("/", controller.Home)
	mux.HandleFunc("/Maladresse", controller.Maladresse)
	mux.HandleFunc("/tableau", controller.Damso)
	mux.HandleFunc("/Micheal", controller.Micheal)

	return mux
}
