package router

import (
	"Ecoplanet/proteccion"
	"Ecoplanet/rutas"

	"github.com/gorilla/mux"
)

func RegistrarRutasProgramacion(router *mux.Router) {

	// =====================================
	// PROGRAMACIÓN DE RUTAS
	// =====================================

	router.HandleFunc(
		"/Ecoplanet/programacionRuta",
		proteccion.ProteccionLink("/Ecoplanet/programacionRuta", rutas.Programacion_Ruta),
	)

	router.HandleFunc(
		"/Ecoplanet/Rutas/CreacionRutaPlaca",
		proteccion.ProteccionLink("/Ecoplanet/programacionRuta", rutas.CreacionRutasPlacas),
	)

	router.HandleFunc(
		"/Ecoplanet/Rutas/CreacionRutaProveedor",
		proteccion.ProteccionLink("/Ecoplanet/programacionRuta", rutas.CreacionRutaProveedor),
	)

	router.HandleFunc(
		"/Ecoplanet/programacionCargaCalendario",
		proteccion.ProteccionLink("/Ecoplanet/programacionRuta", rutas.Programacion_CargaCalendario),
	)

	router.HandleFunc(
		"/Ecoplanet/Rutas/CreacionRuta",
		proteccion.ProteccionLink("/Ecoplanet/programacionRuta", rutas.CreacionRuta),
	).Methods("POST")

	router.HandleFunc(
		"/Ecoplanet/Rutas/CreacionRutaPiloto",
		proteccion.ProteccionLink("/Ecoplanet/programacionRuta", rutas.CreacionRutaPiloto),
	)

	router.HandleFunc(
		"/Ecoplanet/Rutas/CreacionRutaSucursalP",
		proteccion.ProteccionLink("/Ecoplanet/programacionRuta", rutas.CreacionRutaSucursal),
	)

	router.HandleFunc(
		"/Ecoplanet/Rutas/EditarRuta",
		proteccion.ProteccionLink("/Ecoplanet/programacionRuta", rutas.EditarRuta),
	).Methods("POST")

	router.HandleFunc(
		"/Ecoplanet/Rutas/Eliminar",
		proteccion.ProteccionLink("/Ecoplanet/programacionRuta", rutas.EliminarRuta),
	).Methods("POST")

	router.HandleFunc(
		"/Ecoplanet/Rutas/Obtener",
		proteccion.ProteccionLink("/Ecoplanet/programacionRuta", rutas.ObtenerRuta),
	).Methods("GET")

	// =====================================
	// PROGRAMACIÓN DE CARGA
	// =====================================

	router.HandleFunc(
		"/Ecoplanet/programacionCarga", proteccion.ProteccionLink("/Ecoplanet/programacionCarga", rutas.Programacion_Carga),
	)

	router.HandleFunc(
		"/Ecoplanet/programacionCargaTabla",
		proteccion.ProteccionLink("/Ecoplanet/programacionCarga", rutas.Programacion_CargaTabla),
	)

	router.HandleFunc(
		"/Ecoplanet/ProgramacionCarga/NuevaCompra",
		proteccion.ProteccionLink("/Ecoplanet/programacionCarga", rutas.NuevaCompra),
	)

	router.HandleFunc(
		"/Ecoplanet/ProgramacionCarga/CompraDetalle",
		proteccion.ProteccionLink("/Ecoplanet/programacionCarga", rutas.CompraDetalle),
	)

	router.HandleFunc(
		"/Ecoplanet/ProgramacionCarga/EliminarCompra",
		proteccion.ProteccionLink("/Ecoplanet/programacionCarga", rutas.EliminarDetalleCompra),
	)

	router.HandleFunc(
		"/Ecoplanet/compraDetalleById",
		proteccion.ProteccionLink("/Ecoplanet/programacionCarga", rutas.CompraDetalleById),
	)

	router.HandleFunc(
		"/Ecoplanet/ActualizarCompraDetalle",
		proteccion.ProteccionLink("/Ecoplanet/programacionCarga", rutas.ActualizarCompraDetalle),
	)

	router.HandleFunc(
		"/Ecoplanet/ProgramacionCarga/CerrarCompra",
		proteccion.ProteccionLink("/Ecoplanet/programacionCarga", rutas.CerrarCompra),
	)

	router.HandleFunc(
		"/Ecoplanet/programacionCarga/Cambios",
		proteccion.ProteccionLink("/Ecoplanet/programacionCarga", rutas.ValidarCambiosCompra),
	).Methods("POST")

	router.HandleFunc(
		"/Ecoplanet/ProgramacionCarga/Productos",
		proteccion.ProteccionLink("/Ecoplanet/programacionCarga", rutas.ObtenerProductosAsignados),
	).Methods("GET")

	//Aca para obtener Clientes.

	router.HandleFunc(
		"/Ecoplanet/ProgramacionCarga/Clientes",
		proteccion.ProteccionLink("/Ecoplanet/programacionCarga", rutas.ObtenerClientes),
	).Methods("GET")
	router.HandleFunc(
		"/Ecoplanet/ObtenerSucursalesClienteCP",
		proteccion.ProteccionLink("/Ecoplanet/programacionCarga", rutas.ListarSucursalesClientes),
	).Methods("GET")

	router.HandleFunc(
		"/Ecoplanet/ObtenerProductosSucursalClientes",
		proteccion.ProteccionLink("/Ecoplanet/programacionCarga", rutas.ObtenerProductosAsignadosCliente),
	).Methods("GET") //Obtener articulos del cliente.

	// =====================================
	// DOCUMENTOS PDF DE COMPRA Y VENTA
	// =====================================

	router.HandleFunc(
		"/Ecoplanet/ProgramacionCarga/CargarPDFCompra",
		proteccion.ProteccionLink("/Ecoplanet/programacionCarga", rutas.CargarPDFCompra),
	).Methods("POST")

	router.HandleFunc(
		"/Ecoplanet/ProgramacionCarga/CargarPDFVenta",
		proteccion.ProteccionLink("/Ecoplanet/programacionCarga", rutas.CargarPDFVenta),
	).Methods("POST")

	router.HandleFunc(
		"/Ecoplanet/ProgramacionCarga/DescargarPDFCompra",
		proteccion.ProteccionLink("/Ecoplanet/programacionCarga", rutas.DescargarPDFCompra),
	).Methods("GET")

	router.HandleFunc(
		"/Ecoplanet/ProgramacionCarga/DescargarPDFVenta",
		proteccion.ProteccionLink("/Ecoplanet/programacionCarga", rutas.DescargarPDFVenta),
	).Methods("GET")

	router.HandleFunc(
		"/Ecoplanet/ProgramacionCarga/EliminarPDFCompra",
		proteccion.ProteccionLink("/Ecoplanet/programacionCarga", rutas.EliminarPDFCompra),
	).Methods("POST")

	router.HandleFunc(
		"/Ecoplanet/ProgramacionCarga/EliminarPDFVenta",
		proteccion.ProteccionLink("/Ecoplanet/programacionCarga", rutas.EliminarPDFVenta),
	).Methods("POST")

}
