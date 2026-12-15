package router

import (
	"Ecoplanet/proteccion"
	"Ecoplanet/rutas"

	"github.com/gorilla/mux"
)

func RegistrarRutasEmpresas(router *mux.Router) {

	//==========================================
	// LOGIN EMPRESAS
	//==========================================

	router.HandleFunc(
		"/Ecoplanet/Empresas",
		rutas.LoginEmpresas,
	)

	router.HandleFunc(
		"/Ecoplanet/EmpresaLogin",
		rutas.Seguridad_login_empresas_post,
	).Methods("POST")

	router.HandleFunc(
		"/empresa/home",
		proteccion.ProteccionEmpresa(rutas.HomeEmpresas),
	)

	router.HandleFunc(
		"/logoutEmpresa",
		rutas.LogoutEmpresa,
	)

	router.HandleFunc(
		"/empresa/cambiarPassword",
		proteccion.ProteccionEmpresa(rutas.CambiarPasswordEmpresa),
	).Methods("POST")

	//==========================================
	// CERTIFICADOS EMPRESAS
	//==========================================

	router.HandleFunc(
		"/empresa/certificados",
		proteccion.ProteccionEmpresa(rutas.VerCertificadosEmpresa),
	)

	router.HandleFunc(
		"/empresa/certificados/listar",
		proteccion.ProteccionEmpresa(rutas.ListarCertificadosEmpresa),
	)

	router.HandleFunc(
		"/empresa/certificados/descargar",
		proteccion.ProteccionEmpresa(rutas.DescargarCertificadoEmpresa),
	)

	//==========================================
	// USUARIOS EMPRESAS
	//==========================================

	router.HandleFunc(
		"/Ecoplanet/UsuariosEmpresas",
		proteccion.ProteccionLink("/Ecoplanet/UsuariosEmpresas", rutas.VerUsuariosEmpresas),
	)

	router.HandleFunc(
		"/empresa/usuarios/listar", proteccion.ProteccionLink("/Ecoplanet/UsuariosEmpresas", rutas.ListarUsuariosEmpresas),
	)

	router.HandleFunc(
		"/empresa/usuarios/crear",
		proteccion.ProteccionLink("/Ecoplanet/UsuariosEmpresas", rutas.CrearUsuarioEmpresa),
	)

	router.HandleFunc(
		"/empresa/usuarios/estado",
		proteccion.ProteccionLink("/Ecoplanet/UsuariosEmpresas", rutas.CambiarEstadoUsuarioEmpresa),
	)

	router.HandleFunc(
		"/empresa/usuarios/password/",
		proteccion.ProteccionLink("/Ecoplanet/UsuariosEmpresas", rutas.CambiarPasswordUsuarioEmpresa),
	)

	router.HandleFunc(
		"/empresa/usuarios/editar",
		proteccion.ProteccionLink("/Ecoplanet/UsuariosEmpresas,", rutas.EditarUsuarioEmpresa),
	)

	//==========================================
	// ACCESOS EMPRESAS
	//==========================================

	router.HandleFunc(
		"/Ecoplanet/AccesosEmpresas",
		proteccion.ProteccionLink("/Ecoplanet/AccesosEmpresas", rutas.VerAccesosEmpresas),
	)

	router.HandleFunc(
		"/Ecoplanet/AccesosEmpresas/Listar",
		proteccion.ProteccionLink("/Ecoplanet/AccesosEmpresas", rutas.ListarSucursalesUsuarioEmpresa),
	).Methods("POST")

	router.HandleFunc(
		"/Ecoplanet/AccesosEmpresas/Asignar",
		proteccion.ProteccionLink("/Ecoplanet/AccesosEmpresas", rutas.AsignarSucursalUsuario),
	).Methods("POST")

	router.HandleFunc(
		"/Ecoplanet/AccesosEmpresas/Quitar",
		proteccion.ProteccionLink("/Ecoplanet/AccesosEmpresas", rutas.QuitarSucursalUsuario),
	).Methods("POST")
}
