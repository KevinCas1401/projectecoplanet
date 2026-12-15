package router

import (
	"Ecoplanet/proteccion"
	"Ecoplanet/rutas"

	"github.com/gorilla/mux"
)

func RegistrarRutasAccesos(router *mux.Router) {

	// =====================================
	// ACCESOS USUARIOS
	// =====================================

	router.HandleFunc(
		"/Ecoplanet/Accesos",
		proteccion.ProteccionLink("/Ecoplanet/Accesos", rutas.VerAccesos),
	)

	router.HandleFunc(
		"/Ecoplanet/Accesos/Listar",
		proteccion.ProteccionLink("/Ecoplanet/Accesos", rutas.ObtenerLinksUsuario),
	).Methods("POST")

	router.HandleFunc(
		"/Ecoplanet/Accesos/Asignar",
		proteccion.ProteccionLink("/Ecoplanet/Accesos", rutas.AsignarAcceso),
	).Methods("POST")

	router.HandleFunc(
		"/Ecoplanet/Accesos/Quitar",
		proteccion.ProteccionLink("/Ecoplanet/Accesos", rutas.QuitarAcceso),
	).Methods("POST")

}
