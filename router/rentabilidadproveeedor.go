package router

import (
	"Ecoplanet/proteccion"
	"Ecoplanet/rutas"

	"github.com/gorilla/mux"
)

func RegistrarRutasRentabilidadProveedor(router *mux.Router) {

	// Página principal
	router.HandleFunc(
		"/Ecoplanet/RentabilidadProveedor",
		proteccion.ProteccionLink(
			"/Ecoplanet/RentabilidadProveedor",
			rutas.RentabilidadProveedor,
		),
	).Methods("GET")

	// Lista de proveedores
	router.HandleFunc(
		"/Ecoplanet/RentabilidadProveedor/Proveedores",
		proteccion.ProteccionLink(
			"/Ecoplanet/RentabilidadProveedor",
			rutas.ListarProveedoresRentabilidad,
		),
	).Methods("GET")

	// Sucursales del proveedor seleccionado
	router.HandleFunc(
		"/Ecoplanet/RentabilidadProveedor/Sucursales",
		proteccion.ProteccionLink(
			"/Ecoplanet/RentabilidadProveedor",
			rutas.ListarSucursalesRentabilidad,
		),
	).Methods("GET")

	// Generar reporte PDF
	router.HandleFunc(
		"/Ecoplanet/RentabilidadProveedor/ReportePDF",
		proteccion.ProteccionLink(
			"/Ecoplanet/RentabilidadProveedor",
			rutas.GenerarReporteRentabilidadProveedor,
		),
	).Methods("GET")
}
