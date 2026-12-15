package router

import (
	"Ecoplanet/proteccion"
	"Ecoplanet/rutas"

	"github.com/gorilla/mux"
)

func RegistrarRutasCosteoFletes(router *mux.Router) {
	// Página principal
	router.HandleFunc(
		"/Ecoplanet/CosteoFletes",
		proteccion.ProteccionLink(
			"/Ecoplanet/CosteoFletes",
			rutas.CosteoFletes,
		),
	).Methods("GET")

	// Listar rutas por rango de fechas
	router.HandleFunc(
		"/Ecoplanet/CosteoFletes/Listar",
		proteccion.ProteccionLink(
			"/Ecoplanet/CosteoFletes",
			rutas.ListarCosteoFletes,
		),
	).Methods("GET")

	// Consultar detalle de una ruta
	router.HandleFunc(
		"/Ecoplanet/CosteoFletes/Detalle",
		proteccion.ProteccionLink(
			"/Ecoplanet/CosteoFletes",
			rutas.DetalleCosteoFletes,
		),
	).Methods("GET")

	// Guardar o actualizar el costeo de una ruta
	router.HandleFunc(
		"/Ecoplanet/CosteoFletes/Guardar",
		proteccion.ProteccionLink(
			"/Ecoplanet/CosteoFletes",
			rutas.GuardarCosteoFletes,
		),
	).Methods("POST")
}
