package proteccion

import (
	"Ecoplanet/rutas"
	"Ecoplanet/utilidades"
	"fmt"
	"net/http"
	"strconv"
	"time"
)

func RespuestaNoAutorizado(w http.ResponseWriter, r *http.Request) {

	// Si la petición es AJAX devolvemos 401
	if r.Header.Get("X-Requested-With") == "XMLHttpRequest" ||
		r.Header.Get("Accept") == "application/json" {

		http.Error(w, "Sesión expirada", http.StatusUnauthorized)
		return
	}

	// Si es una petición normal
	http.Redirect(w, r, "/Principal", http.StatusSeeOther)
}

func CerrarSesion(w http.ResponseWriter, r *http.Request) {

	session, err := utilidades.Store.Get(r, "session-name")
	if err != nil {
		return
	}

	session.Options.MaxAge = -1
	_ = session.Save(r, w)
}

func convertirID(valor interface{}) int {

	switch v := valor.(type) {

	case int:
		return v

	case int64:
		return int(v)

	case string:

		id, err := strconv.Atoi(v)
		if err != nil {
			return 0
		}

		return id

	default:
		return 0
	}
}

func Proteccion(next http.HandlerFunc) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {

		// Evitar caché
		w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
		w.Header().Set("Pragma", "no-cache")
		w.Header().Set("Expires", "0")

		session, err := utilidades.Store.Get(r, "session-name")
		if err != nil {
			RespuestaNoAutorizado(w, r)
			return
		}

		// Validar que exista el usuario
		val, ok := session.Values["tamila_id"]
		if !ok || val == nil {
			CerrarSesion(w, r)
			RespuestaNoAutorizado(w, r)
			return
		}

		idUsuario := convertirID(val)

		if idUsuario == 0 {
			CerrarSesion(w, r)
			RespuestaNoAutorizado(w, r)
			return
		}

		// Validar tiempo de inactividad
		if ultima, ok := session.Values["ultima_actividad"].(int64); ok {

			tiempoActual := time.Now().Unix()

			if tiempoActual-ultima > 30*60 {

				CerrarSesion(w, r)

				RespuestaNoAutorizado(w, r)
				return
			}
		}

		// Renovar actividad
		session.Values["ultima_actividad"] = time.Now().Unix()

		if err := session.Save(r, w); err != nil {
			fmt.Println("Error guardando sesión:", err)
			CerrarSesion(w, r)
			RespuestaNoAutorizado(w, r)
			return
		}

		next.ServeHTTP(w, r)
	}
}

func ProteccionLink(enlace string, next http.HandlerFunc) http.HandlerFunc {

	return Proteccion(func(w http.ResponseWriter, r *http.Request) {

		idUsuario := obtenerIDUsuario(r)

		if idUsuario == 0 {
			RespuestaNoAutorizado(w, r)
			return
		}

		if !rutas.UsuarioTieneAcceso(idUsuario, enlace) {
			http.Redirect(w, r, "/home", http.StatusSeeOther)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func ProteccionLinkTipo(enlace string, tipo int, next http.HandlerFunc) http.HandlerFunc {

	return Proteccion(func(w http.ResponseWriter, r *http.Request) {

		idUsuario := obtenerIDUsuario(r)

		if idUsuario == 0 {
			RespuestaNoAutorizado(w, r)
			return
		}

		// Validar acceso al módulo
		if !rutas.UsuarioTieneAcceso(idUsuario, enlace) {
			http.Redirect(w, r, "/home", http.StatusSeeOther)
			return
		}

		// Validar tipo de acceso
		if !rutas.UsuarioTieneTipoAcceso(idUsuario, enlace, tipo) {
			http.Redirect(w, r, "/home", http.StatusSeeOther)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func obtenerIDUsuario(r *http.Request) int {

	session, err := utilidades.Store.Get(r, "session-name")
	if err != nil {
		return 0
	}

	val, ok := session.Values["tamila_id"]
	if !ok || val == nil {
		return 0
	}

	return convertirID(val)
}

// ESTO ES PARA PROTECCIÓN DE EMPRESAS
func ProteccionEmpresa(next http.HandlerFunc) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {

		// Evitar que el navegador use páginas protegidas desde caché
		w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate, max-age=0")
		w.Header().Set("Pragma", "no-cache")
		w.Header().Set("Expires", "0")

		session, err := utilidades.Store.Get(r, "session-empresa")
		if err != nil {
			http.Redirect(w, r, "/Ecoplanet/Empresas", http.StatusSeeOther)
			return
		}

		// Verificar sesión
		if session.Values["empresa_id"] == nil {

			session.Options.MaxAge = -1
			_ = session.Save(r, w)

			http.Redirect(w, r, "/Ecoplanet/Empresas", http.StatusSeeOther)
			return
		}

		// Verificar última actividad
		ultima, ok := session.Values["ultima_actividad"].(int64)
		if !ok {

			session.Options.MaxAge = -1
			_ = session.Save(r, w)

			http.Redirect(w, r, "/logoutEmpresa", http.StatusSeeOther)
			return
		}

		tiempoActual := time.Now().Unix()

		// 1 minuto de inactividad (PRUEBAS)
		if tiempoActual-ultima > 30*60 {

			session.Options.MaxAge = -1
			_ = session.Save(r, w)

			http.Redirect(w, r, "/logoutEmpresa", http.StatusSeeOther)
			return
		}

		// Actualizar última actividad
		session.Values["ultima_actividad"] = tiempoActual

		if err := session.Save(r, w); err != nil {

			session.Options.MaxAge = -1
			_ = session.Save(r, w)

			http.Redirect(w, r, "/logoutEmpresa", http.StatusSeeOther)
			return
		}

		next.ServeHTTP(w, r)
	}
}
