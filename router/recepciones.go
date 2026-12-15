package router

import (
	"Ecoplanet/proteccion"
	"Ecoplanet/rutas"

	"github.com/gorilla/mux"
)

func RegistrarRutasRecepciones(router *mux.Router) {

	// =====================================
	// RECEPCIONES DE MATERIALES
	// =====================================

	router.HandleFunc(
		"/Ecoplanet/Recepciones",
		proteccion.ProteccionLink("/Ecoplanet/Recepciones", rutas.Recepciones),
	)

	router.HandleFunc(
		"/Ecoplanet/GuardarRecepcion",
		proteccion.ProteccionLink("/Ecoplanet/Recepciones", rutas.GuardarRecepcion),
	).Methods("POST")

	router.HandleFunc(
		"/Ecoplanet/DetalleRecepcion",
		proteccion.ProteccionLink("/Ecoplanet/Recepciones", rutas.DetalleRecepcion),
	)

	router.HandleFunc(
		"/Ecoplanet/ObtenerSucursalesProveedor",
		proteccion.ProteccionLink("/Ecoplanet/Recepciones", rutas.ObtenerSucursalesProveedor),
	).Methods("GET")

	router.HandleFunc(
		"/Ecoplanet/ObtenerProductosRecepcion",
		proteccion.ProteccionLink("/Ecoplanet/Recepciones", rutas.ObtenerProductosAsignados),
	).Methods("GET")

	// Cuando las habilites nuevamente
	/*
		router.HandleFunc(
			"/Ecoplanet/AnularRecepcion",
			proteccion.ProteccionLink(21, rutas.AnularRecepcion),
		).Methods("POST")

		router.HandleFunc(
			"/Ecoplanet/PDFRecepcion",
			proteccion.ProteccionLink(21, rutas.PDFRecepcion),
		)
	*/
}
