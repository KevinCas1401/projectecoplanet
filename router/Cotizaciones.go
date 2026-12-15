package router

import (
	"Ecoplanet/proteccion"
	"Ecoplanet/rutas"

	"github.com/gorilla/mux"
)

func RegistrarRutasCotizaciones(router *mux.Router) {

	// LISTADO DE COTIZACIONES
	router.HandleFunc(
		"/Ecoplanet/Cotizaciones",
		proteccion.ProteccionLink(
			"/Ecoplanet/Cotizaciones",
			rutas.Cotizaciones,
		),
	)

	// GUARDAR COTIZACION Y GENERAR PDF
	router.HandleFunc(
		"/Ecoplanet/Cotizaciones/Guardar",
		proteccion.ProteccionLink(
			"/Ecoplanet/Cotizaciones",
			rutas.GuardarCotizacion,
		),
	).Methods("POST")

	// VISUALIZAR PDF DE UNA COTIZACION EXISTENTE
	router.HandleFunc(
		"/Ecoplanet/Cotizaciones/Ver/{id}",
		proteccion.ProteccionLink(
			"/Ecoplanet/Cotizaciones",
			rutas.VerCotizacion,
		),
	).Methods("GET")
}
