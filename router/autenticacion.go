package router

import (
	"Ecoplanet/proteccion"
	"Ecoplanet/rutas"

	"github.com/gorilla/mux"
)

func RegistrarRutasAuth(router *mux.Router) {

	router.HandleFunc(
		"/Principal",
		rutas.Inicio,
	)

	router.HandleFunc(
		"/Ecoplanet-post",
		rutas.Seguridad_login_post,
	).Methods("POST")

	router.HandleFunc(
		"/home",
		proteccion.Proteccion(rutas.Home),
	)

	router.HandleFunc(
		"/logout",
		rutas.Seguridad_logout,
	)
}
