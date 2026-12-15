package rutas

import (
	"Ecoplanet/conectar"
	"Ecoplanet/utilidades"
	"fmt"
	"html/template"
	"net/http"
	"strings"
)

//Para crear materiales.

func ClasificacionesInternas(w http.ResponseWriter, r *http.Request) {
	data, err := datosBase(w, r)
	if err != nil {
		return
	}

	clasificaciones, err := ObtenerClasificacionesInternas()
	if err != nil {
		fmt.Println("ERROR AL OBTENER CLASIFICACIONES, ", err)
	}

	data["clasificaciones"] = clasificaciones

	tpl := template.Must(template.ParseFiles(
		"templates/principal/nuevaClasificacionMateriales.html",
		menuOpciones,
		layoutBase,
	))
	_ = tpl.ExecuteTemplate(w, "layout", data)
}

func CrearClasificacion(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/Ecoplanet/Clasificacion_Materiales", http.StatusSeeOther)
		return
	}

	nombre := strings.TrimSpace(r.FormValue("nombre"))
	disposicion := strings.TrimSpace(r.FormValue("disposicion"))

	if nombre == "" || disposicion == "" {
		fmt.Println("⚠️ Campos vacíos en clasificación")
		http.Redirect(w, r, "/Ecoplanet/Clasificacion_Materiales", http.StatusSeeOther)
		return
	}

	tamila_id, _ := utilidades.RetornarLogin(r)

	// 🔥 SOLO ESTO

	_, err := conectar.Db.Exec(`
		INSERT INTO clasificaciones_internas
		(nombre, disposicion_final, creado_por)
		VALUES (?,?,?)
	`, nombre, disposicion, tamila_id)

	if err != nil {
		fmt.Println("❌ Error insertando clasificación:", err)
	}

	http.Redirect(w, r, "/Ecoplanet/Clasificacion_Materiales", http.StatusSeeOther)
}

func EditarClasificacion(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/Ecoplanet/Clasificacion_Materiales", http.StatusSeeOther)
		return
	}

	id := r.FormValue("id")
	nombre := strings.TrimSpace(r.FormValue("nombre"))
	disposicion := strings.TrimSpace(r.FormValue("disposicion"))

	if id == "" || nombre == "" || disposicion == "" {
		fmt.Println("⚠️ Datos incompletos")
		http.Redirect(w, r, "/Ecoplanet/Clasificacion_Materiales", http.StatusSeeOther)
		return
	}

	tamila_id, _ := utilidades.RetornarLogin(r)

	_, err := conectar.Db.Exec(`
		UPDATE clasificaciones_internas 
		SET nombre = ?, 
		    disposicion_final = ?, 
		    modificado_por = ?,
		    fecha_modificacion = NOW()
		WHERE id = ?
	`, nombre, disposicion, tamila_id, id)

	if err != nil {
		fmt.Println("❌ ERROR UPDATE:", err)
	}

	http.Redirect(w, r, "/Ecoplanet/Clasificacion_Materiales", http.StatusSeeOther)
}

func MaterialesGenerales(w http.ResponseWriter, r *http.Request) {
	data, err := datosBase(w, r)
	if err != nil {
		return
	}

	materiales, err := ObtenerMateriales()
	if err != nil {
		fmt.Println("ERROR AL OBTENER MATERIALES")
	}

	clasificaciones, err := ObtenerClasificacionesInternas()
	if err != nil {
		fmt.Println("ERROR AL OBTENER CLASIFICACIONES")
	}

	data["materiales"] = materiales
	data["clasificaciones"] = clasificaciones

	tpl := template.Must(template.ParseFiles(
		"templates/principal/articulosGeneral.html",
		menuOpciones,
		layoutBase,
	))

	_ = tpl.ExecuteTemplate(w, "layout", data)
}

func CrearMaterial(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/Ecoplanet/Articulos", http.StatusSeeOther)
		return
	}

	nombre := strings.TrimSpace(r.FormValue("nombre"))
	clasificacion := r.FormValue("clasificacion")

	if nombre == "" || clasificacion == "" {
		fmt.Println("⚠️ Campos vacíos")
		http.Redirect(w, r, "/Ecoplanet/Articulos", http.StatusSeeOther)
		return
	}

	tamila_id, _ := utilidades.RetornarLogin(r)

	_, err := conectar.Db.Exec(`
		INSERT INTO materiales_generales
		(nombre, clasificacion_id, creado_por)
		VALUES (?,?,?)
	`, nombre, clasificacion, tamila_id)

	if err != nil {
		fmt.Println("❌ Error creando material:", err)
	}

	http.Redirect(w, r, "/Ecoplanet/Articulos", http.StatusSeeOther)
}
func EditarMaterial(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/Ecoplanet/Articulos", http.StatusSeeOther)
		return
	}

	id := r.FormValue("id")
	nombre := strings.TrimSpace(r.FormValue("nombre"))
	clasificacion := r.FormValue("clasificacion")

	if id == "" || nombre == "" || clasificacion == "" {
		fmt.Println("⚠️ Datos incompletos")
		http.Redirect(w, r, "/Ecoplanet/Articulos", http.StatusSeeOther)
		return
	}

	tamila_id, _ := utilidades.RetornarLogin(r)

	_, err := conectar.Db.Exec(`
		UPDATE materiales_generales
		SET nombre = ?,
		    clasificacion_id = ?,
		    modificado_por = ?,
		    fecha_modificacion = NOW()
		WHERE id = ?
	`, nombre, clasificacion, tamila_id, id)

	if err != nil {
		fmt.Println("❌ Error editando material:", err)
	}

	http.Redirect(w, r, "/Ecoplanet/Articulos", http.StatusSeeOther)
}
