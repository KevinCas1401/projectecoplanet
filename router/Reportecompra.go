package router

import (
	"Ecoplanet/proteccion"
	"Ecoplanet/rutas"

	"github.com/gorilla/mux"
)

func RegistrarRutasReporteCompraProveedor(router *mux.Router) {

	// ============================================================
	// PÁGINA PRINCIPAL
	// ============================================================

	router.HandleFunc(
		"/Ecoplanet/Reportes/ReporteCompraProveedor",
		proteccion.ProteccionLink(
			"/Ecoplanet/Reportes/ReporteCompraProveedor",
			rutas.ReporteCompraProveedor,
		),
	).Methods("GET")

	// ============================================================
	// LISTAR PROVEEDORES
	// Reutilizamos la función de Rentabilidad
	// ============================================================

	router.HandleFunc(
		"/Ecoplanet/Reportes/ReporteCompraProveedor/Proveedores",
		proteccion.ProteccionLink(
			"/Ecoplanet/Reportes/ReporteCompraProveedor",
			rutas.ListarProveedoresRentabilidad,
		),
	).Methods("GET")

	// ============================================================
	// LISTAR SUCURSALES
	// Reutilizamos la función de Rentabilidad
	// ============================================================

	router.HandleFunc(
		"/Ecoplanet/Reportes/ReporteCompraProveedor/Sucursales",
		proteccion.ProteccionLink(
			"/Ecoplanet/Reportes/ReporteCompraProveedor",
			rutas.ListarSucursalesRentabilidad,
		),
	).Methods("GET")

	// ============================================================
	// GENERAR REPORTE PDF
	// ============================================================

	router.HandleFunc(
		"/Ecoplanet/Reportes/ReporteCompraProveedor/ReportePDF",
		proteccion.ProteccionLink(
			"/Ecoplanet/Reportes/ReporteCompraProveedor",
			rutas.GenerarReporteCompraProveedorPDF,
		),
	).Methods("GET")

	// ============================================================
	// GENERAR REPORTE EXCEL
	// ============================================================

	router.HandleFunc(
		"/Ecoplanet/Reportes/ReporteCompraProveedor/ReporteExcel",
		proteccion.ProteccionLink(
			"/Ecoplanet/Reportes/ReporteCompraProveedor",
			rutas.GenerarReporteCompraProveedorExcel,
		),
	).Methods("GET")
}
