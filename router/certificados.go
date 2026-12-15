package router

import (
	"Ecoplanet/proteccion"
	"Ecoplanet/rutas"

	"github.com/gorilla/mux"
)

func RegistrarRutasCertificados(router *mux.Router) {

	// ==========================================
	// CERTIFICADOS
	// ==========================================

	router.HandleFunc(
		"/Ecoplanet/Certificados",
		proteccion.ProteccionLink("/Ecoplanet/Certificados", rutas.VerCertificados),
	)

	router.HandleFunc(
		"/Ecoplanet/Certificados/Listar",
		proteccion.ProteccionLink("/Ecoplanet/Certificados", rutas.ListarCertificados),
	)

	router.HandleFunc(
		"/Ecoplanet/Certificados/Descargar",
		proteccion.ProteccionLink("/Ecoplanet/Certificados", rutas.DescargarCertificadoLink),
	)

	router.HandleFunc(
		"/Ecoplanet/Certificados/Crear",
		proteccion.ProteccionLink("/Ecoplanet/Certificados", rutas.CrearCertificado),
	)

	router.HandleFunc(
		"/Ecoplanet/Proveedores/Listar",
		proteccion.ProteccionLink("/Ecoplanet/Certificados", rutas.ListarProveedores),
	)

	router.HandleFunc(
		"/Ecoplanet/Certificados/Eliminar",
		proteccion.ProteccionLink("/Ecoplanet/Certificados", rutas.EliminarCertificado),
	)
	router.HandleFunc(
		"/Ecoplanet/ObtenerSucursalesCliente",
		proteccion.ProteccionLink("/Ecoplanet/Certificados", rutas.ObtenerSucursalesCliente),
	)

	router.HandleFunc(
		"/Ecoplanet/ObtenerProductosDespacho",
		proteccion.ProteccionLink("/Ecoplanet/Certificados", rutas.ObtenerProductosDespacho),
	)
}
