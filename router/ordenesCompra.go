package router

import (
	"Ecoplanet/proteccion"
	"Ecoplanet/rutas"

	"github.com/gorilla/mux"
)

func RegistrarRutasOrdenCompra(router *mux.Router) {

	// LISTADO DE ORDENES DE COMPRA
	router.HandleFunc(
		"/Ecoplanet/Orden_Compra",
		proteccion.ProteccionLink(
			"/Ecoplanet/Orden_Compra",
			rutas.OrdenCompra,
		),
	)

	// GUARDAR OC Y GENERAR PDF
	router.HandleFunc(
		"/Ecoplanet/Orden_Compra/Guardar",
		proteccion.ProteccionLink(
			"/Ecoplanet/Orden_Compra",
			rutas.GuardarOrdenCompra,
		),
	).Methods("POST")

	// VISUALIZAR PDF DE UNA OC EXISTENTE
	router.HandleFunc(
		"/Ecoplanet/Orden_Compra/Ver/{id}",
		proteccion.ProteccionLink(
			"/Ecoplanet/Orden_Compra",
			rutas.VerOrdenCompra,
		),
	).Methods("GET")
}
