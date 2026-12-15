package router

import (
	"Ecoplanet/proteccion"
	"Ecoplanet/rutas"

	"github.com/gorilla/mux"
)

func RegistrarRutasWeb(router *mux.Router) {

	//==========================================
	// ADMINISTRACIÓN DEL SITIO WEB
	//==========================================

	router.HandleFunc(
		"/Ecoplanet/AdminContenidoNosotros",
		proteccion.ProteccionLink("/Ecoplanet/AdminContenidoNosotros", rutas.AdminContenidoNosotros),
	)

	router.HandleFunc(
		"/GuardarContenidoNosotros",
		proteccion.ProteccionLink("/Ecoplanet/AdminContenidoNosotros", rutas.GuardarContenidoNosotros),
	)

	router.HandleFunc(
		"/Ecoplanet/AdminCapacitaciones",
		proteccion.ProteccionLinkTipo("/Ecoplanet/AdminCapacitaciones", 1, rutas.AdminCapacitaciones),
	)

	router.HandleFunc(
		"/Ecoplanet/GuardarCapacitacion",
		proteccion.ProteccionLink("/Ecoplanet/AdminCapacitaciones", rutas.GuardarCapacitacion),
	)

	router.HandleFunc(
		"/Ecoplanet/EditarCapacitacion",
		proteccion.ProteccionLink("/Ecoplanet/AdminCapacitaciones", rutas.EditarCapacitacion),
	)

	router.HandleFunc(
		"/Ecoplanet/EliminarCapacitacion",
		proteccion.ProteccionLinkTipo("/Ecoplanet/AdminCapacitaciones", 1, rutas.EliminarCapacitacion),
	)

	router.HandleFunc(
		"/Ecoplanet/GuardarFotografiaCapacitacion",
		proteccion.ProteccionLinkTipo("/Ecoplanet/AdminCapacitaciones", 1, rutas.GuardarFotografiaCapacitacion),
	)

	router.HandleFunc(
		"/Ecoplanet/EliminarFotoCapacitacion",
		proteccion.ProteccionLink("/Ecoplanet/AdminCapacitaciones", rutas.EliminarFotoCapacitacion),
	)

	//==========================================
	// PÁGINAS WEB
	//==========================================

	router.HandleFunc("/Inicio", rutas.WebInicio)
	router.HandleFunc("/nosotros", rutas.Nosotros)
	router.HandleFunc("/servicios", rutas.Servicios)
	router.HandleFunc("/contacto", rutas.Contacto)
	router.HandleFunc("/politica-ambiental", rutas.PoliticaAmbiental)
	router.HandleFunc("/Trazabilidad", rutas.Trazabilidad)
	router.HandleFunc("/capacitaciones", rutas.CapacitacinAmbiental)

	router.HandleFunc(
		"/Ecoplanet/Contacto/Guardar",
		rutas.GuardarMensaje,
	).Methods("POST")

	//==========================================
	// MENSAJES
	//==========================================

	router.HandleFunc(
		"/Ecoplanet/Mensajes",
		proteccion.ProteccionLink("/Ecoplanet/Mensajes", rutas.VerMensajes),
	)

	router.HandleFunc(
		"/Ecoplanet/Mensajes/Seguimiento",
		proteccion.ProteccionLinkTipo("/Ecoplanet/Mensajes", 1, rutas.TomarSeguimiento),
	).Methods("POST")

	router.HandleFunc(
		"/Ecoplanet/Mensajes/Finalizar",
		proteccion.ProteccionLinkTipo("/Ecoplanet/Mensajes", 1, rutas.FinalizarMensaje),
	).Methods("POST")
}
