package rutas

import (
	"html/template"
	"net/http"
)

func Home(w http.ResponseWriter, r *http.Request) {
	// esta página sí usa layout
	tpl := template.Must(template.ParseFiles(
		"templates/principal/home.html",
		menuOpciones,
		layoutBase,
	))

	data, err := datosBase(w, r)
	if err != nil {
		return
	}

	_ = tpl.ExecuteTemplate(w, "layout", data)
}
