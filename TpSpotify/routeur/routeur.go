package routeur

import (
	"net/http"
	controller "TpSpotify/controller"
)

func New() *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("/", controller.Home)

	return mux
}
