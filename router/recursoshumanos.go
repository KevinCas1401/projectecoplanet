package router

import (
	"Ecoplanet/proteccion"
	"Ecoplanet/rutas"

	"github.com/gorilla/mux"
)

func RegistrarRutasRRHH(router *mux.Router) {

	// =====================================
	// TIPOS DE CONTRATO
	// =====================================

	router.HandleFunc(
		"/Ecoplanet/TiposContratos",
		proteccion.ProteccionLink("/Ecoplanet/TiposContratosSS", rutas.TiposContrato),
	)

	router.HandleFunc(
		"/Ecoplanet/GuardarTipoContrato",
		proteccion.ProteccionLink("/Ecoplanet/TiposContratos", rutas.GuardarTipoContrato),
	)

	router.HandleFunc(
		"/Ecoplanet/EditarTipoContrato",
		proteccion.ProteccionLink("/Ecoplanet/TiposContratos", rutas.EditarTipoContrato),
	)

	// =====================================
	// PUESTOS
	// =====================================

	router.HandleFunc(
		"/Ecoplanet/Puestos",
		proteccion.ProteccionLink("/Ecoplanet/Puestos", rutas.Puestos),
	)

	router.HandleFunc(
		"/Ecoplanet/GuardarPuesto",
		proteccion.ProteccionLink("/Ecoplanet/Puestos", rutas.GuardarPuesto),
	)

	router.HandleFunc(
		"/Ecoplanet/EditarPuesto",
		proteccion.ProteccionLink("/Ecoplanet/Puestos", rutas.EditarPuesto),
	)

	router.HandleFunc(
		"/Ecoplanet/CambiarEstadoPuesto",
		proteccion.ProteccionLink("/Ecoplanet/Puestos", rutas.CambiarEstadoPuesto),
	)

	// =====================================
	// DEPARTAMENTOS
	// =====================================

	router.HandleFunc(
		"/Ecoplanet/Departamentos",
		proteccion.ProteccionLink("/Ecoplanet/Departamentos", rutas.Departamentos),
	)

	router.HandleFunc(
		"/Ecoplanet/GuardarDepartamento",
		proteccion.ProteccionLink("/Ecoplanet/Departamentos", rutas.GuardarDepartamento),
	)

	router.HandleFunc(
		"/Ecoplanet/EditarDepartamento",
		proteccion.ProteccionLink("/Ecoplanet/Departamentos", rutas.EditarDepartamento),
	)

	router.HandleFunc(
		"/Ecoplanet/ObtenerDepartamento",
		proteccion.ProteccionLink("/Ecoplanet/Departamentos", rutas.ObtenerDepartamento),
	)

	router.HandleFunc(
		"/Ecoplanet/CambiarEstadoDepartamento",
		proteccion.ProteccionLink("/Ecoplanet/Departamentos", rutas.CambiarEstadoDepartamento),
	)

}
