package rutas

import (
	"Ecoplanet/conectar"
	"Ecoplanet/modelos"
	"Ecoplanet/utilidades"
	"fmt"
	"html/template"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

type ValorInstitucional struct {
	Icono       string
	Titulo      string
	Descripcion string
}

type ContenidoNosotros struct {
	NosotrosTitulo      string
	NosotrosDescripcion string

	QuienesSomosTitulo string
	QuienesSomos       string

	QueHacemosTitulo string
	QueHacemos       string

	MisionVisionTitulo      string
	MisionVisionDescripcion string

	MisionTitulo string
	Mision       string

	VisionTitulo string
	Vision       string

	ValoresTitulo string

	LicenciaTitulo      string
	LicenciaDescripcion string

	LicenciaCardTitulo string
	LicenciaCardTexto  string

	LicenciaImagenTitulo      string
	LicenciaImagen            string
	LicenciaImagenDescripcion string

	Valores []ValorInstitucional
}

func AdminContenidoNosotros(w http.ResponseWriter, r *http.Request) {

	data, err := datosBase(w, r)
	if err != nil {
		return
	}

	// 🔥 OBTENER CONTENIDO
	contenido, err := ObtenerContenidoNosotros()
	if err != nil {
		http.Error(w, "Error al obtener contenido", http.StatusInternalServerError)
		return
	}

	// 🔥 ENVIAR A LA VISTA
	data["NosotrosTitulo"] = contenido.NosotrosTitulo
	data["NosotrosDescripcion"] = contenido.NosotrosDescripcion

	data["QuienesSomosTitulo"] = contenido.QuienesSomosTitulo
	data["QuienesSomos"] = contenido.QuienesSomos

	data["QueHacemosTitulo"] = contenido.QueHacemosTitulo
	data["QueHacemos"] = contenido.QueHacemos

	data["MisionVisionTitulo"] = contenido.MisionVisionTitulo
	data["MisionVisionDescripcion"] = contenido.MisionVisionDescripcion

	data["MisionTitulo"] = contenido.MisionTitulo
	data["Mision"] = contenido.Mision

	data["VisionTitulo"] = contenido.VisionTitulo
	data["Vision"] = contenido.Vision

	data["ValoresTitulo"] = contenido.ValoresTitulo

	data["LicenciaTitulo"] = contenido.LicenciaTitulo
	data["LicenciaDescripcion"] = contenido.LicenciaDescripcion

	data["LicenciaCardTitulo"] = contenido.LicenciaCardTitulo
	data["LicenciaCardTexto"] = contenido.LicenciaCardTexto

	data["LicenciaImagenTitulo"] = contenido.LicenciaImagenTitulo
	data["LicenciaImagen"] = contenido.LicenciaImagen
	data["LicenciaImagenDescripcion"] = contenido.LicenciaImagenDescripcion

	data["Valores"] = contenido.Valores

	tpl := template.Must(template.ParseFiles(
		"templates/principal/administracionNosotros.html",
		menuOpciones,
		layoutBase,
	))

	_ = tpl.ExecuteTemplate(w, "layout", data)
}

func ObtenerContenidoNosotros() (ContenidoNosotros, error) {

	var contenido ContenidoNosotros

	query := `
	SELECT

		nosotros_titulo,
		nosotros_descripcion,

		quienes_somos_titulo,
		quienes_somos,

		que_hacemos_titulo,
		que_hacemos,

		mision_vision_titulo,
		mision_vision_descripcion,

		mision_titulo,
		mision,

		vision_titulo,
		vision,

		valores_titulo,

		licencia_titulo,
		licencia_descripcion,

		licencia_card_titulo,
		licencia_card_texto,

		licencia_imagen_titulo,
		licencia_imagen,
		licencia_imagen_descripcion

	FROM contenido_nosotros
	LIMIT 1
	`

	err := conectar.Db.QueryRow(query).Scan(

		&contenido.NosotrosTitulo,
		&contenido.NosotrosDescripcion,

		&contenido.QuienesSomosTitulo,
		&contenido.QuienesSomos,

		&contenido.QueHacemosTitulo,
		&contenido.QueHacemos,

		&contenido.MisionVisionTitulo,
		&contenido.MisionVisionDescripcion,

		&contenido.MisionTitulo,
		&contenido.Mision,

		&contenido.VisionTitulo,
		&contenido.Vision,

		&contenido.ValoresTitulo,

		&contenido.LicenciaTitulo,
		&contenido.LicenciaDescripcion,

		&contenido.LicenciaCardTitulo,
		&contenido.LicenciaCardTexto,

		&contenido.LicenciaImagenTitulo,
		&contenido.LicenciaImagen,
		&contenido.LicenciaImagenDescripcion,
	)

	if err != nil {
		return contenido, err
	}

	// 🔥 OBTENER VALORES
	rows, err := conectar.Db.Query(`
		SELECT icono, titulo, descripcion
		FROM valores_institucionales
	`)
	if err != nil {
		return contenido, err
	}
	defer rows.Close()

	for rows.Next() {

		var valor ValorInstitucional

		err := rows.Scan(
			&valor.Icono,
			&valor.Titulo,
			&valor.Descripcion,
		)

		if err != nil {
			continue
		}

		contenido.Valores = append(contenido.Valores, valor)
	}

	return contenido, nil
}

func GuardarContenidoNosotros(w http.ResponseWriter, r *http.Request) {

	if r.Method != "POST" {

		http.Redirect(w, r, "/Ecoplanet/AdminContenidoNosotros", http.StatusSeeOther)
		return
	}

	nosotrosTitulo := r.FormValue("nosotros_titulo")
	nosotrosDescripcion := r.FormValue("nosotros_descripcion")

	quienesSomos := r.FormValue("quienes_somos")

	queHacemos := r.FormValue("que_hacemos")

	mision := r.FormValue("mision")

	vision := r.FormValue("vision")

	query := `
	UPDATE contenido_nosotros SET

		nosotros_titulo = ?,
		nosotros_descripcion = ?,

		quienes_somos = ?,

		que_hacemos = ?,

		mision = ?,

		vision = ?

	WHERE id = 1
	`

	_, err := conectar.Db.Exec(

		query,

		nosotrosTitulo,
		nosotrosDescripcion,

		quienesSomos,

		queHacemos,

		mision,

		vision,
	)

	if err != nil {

		fmt.Println("ERROR ACTUALIZANDO CONTENIDO:", err)

		http.Error(w, "Error al guardar", 500)
		return
	}

	http.Redirect(w, r,
		"/Ecoplanet/AdminContenidoNosotros",
		http.StatusSeeOther,
	)
}

func AdminCapacitaciones(w http.ResponseWriter, r *http.Request) {

	fmt.Println("🔥 ENTRE A ADMINCAPACITACIONES")

	data, err := datosBase(w, r)
	if err != nil {
		return
	}

	capacitaciones, err := ObtenerCapacitaciones()

	for i := range capacitaciones {

		fotos, err := ObtenerFotosCapacitacion(
			capacitaciones[i].IDCapacitacion,
		)

		if err != nil {
			fmt.Println("ERROR OBTENER FOTOS:", err)
			continue
		}

		capacitaciones[i].Fotos = fotos
	}
	if err != nil {
		fmt.Println("Error obteniendo capacitaciones:", err)
		capacitaciones = []modelos.Capacitacion{}
	}

	data["Capacitaciones"] = capacitaciones

	tpl := template.Must(template.ParseFiles(
		"templates/principal/administracionCapacitaciones.html",
		menuOpciones,
		layoutBase,
	))

	err = tpl.ExecuteTemplate(w, "layout", data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func GuardarCapacitacion(w http.ResponseWriter, r *http.Request) {

	if r.Method != "POST" {
		http.Redirect(
			w,
			r,
			"/Ecoplanet/AdminCapacitaciones",
			http.StatusSeeOther,
		)
		return
	}

	titulo := r.FormValue("titulo")
	descripcion := r.FormValue("descripcion")

	if titulo == "" || descripcion == "" {

		utilidades.MensajesFlash(
			w,
			r,
			"danger",
			"Debe completar todos los campos",
		)

		http.Redirect(
			w,
			r,
			"/Ecoplanet/AdminCapacitaciones",
			http.StatusSeeOther,
		)
		return
	}

	usuarioID, _ := utilidades.RetornarLogin(r)

	fmt.Println("Usuario:", usuarioID)

	_, err := conectar.Db.Exec(`
		INSERT INTO capacitaciones(
			titulo,
			descripcion,
			usuario_creacion,
			estado
		)
		VALUES(?,?,?,1)
	`,
		titulo,
		descripcion,
		usuarioID,
	)

	if err != nil {

		fmt.Println("Error guardando capacitación:", err)

		utilidades.MensajesFlash(
			w,
			r,
			"danger",
			"Error al guardar la capacitación",
		)

	} else {

		utilidades.MensajesFlash(
			w,
			r,
			"success",
			"Capacitación creada correctamente",
		)

	}

	http.Redirect(
		w,
		r,
		"/Ecoplanet/AdminCapacitaciones",
		http.StatusSeeOther,
	)
}

func EditarCapacitacion(w http.ResponseWriter, r *http.Request) {

	if r.Method != "POST" {
		http.Redirect(
			w,
			r,
			"/Ecoplanet/AdminCapacitaciones",
			http.StatusSeeOther,
		)
		return
	}

	idCapacitacion := r.FormValue("idCapacitacion")
	titulo := r.FormValue("titulo")
	descripcion := r.FormValue("descripcion")

	if idCapacitacion == "" ||
		titulo == "" ||
		descripcion == "" {

		utilidades.MensajesFlash(
			w,
			r,
			"danger",
			"Debe completar todos los campos",
		)

		http.Redirect(
			w,
			r,
			"/Ecoplanet/AdminCapacitaciones",
			http.StatusSeeOther,
		)
		return
	}

	usuarioID, _ := utilidades.RetornarLogin(r)

	_, err := conectar.Db.Exec(`
		UPDATE capacitaciones
		SET
			titulo = ?,
			descripcion = ?,
			usuario_modificacion = ?,
			fecha_modificacion = NOW()
		WHERE idCapacitacion = ?
	`,
		titulo,
		descripcion,
		usuarioID,
		idCapacitacion,
	)

	if err != nil {

		fmt.Println("Error actualizando capacitación:", err)

		utilidades.MensajesFlash(
			w,
			r,
			"danger",
			"Error al actualizar la capacitación",
		)

	} else {

		utilidades.MensajesFlash(
			w,
			r,
			"success",
			"Capacitación actualizada correctamente",
		)

	}

	http.Redirect(
		w,
		r,
		"/Ecoplanet/AdminCapacitaciones",
		http.StatusSeeOther,
	)
}

func EliminarCapacitacion(w http.ResponseWriter, r *http.Request) {

	if r.Method != "POST" {
		http.Redirect(
			w,
			r,
			"/Ecoplanet/AdminCapacitaciones",
			http.StatusSeeOther,
		)
		return
	}

	idCapacitacion := r.FormValue("idCapacitacion")

	if idCapacitacion == "" {

		utilidades.MensajesFlash(
			w,
			r,
			"danger",
			"Capacitación inválida",
		)

		http.Redirect(
			w,
			r,
			"/Ecoplanet/AdminCapacitaciones",
			http.StatusSeeOther,
		)
		return
	}

	usuarioID, _ := utilidades.RetornarLogin(r)

	_, err := conectar.Db.Exec(`
		UPDATE capacitaciones
		SET
			estado = 0,
			usuario_modificacion = ?,
			fecha_modificacion = NOW()
		WHERE idCapacitacion = ?
	`,
		usuarioID,
		idCapacitacion,
	)

	if err != nil {

		fmt.Println("Error eliminando capacitación:", err)

		utilidades.MensajesFlash(
			w,
			r,
			"danger",
			"Error al eliminar la capacitación",
		)

	} else {

		utilidades.MensajesFlash(
			w,
			r,
			"success",
			"Capacitación eliminada correctamente",
		)

	}

	http.Redirect(
		w,
		r,
		"/Ecoplanet/AdminCapacitaciones",
		http.StatusSeeOther,
	)
}
func GuardarFotografiaCapacitacion(w http.ResponseWriter, r *http.Request) {

	if r.Method != "POST" {
		http.Redirect(
			w,
			r,
			"/Ecoplanet/AdminCapacitaciones",
			http.StatusSeeOther,
		)
		return
	}

	capacitacionID := r.FormValue("capacitacion_id")

	if capacitacionID == "" {

		utilidades.MensajesFlash(
			w,
			r,
			"danger",
			"Capacitación inválida",
		)

		http.Redirect(
			w,
			r,
			"/Ecoplanet/AdminCapacitaciones",
			http.StatusSeeOther,
		)
		return
	}

	err := r.ParseMultipartForm(10 << 20)
	if err != nil {

		fmt.Println("Error ParseMultipartForm:", err)

		utilidades.MensajesFlash(
			w,
			r,
			"danger",
			"Error al procesar la imagen",
		)

		http.Redirect(
			w,
			r,
			"/Ecoplanet/AdminCapacitaciones",
			http.StatusSeeOther,
		)
		return
	}

	archivo, handler, err := r.FormFile("fotografia")
	if err != nil {

		fmt.Println("Error FormFile:", err)

		utilidades.MensajesFlash(
			w,
			r,
			"danger",
			"Debe seleccionar una imagen",
		)

		http.Redirect(
			w,
			r,
			"/Ecoplanet/AdminCapacitaciones",
			http.StatusSeeOther,
		)
		return
	}
	defer archivo.Close()

	usuarioID, _ := utilidades.RetornarLogin(r)

	extension := filepath.Ext(handler.Filename)

	nombreArchivo := fmt.Sprintf(
		"capacitacion_%s_%d%s",
		capacitacionID,
		time.Now().Unix(),
		extension,
	)

	rutaFisica := filepath.Join(
		"public",
		"img",
		"servicios",
		"capacitaciones",
		nombreArchivo,
	)

	destino, err := os.Create(rutaFisica)
	if err != nil {

		fmt.Println("Error creando archivo:", err)

		utilidades.MensajesFlash(
			w,
			r,
			"danger",
			"Error al guardar la imagen",
		)

		http.Redirect(
			w,
			r,
			"/Ecoplanet/AdminCapacitaciones",
			http.StatusSeeOther,
		)
		return
	}
	defer destino.Close()

	_, err = io.Copy(destino, archivo)
	if err != nil {

		fmt.Println("Error copiando archivo:", err)

		utilidades.MensajesFlash(
			w,
			r,
			"danger",
			"Error al guardar la imagen",
		)

		http.Redirect(
			w,
			r,
			"/Ecoplanet/AdminCapacitaciones",
			http.StatusSeeOther,
		)
		return
	}

	rutaBD := "/public/img/servicios/capacitaciones/" + nombreArchivo

	_, err = conectar.Db.Exec(`
		INSERT INTO fotos_capacitacion(
			capacitacion_id,
			rutaImagen,
			usuario_creacion
		)
		VALUES(?,?,?)
	`,
		capacitacionID,
		rutaBD,
		usuarioID,
	)

	if err != nil {

		fmt.Println("Error guardando foto:", err)

		utilidades.MensajesFlash(
			w,
			r,
			"danger",
			"Error al registrar la fotografía",
		)

	} else {

		utilidades.MensajesFlash(
			w,
			r,
			"success",
			"Fotografía agregada correctamente",
		)

	}

	http.Redirect(
		w,
		r,
		"/Ecoplanet/AdminCapacitaciones",
		http.StatusSeeOther,
	)
}

func ObtenerFotosCapacitacion(idCapacitacion int) ([]modelos.FotoCapacitacion, error) {

	rows, err := conectar.Db.Query(`
		SELECT
			idFoto,
			capacitacion_id,
			rutaImagen,
			usuario_creacion,
			usuario_modificacion,
			fecha_creacion,
			fecha_modificacion
		FROM fotos_capacitacion
		WHERE capacitacion_id = ?
		ORDER BY idFoto DESC
	`, idCapacitacion)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var fotos []modelos.FotoCapacitacion

	for rows.Next() {

		var foto modelos.FotoCapacitacion

		err := rows.Scan(
			&foto.IDFoto,
			&foto.CapacitacionID,
			&foto.RutaImagen,
			&foto.UsuarioCreacion,
			&foto.UsuarioModificacion,
			&foto.FechaCreacion,
			&foto.FechaModificacion,
		)

		if err != nil {
			return nil, err
		}

		fotos = append(fotos, foto)
	}

	return fotos, nil
}

func EliminarFotoCapacitacion(
	w http.ResponseWriter,
	r *http.Request,
) {

	idFoto := r.FormValue("idFoto")

	_, err := conectar.Db.Exec(`
		DELETE FROM fotos_capacitacion
		WHERE idFoto = ?
	`, idFoto)

	if err != nil {

		utilidades.MensajesFlash(
			w,
			r,
			"danger",
			"Error al eliminar fotografía",
		)

	} else {

		utilidades.MensajesFlash(
			w,
			r,
			"success",
			"Fotografía eliminada correctamente",
		)

	}

	http.Redirect(
		w,
		r,
		"/Ecoplanet/AdminCapacitaciones",
		http.StatusSeeOther,
	)
}
