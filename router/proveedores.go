package router

import (
	"Ecoplanet/proteccion"
	"Ecoplanet/rutas"

	"github.com/gorilla/mux"
)

func RegistrarRutasProveedores(router *mux.Router) {

	// =====================================================
	// PROVEEDORES
	// =====================================================

	router.HandleFunc(
		"/Ecoplanet/Proveedores_Materiales",
		proteccion.ProteccionLink("/Ecoplanet/Proveedores_Materiales", rutas.CreateProveedores),
	)

	router.HandleFunc(
		"/Ecoplanet/Proveedor/Crear",
		proteccion.ProteccionLinkTipo("/Ecoplanet/Proveedores_Materiales", 1, rutas.CrearProveedor),
	).Methods("POST")

	router.HandleFunc(
		"/Ecoplanet/Proveedor/Editar",
		proteccion.ProteccionLinkTipo("/Ecoplanet/Proveedores_Materiales", 1, rutas.EditarProveedores),
	).Methods("POST")

	// =====================================================
	// SUCURSALES PROVEEDORES
	// =====================================================

	router.HandleFunc(
		"/Ecoplanet/Sucursales/Listar",
		proteccion.ProteccionLink("/Ecoplanet/Proveedores_Materiales", rutas.ListarSucursales),
	)

	router.HandleFunc(
		"/Ecoplanet/Sucursal/Crear",
		proteccion.ProteccionLinkTipo("/Ecoplanet/Proveedores_Materiales", 1, rutas.CrearSucursal),
	).Methods("POST")

	router.HandleFunc(
		"/Ecoplanet/Sucursal/Obtener",
		proteccion.ProteccionLinkTipo("/Ecoplanet/Proveedores_Materiales", 1, rutas.ObtenerSucursal),
	).Methods("POST")

	router.HandleFunc(
		"/Ecoplanet/Sucursal/Editar",
		proteccion.ProteccionLinkTipo("/Ecoplanet/Proveedores_Materiales", 1, rutas.EditarSucursal),
	).Methods("POST")

	// =====================================================
	// ARTÍCULOS PROVEEDORES
	// =====================================================

	router.HandleFunc(
		"/Ecoplanet/Articulos_Proveedor",
		proteccion.ProteccionLink("/Ecoplanet/Articulos_Proveedor", rutas.ArticulosProveedor),
	)

	router.HandleFunc(
		"/Ecoplanet/registroProductoProveedor",
		proteccion.ProteccionLink("/Ecoplanet/Articulos_Proveedor", rutas.AsignarrticulosProveedor),
	)

	router.HandleFunc(
		"/Ecoplanet/ProductosAsignadosSucursal",
		proteccion.ProteccionLink("/Ecoplanet/Articulos_Proveedor", rutas.ObtenerProductosAsignados),
	)

	router.HandleFunc(
		"/Ecoplanet/ActualizaProductoProveedor",
		proteccion.ProteccionLink("/Ecoplanet/Articulos_Proveedor", rutas.UpdataProductoProveedor),
	)

	router.HandleFunc(
		"/Ecoplanet/EliminarProductoProveedor",
		proteccion.ProteccionLink("/Ecoplanet/Articulos_Proveedor", rutas.DeleteProductoProveedor),
	)

	router.HandleFunc(
		"/Ecoplanet/CargaArticulos",
		proteccion.ProteccionLink("/Ecoplanet/Articulos_Proveedor", rutas.CargaArticulos),
	)
}
