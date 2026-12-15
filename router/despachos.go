package router

import (
	"Ecoplanet/proteccion"
	"Ecoplanet/rutas"

	"github.com/gorilla/mux"
)

func RegistrarRutasDespachos(router *mux.Router) {

	// =====================================
	// DOCUMENTOS DE DESPACHO
	// =====================================

	router.HandleFunc(
		"/Ecoplanet/Despachos",
		proteccion.ProteccionLink("/Ecoplanet/Despachos", rutas.Despachos),
	)

	router.HandleFunc(
		"/Ecoplanet/GuardarDespacho",
		proteccion.ProteccionLink("/Ecoplanet/Despachos", rutas.GuardarDespacho),
	).Methods("POST")

	router.HandleFunc(
		"/Ecoplanet/DetalleDespacho",
		proteccion.ProteccionLink("/Ecoplanet/Despachos", rutas.DetalleDespacho),
	)

	router.HandleFunc(
		"/Ecoplanet/AnularDespacho",
		proteccion.ProteccionLink("/Ecoplanet/Despachos", rutas.AnularDespacho),
	).Methods("POST")

	router.HandleFunc(
		"/Ecoplanet/PDFDespacho",
		proteccion.ProteccionLink("/Ecoplanet/Despachos", rutas.PDFDespacho),
	)
}
