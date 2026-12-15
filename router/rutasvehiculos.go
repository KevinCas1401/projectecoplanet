package router

import (
	"Ecoplanet/proteccion"
	"Ecoplanet/rutas"

	"github.com/gorilla/mux"
)

func RegistrarRutasVehiculos(router *mux.Router) {

	router.HandleFunc(
		"/Ecoplanet/Vehiculos",
		proteccion.ProteccionLink("/Ecoplanet/Vehiculos", rutas.VehiculosProveedores),
	)

	router.HandleFunc(
		"/Ecoplanet/Vehiculos/NuevoVehiculo_post",
		proteccion.ProteccionLink("/Ecoplanet/Vehiculos", rutas.RegistroVehiculo),
	)

	router.HandleFunc(
		"/Ecoplanet/Vehiculos/EditarVehiculo_post",
		proteccion.ProteccionLink("/Ecoplanet/Vehiculos", rutas.EditarVehiculo),
	)

	router.HandleFunc(
		"/Ecoplanet/Vehiculos/Obtener",
		proteccion.ProteccionLink("/Ecoplanet/Vehiculos", rutas.ObtenerVehiculo),
	)
}
