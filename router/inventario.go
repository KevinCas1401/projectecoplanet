package router

import (
	"Ecoplanet/proteccion"
	"Ecoplanet/rutas"

	"github.com/gorilla/mux"
)

func RegistrarRutasInventario(router *mux.Router) {

	// =====================================
	// CLASIFICACIONES
	// =====================================

	router.HandleFunc(
		"/Ecoplanet/Clasificacion_Materiales",
		proteccion.ProteccionLink("/Ecoplanet/Clasificacion_Materiales", rutas.ClasificacionesInternas),
	)

	router.HandleFunc(
		"/Ecoplanet/Crear_Clasificacion",
		proteccion.ProteccionLink("/Ecoplanet/Clasificacion_Materiales", rutas.CrearClasificacion),
	)

	router.HandleFunc(
		"/Ecoplanet/Editar_Clasificacion", proteccion.ProteccionLink("/Ecoplanet/Clasificacion_Materiales",
			rutas.EditarClasificacion),
	)

	// =====================================
	// MATERIALES
	// =====================================

	router.HandleFunc(
		"/Ecoplanet/Articulos",
		proteccion.ProteccionLink("/Ecoplanet/Clasificacion_Materiales", rutas.MaterialesGenerales),
	)

	router.HandleFunc(
		"/Ecoplanet/Crear_Material",
		proteccion.ProteccionLink("/Ecoplanet/Articulos", rutas.CrearMaterial),
	)

	router.HandleFunc(
		"/Ecoplanet/Editar_Material",
		proteccion.ProteccionLink("/Ecoplanet/Articulos", rutas.EditarMaterial),
	)

	// =====================================
	// CARGA GENERAL DE ARTÍCULOS
	// =====================================

	router.HandleFunc(
		"/Ecoplanet/CargaArticulos",
		proteccion.ProteccionLink("/Ecoplanet/Articulos_Cliente", rutas.CargaArticulos),
	)
}
