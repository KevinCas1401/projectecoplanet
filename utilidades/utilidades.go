package utilidades

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/gorilla/sessions"
)

var FRONTED string = "templates/layout/fronted.html"
var Store = sessions.NewCookieStore([]byte("session-name"))

func init() {
	Store = sessions.NewCookieStore([]byte("session-name"))

	Store.Options = &sessions.Options{
		Path:     "/",
		MaxAge:   0, // La sesión termina al cerrar el navegador
		HttpOnly: true,
		Secure:   false, // Cambiar a true cuando uses HTTPS
		SameSite: http.SameSiteLaxMode,
	}
}

func MensajesFlash(response http.ResponseWriter, request *http.Request, css string, mensaje string) {
	session, err := Store.Get(request, "flash-session")
	if err != nil {
		fmt.Println(err.Error())
		http.Error(response, err.Error(), http.StatusInternalServerError)
		return
	}

	session.AddFlash(css, "css")
	session.AddFlash(mensaje, "mensaje")
	session.Save(request, response)

}

func RetornarMensajeFlash(response http.ResponseWriter, request *http.Request) (string, string) {
	session, _ := Store.Get(request, "flash-session")

	flashesCSS := session.Flashes("css")
	flashesMensaje := session.Flashes("mensaje")
	session.Save(request, response)

	var css, mensaje string
	if len(flashesCSS) > 0 {
		css = flashesCSS[0].(string)
	}
	if len(flashesMensaje) > 0 {
		mensaje = flashesMensaje[0].(string)
	}
	return css, mensaje
}

func RetornarLogin(request *http.Request) (string, string) {

	session, _ := Store.Get(request, "session-name")

	tamila_id := ""
	tamila_nombre := ""

	// 🔥 manejar múltiples tipos
	if val, ok := session.Values["tamila_id"]; ok && val != nil {
		switch v := val.(type) {
		case string:
			tamila_id = v
		case int:
			tamila_id = strconv.Itoa(v)
		case int64:
			tamila_id = strconv.FormatInt(v, 10)
		default:
			fmt.Println("Tipo inesperado en tamila_id:", v)
		}
	}

	if val, ok := session.Values["tamila_nombre"]; ok && val != nil {
		if nombre, ok := val.(string); ok {
			tamila_nombre = nombre
		}
	}

	return tamila_id, tamila_nombre
}
