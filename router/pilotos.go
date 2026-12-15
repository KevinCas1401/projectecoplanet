package router

import (
	"Ecoplanet/proteccion"
	"Ecoplanet/rutas"

	"github.com/gorilla/mux"
)

func RegistrarRutasPilotos(router *mux.Router) {

	// MOSTRAR
	router.HandleFunc(
		"/Ecoplanet/Pilotos",
		proteccion.ProteccionLink("/Ecoplanet/Pilotos", rutas.Pilotos),
	)

	// CREAR
	router.HandleFunc(
		"/Ecoplanet/Pilotos/NuevoPiloto_post",
		proteccion.ProteccionLink("/Ecoplanet/Pilotos", rutas.RegistroPiloto),
	)

	// OBTENER
	router.HandleFunc(
		"/Ecoplanet/Pilotos/Obtener",
		proteccion.ProteccionLink("/Ecoplanet/Pilotos", rutas.ObtenerPiloto),
	)

	// EDITAR
	router.HandleFunc(
		"/Ecoplanet/Pilotos/EditarPiloto_post",
		proteccion.ProteccionLink("/Ecoplanet/Pilotos", rutas.EditarPiloto),
	)
}
