package router

import (
	"Ecoplanet/proteccion"
	"Ecoplanet/rutas"

	"github.com/gorilla/mux"
)

func RegistrarRutasUsuarios(router *mux.Router) {

	// =====================================
	// USUARIOS DEL SISTEMA
	// =====================================

	router.HandleFunc(
		"/Ecoplanet/Usuariosecoplanet",
		proteccion.ProteccionLink("/Ecoplanet/Usuariosecoplanet", rutas.CreateUser),
	)

	router.HandleFunc(
		"/Ecoplanet/registrouser/post",
		proteccion.ProteccionLink("/Ecoplanet/Usuariosecoplanet", rutas.Registro_Uusuario_Post),
	)

	// =====================================
	// CAMBIO DE PASSWORD
	// =====================================

	router.HandleFunc(
		"/cambiar-password",
		proteccion.Proteccion(rutas.CambiarPassword),
	).Methods("POST")

}
