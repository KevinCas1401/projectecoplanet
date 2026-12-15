package router

import (
	"Ecoplanet/proteccion"
	"Ecoplanet/rutas"

	"github.com/gorilla/mux"
)

func RegistrarRutasClientes(router *mux.Router) {

	// =====================================================
	// CLIENTES
	// =====================================================

	router.HandleFunc(
		"/Ecoplanet/Clientes",
		proteccion.ProteccionLink("/Ecoplanet/Clientes", rutas.CreateClientes),
	)

	router.HandleFunc(
		"/Ecoplanet/Cliente/Crear",
		proteccion.ProteccionLinkTipo("/Ecoplanet/Clientes", 1, rutas.CrearCliente),
	).Methods("POST")

	router.HandleFunc(
		"/Ecoplanet/Cliente/Editar",
		proteccion.ProteccionLinkTipo("/Ecoplanet/Clientes", 1, rutas.EditarClientes),
	).Methods("POST")

	// =====================================================
	// SUCURSALES CLIENTES
	// =====================================================

	router.HandleFunc(
		"/Ecoplanet/Cliente/Sucursales/Listar",
		proteccion.ProteccionLink("/Ecoplanet/Clientes", rutas.ListarSucursalesClientes),
	)

	router.HandleFunc(
		"/Ecoplanet/Cliente/Sucursal/Crear",
		proteccion.ProteccionLinkTipo("/Ecoplanet/Clientes", 1, rutas.CrearSucursalCliente),
	).Methods("POST")

	router.HandleFunc(
		"/Ecoplanet/Cliente/Sucursal/Obtener",
		proteccion.ProteccionLinkTipo("/Ecoplanet/Clientes", 1, rutas.ObtenerSucursalCliente),
	).Methods("POST")

	router.HandleFunc(
		"/Ecoplanet/Cliente/Sucursal/Editar",
		proteccion.ProteccionLinkTipo("/Ecoplanet/Clientes", 1, rutas.EditarSucursalCliente),
	).Methods("POST")

	// =====================================================
	// ARTÍCULOS CLIENTES
	// =====================================================

	router.HandleFunc(
		"/Ecoplanet/Articulos_Cliente",
		proteccion.ProteccionLink("/Ecoplanet/Articulos_Cliente", rutas.ArticulosClientes),
	)

	router.HandleFunc(
		"/Ecoplanet/registroProductoCliente",
		proteccion.ProteccionLink("/Ecoplanet/Articulos_Cliente", rutas.AsignarArticulosCliente),
	)

	router.HandleFunc(
		"/Ecoplanet/ProductosAsignadosCliente",
		proteccion.ProteccionLink("/Ecoplanet/Articulos_Cliente", rutas.ObtenerProductosAsignadosCliente),
	)

	router.HandleFunc(
		"/Ecoplanet/ActualizaProductoCliente",
		proteccion.ProteccionLink("/Ecoplanet/Articulos_Cliente", rutas.UpdateProductoCliente),
	)

	router.HandleFunc(
		"/Ecoplanet/EliminarProductoCliente",
		proteccion.ProteccionLink("/Ecoplanet/Articulos_Cliente", rutas.DeleteProductoCliente),
	)

	router.HandleFunc(
		"/Ecoplanet/CargaArticulos",
		proteccion.ProteccionLink("/Ecoplanet/Articulos_Cliente", rutas.ObtenerProductosAsignadosCliente),
	)
}
