package router

import (
	"Ecoplanet/proteccion"
	"Ecoplanet/rutas"

	"github.com/gorilla/mux"
)

func RegistrarRutasProgramacionVenta(router *mux.Router) {
	router.HandleFunc(
		"/Ecoplanet/ProgramacionCarga/NuevaVenta",
		proteccion.ProteccionLink(
			"/Ecoplanet/programacionCarga",
			rutas.NuevaVenta,
		),
	).Methods("POST")

	router.HandleFunc(
		"/Ecoplanet/ventaDetalle",
		proteccion.ProteccionLink(
			"/Ecoplanet/programacionCarga",
			rutas.VentaDetalle,
		),
	).Methods("GET")

	router.HandleFunc(
		"/Ecoplanet/ventaDetalleById",
		proteccion.ProteccionLink(
			"/Ecoplanet/programacionCarga",
			rutas.VentaDetalleById,
		),
	).Methods("GET")

	router.HandleFunc(
		"/Ecoplanet/ActualizarVentaDetalle",
		proteccion.ProteccionLink(
			"/Ecoplanet/programacionCarga",
			rutas.ActualizarVentaDetalle,
		),
	).Methods("POST")

	// Eliminación lógica de una venta; conserva el historial.
	router.HandleFunc(
		"/Ecoplanet/ventaEliminar",
		proteccion.ProteccionLink(
			"/Ecoplanet/programacionCarga",
			rutas.EliminarVenta,
		),
	).Methods("POST")

	router.HandleFunc(
		"/Ecoplanet/ProgramacionCarga/CerrarVenta",
		proteccion.ProteccionLink("/Ecoplanet/programacionCarga", rutas.CerrarVenta),
	).Methods("POST")
}
