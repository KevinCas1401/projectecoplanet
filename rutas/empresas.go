package rutas

import (
	"Ecoplanet/utilidades"
	"html/template"
	"net/http"
)

func LoginEmpresas(w http.ResponseWriter, r *http.Request) {

	// 🔥 BLOQUEO FUERTE CACHE
	w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate, max-age=0")
	w.Header().Set("Pragma", "no-cache")
	w.Header().Set("Expires", "0")

	session, _ := utilidades.Store.Get(r, "session-empresa")

	// si ya está logueado
	if session.Values["empresa_id"] != nil {
		http.Redirect(w, r, "/empresa/home", http.StatusSeeOther)
		return
	}

	tpl := template.Must(template.ParseFiles("templates/web/loginEmpresas.html"))

	data := map[string]interface{}{}

	tpl.Execute(w, data)
}
