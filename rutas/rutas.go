package rutas

import (
	"Ecoplanet/conectar"
	"Ecoplanet/modelos"
	"Ecoplanet/utilidades"
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

// -----------------------------------------------------------------------------
// HELPERS GENERALES
// -----------------------------------------------------------------------------

const (
	layoutBase   = "templates/layout/fronted.html"
	menuOpciones = "templates/principal/menuopciones.html"
)

// renderPagina centraliza TODO el ritual: sesión -> empresa -> accesos -> templates
func renderPagina(w http.ResponseWriter, r *http.Request, cuerpo string, extra map[string]interface{}) {
	tpl := template.Must(template.ParseFiles(
		cuerpo,
		menuOpciones,
		layoutBase,
	))

	data, err := datosBase(w, r)
	if err != nil {
		// datosBase ya redirigió o ya escribió el error
		return
	}

	// mezclar extra en data
	for k, v := range extra {
		data[k] = v
	}

	if err := tpl.ExecuteTemplate(w, "layout", data); err != nil {
		http.Error(w, "Error ejecutando template: "+err.Error(), http.StatusInternalServerError)
	}
}

// datosBase arma el mapa con todo lo que casi todas tus páginas necesitan
func datosBase(w http.ResponseWriter, r *http.Request) (map[string]interface{}, error) {

	css_session, css_mensaje := utilidades.RetornarMensajeFlash(w, r)

	tamila_id_str, tamila_nombre := utilidades.RetornarLogin(r)

	// 🔥 validar vacío primero
	if tamila_id_str == "" {
		http.Redirect(w, r, "/Principal", http.StatusSeeOther)
		return nil, fmt.Errorf("sesion invalida")
	}

	// 🔥 convertir string → int
	tamila_id, err := strconv.Atoi(tamila_id_str)
	if err != nil {
		fmt.Println("ERROR convirtiendo tamila_id:", err)
		http.Redirect(w, r, "/Principal", http.StatusSeeOther)
		return nil, err
	}

	// accesos por usuario
	accesos, err := ObtenerAccesos(tamila_id)
	if err != nil {
		fmt.Println("ERROR AL OBTENER LOS ACCESOS:", err)

		// 🔥 NO usar http.Error aquí
		http.Redirect(w, r, "/home", http.StatusSeeOther)
		return nil, err
	}

	return map[string]interface{}{
		"css":           css_session,
		"mensaje":       css_mensaje,
		"tamila_id":     tamila_id,
		"tamila_nombre": tamila_nombre,
		"accesos":       accesos,
	}, nil
}

// -----------------------------------------------------------------------------
// INICIO / HOME
// -----------------------------------------------------------------------------

func WebInicio(w http.ResponseWriter, r *http.Request) {
	tmpl := template.Must(template.ParseFiles(
		"templates/web/layout.html",
		"templates/web/header.html",
		"templates/web/index.html",
	))

	tmpl.ExecuteTemplate(w, "layout", nil)
}

func Nosotros(w http.ResponseWriter, r *http.Request) {

	// 🔥 OBTENER CONTENIDO
	contenido, err := ObtenerContenidoNosotros()
	if err != nil {

		http.Error(w, "Error al obtener contenido", http.StatusInternalServerError)
		return
	}

	// 🔥 ENVIAR DATOS A HTML
	data := map[string]interface{}{

		"NosotrosTitulo":      contenido.NosotrosTitulo,
		"NosotrosDescripcion": contenido.NosotrosDescripcion,

		"QuienesSomosTitulo": contenido.QuienesSomosTitulo,
		"QuienesSomos":       contenido.QuienesSomos,

		"QueHacemosTitulo": contenido.QueHacemosTitulo,
		"QueHacemos":       contenido.QueHacemos,

		"MisionVisionTitulo":      contenido.MisionVisionTitulo,
		"MisionVisionDescripcion": contenido.MisionVisionDescripcion,

		"MisionTitulo": contenido.MisionTitulo,
		"Mision":       contenido.Mision,

		"VisionTitulo": contenido.VisionTitulo,
		"Vision":       contenido.Vision,

		"ValoresTitulo": contenido.ValoresTitulo,

		"LicenciaTitulo":      contenido.LicenciaTitulo,
		"LicenciaDescripcion": contenido.LicenciaDescripcion,

		"LicenciaCardTitulo": contenido.LicenciaCardTitulo,
		"LicenciaCardTexto":  contenido.LicenciaCardTexto,

		"LicenciaImagenTitulo":      contenido.LicenciaImagenTitulo,
		"LicenciaImagen":            contenido.LicenciaImagen,
		"LicenciaImagenDescripcion": contenido.LicenciaImagenDescripcion,

		"Valores": contenido.Valores,
	}

	tmpl := template.Must(template.ParseFiles(
		"templates/web/layout.html",
		"templates/web/header.html",
		"templates/web/nosotros.html",
	))

	err = tmpl.ExecuteTemplate(w, "layout", data)
	if err != nil {

		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func Servicios(w http.ResponseWriter, r *http.Request) {
	tmpl := template.Must(template.ParseFiles(
		"templates/web/layout.html",
		"templates/web/header.html",
		"templates/web/servicios.html",
	))

	err := tmpl.ExecuteTemplate(w, "layout", nil)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func Contacto(w http.ResponseWriter, r *http.Request) {

	tmpl := template.Must(template.ParseFiles(
		"templates/web/layout.html",
		"templates/web/header.html",
		"templates/web/contactos.html",
	))

	err := tmpl.ExecuteTemplate(w, "layout", nil)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func CapacitacinAmbiental(w http.ResponseWriter, r *http.Request) {

	fmt.Println("LLEGUE A CAPACITACIONES")

	capacitaciones, err := ObtenerCapacitaciones()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	data := map[string]interface{}{
		"Capacitaciones": capacitaciones,
	}

	tmpl := template.Must(template.ParseFiles(
		"templates/web/layout.html",
		"templates/web/header.html",
		"templates/web/capacitacionambiental.html",
	))

	err = tmpl.ExecuteTemplate(w, "layout", data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func ObtenerCapacitaciones() ([]modelos.Capacitacion, error) {

	rows, err := conectar.Db.Query(`
		SELECT
			idCapacitacion,
			titulo,
			descripcion
		FROM capacitaciones
		WHERE estado = 1
		ORDER BY idCapacitacion DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var lista []modelos.Capacitacion

	for rows.Next() {

		var c modelos.Capacitacion

		err := rows.Scan(
			&c.IDCapacitacion,
			&c.Titulo,
			&c.Descripcion,
		)
		if err != nil {
			return nil, err
		}

		// Fotos
		fotoRows, err := conectar.Db.Query(`
			SELECT
				idFoto,
				capacitacion_id,
				rutaImagen
			FROM fotos_capacitacion
			WHERE capacitacion_id = ?
			ORDER BY idFoto ASC
		`, c.IDCapacitacion)

		if err == nil {

			for fotoRows.Next() {

				var foto modelos.FotoCapacitacion

				err := fotoRows.Scan(
					&foto.IDFoto,
					&foto.CapacitacionID,
					&foto.RutaImagen,
				)

				if err == nil {
					c.Fotos = append(c.Fotos, foto)
				}
			}

			fotoRows.Close()
		}

		lista = append(lista, c)
	}

	return lista, nil
}

func PoliticaAmbiental(w http.ResponseWriter, r *http.Request) {
	fmt.Println("LLEGUE A CAPACITACIONES")
	tmpl := template.Must(template.ParseFiles(
		"templates/web/layout.html",
		"templates/web/header.html",
		"templates/web/politica.html",
	))

	err := tmpl.ExecuteTemplate(w, "layout", nil)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func Trazabilidad(w http.ResponseWriter, r *http.Request) {

	tmpl := template.Must(template.ParseFiles(
		"templates/web/layout.html",
		"templates/web/header.html",
		"templates/web/trazabilidad.html",
	))

	err := tmpl.ExecuteTemplate(w, "layout", nil)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func GuardarMensaje(w http.ResponseWriter, r *http.Request) {

	err := r.ParseForm()
	if err != nil {
		http.Error(w, "Error al procesar el formulario", http.StatusBadRequest)
		return
	}

	// =========================
	// VALIDAR RECAPTCHA
	// =========================

	token := r.FormValue("g-recaptcha-response")

	if !validarRecaptcha(token) {
		utilidades.MensajesFlash(w, r, "danger", "Captcha inválido")
		http.Redirect(w, r, "/contacto", http.StatusSeeOther)
		return
	}

	// =========================
	// OBTENER DATOS
	// =========================

	nombre := r.FormValue("nombre")
	telefono := r.FormValue("telefono")
	correo := r.FormValue("correo")
	mensaje := r.FormValue("mensaje")

	// =========================
	// VALIDACIONES ANTI SPAM
	// =========================

	mensajeLower := strings.ToLower(mensaje)

	if strings.Contains(mensajeLower, "http://") ||
		strings.Contains(mensajeLower, "https://") ||
		strings.Contains(mensajeLower, "telegram") ||
		strings.Contains(mensajeLower, "whatsapp") {

		utilidades.MensajesFlash(w, r, "danger", "Mensaje detectado como spam")
		http.Redirect(w, r, "/contacto", http.StatusSeeOther)
		return
	}

	// =========================
	// GUARDAR
	// =========================

	_, err = conectar.Db.Exec(`
		INSERT INTO mensajes_contacto (
			nombre,
			telefono,
			correo,
			mensaje,
			estado,
			asignado_a
		) VALUES (?, ?, ?, ?, 'pendiente', NULL)
	`, nombre, telefono, correo, mensaje)

	if err != nil {
		utilidades.MensajesFlash(w, r, "danger", "Error al enviar mensaje")
		fmt.Println("ERROR AL GUARDAR MENSAJE: ", err)
		return
	}

	utilidades.MensajesFlash(w, r, "success", "Mensaje enviado correctamente")
	http.Redirect(w, r, "/contacto", http.StatusSeeOther)
}

type RecaptchaResponse struct {
	Success bool `json:"success"`
}

func validarRecaptcha(token string) bool {

	secretKey := "6LdX1OgsAAAAAJ_cpgLjoR5FvgHdg6bJdyb0RhAJ"

	resp, err := http.PostForm(
		"https://www.google.com/recaptcha/api/siteverify",
		url.Values{
			"secret":   {secretKey},
			"response": {token},
		},
	)

	if err != nil {
		return false
	}

	defer resp.Body.Close()

	var result RecaptchaResponse

	json.NewDecoder(resp.Body).Decode(&result)

	return result.Success
}

func VerMensajes(w http.ResponseWriter, r *http.Request) {

	data, err := datosBase(w, r)
	if err != nil {
		return
	}

	rows, err := conectar.Db.Query(`
	SELECT 
		m.id,
		m.nombre,
		m.telefono,
		m.correo,
		m.mensaje,
		m.estado,
		u.nombreusuario,
		DATE_FORMAT(m.fecha_creacion,'%d/%m/%Y %H:%i')
	FROM mensajes_contacto m
	LEFT JOIN usuario u 
		ON m.asignado_a = u.idusuario
	ORDER BY m.estado='pendiente' DESC, m.fecha_creacion DESC
`)

	var pendientes int

	err = conectar.Db.QueryRow(`
    SELECT COUNT(*) 
    FROM mensajes_contacto 
    WHERE estado = 'pendiente'
`).Scan(&pendientes)

	if err != nil {
		pendientes = 0
	}

	data["Pendientes"] = pendientes
	if err != nil {
		fmt.Println(err)
		return
	}

	defer rows.Close()

	var lista []Mensaje

	for rows.Next() {
		var m Mensaje

		rows.Scan(
			&m.ID,
			&m.Nombre,
			&m.Telefono,
			&m.Correo,
			&m.Mensaje,
			&m.Estado,
			&m.Usuario,
			&m.Fecha,
		)

		lista = append(lista, m)
	}

	data["Mensajes"] = lista

	tpl := template.Must(template.ParseFiles(
		"templates/principal/mensajes.html",
		menuOpciones,
		layoutBase,
	))

	_ = tpl.ExecuteTemplate(w, "layout", data)
}

func FinalizarMensaje(w http.ResponseWriter, r *http.Request) {

	idMensaje := r.FormValue("id")

	_, err := conectar.Db.Exec(`
		UPDATE mensajes_contacto 
		SET estado = 'finalizado'
		WHERE id = ?
	`, idMensaje)

	if err != nil {
		fmt.Println("Error finalizar:", err)
	}

	http.Redirect(w, r, "/Ecoplanet/Mensajes", http.StatusSeeOther)
}

type Mensaje struct {
	ID       int
	Nombre   string
	Telefono string
	Correo   string
	Mensaje  string
	Estado   string
	Usuario  string
	Fecha    string
}

func TomarSeguimiento(w http.ResponseWriter, r *http.Request) {

	idusuario, _ := utilidades.RetornarLogin(r)

	idMensaje := r.FormValue("id")

	_, err := conectar.Db.Exec(`
		UPDATE mensajes_contacto 
		SET 
			estado = 'en seguimiento',
			asignado_a = ?,
			fecha_leido = NOW()
		WHERE id = ?
	`, idusuario, idMensaje)

	if err != nil {
		utilidades.MensajesFlash(w, r, "danger", "Error al tomar seguimiento")
		return
	}

	utilidades.MensajesFlash(w, r, "success", "Seguimiento asignado")
	http.Redirect(w, r, "/Ecoplanet/Mensajes", http.StatusSeeOther)
}

func Inicio(w http.ResponseWriter, r *http.Request) {
	template1 := template.Must(template.ParseFiles("templates/principal/login.html"))
	_ = template1.Execute(w, nil)
}

// 👇 NUEVO HANDLER 404
func PaginaNoEncontrada(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotFound)

	template1 := template.Must(template.ParseFiles("templates/principal/404.html"))
	_ = template1.Execute(w, nil)
}

func Ecoplanet(w http.ResponseWriter, r *http.Request) {

	template1 := template.Must(template.ParseFiles("templates/principal/ecoplanet.html"))
	_ = template1.Execute(w, nil)
}

// Para cargar home de empresas
func HomeEmpresas(w http.ResponseWriter, r *http.Request) {

	// 🔥 BLOQUEO FUERTE CACHE
	w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate, max-age=0")
	w.Header().Set("Pragma", "no-cache")
	w.Header().Set("Expires", "0")

	tpl := template.Must(template.ParseFiles(
		"templates/web/homeEmpresas.html",
		"templates/web/menuopcionesempresas.html",
		"templates/web/frontedempresas.html",
	))

	session, _ := utilidades.Store.Get(r, "session-empresa")

	data := map[string]interface{}{
		"nombre": session.Values["empresa_nombre"],
	}

	tpl.ExecuteTemplate(w, "layout", data)
}

func CambiarPasswordEmpresa(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	idEmpresa := ObtenerIDEmpresa(r)

	if idEmpresa == 0 {
		json.NewEncoder(w).Encode(map[string]interface{}{
			"ok":      false,
			"mensaje": "Sesión inválida.",
		})
		return
	}

	actual := strings.TrimSpace(r.FormValue("actual"))
	nueva := strings.TrimSpace(r.FormValue("nueva"))
	confirmar := strings.TrimSpace(r.FormValue("confirmar"))

	if actual == "" || nueva == "" || confirmar == "" {
		json.NewEncoder(w).Encode(map[string]interface{}{
			"ok":      false,
			"mensaje": "Complete todos los campos.",
		})
		return
	}

	if nueva != confirmar {
		json.NewEncoder(w).Encode(map[string]interface{}{
			"ok":      false,
			"mensaje": "Las nuevas contraseñas no coinciden.",
		})
		return
	}

	var passwordBD string

	err := conectar.Db.QueryRow(`
		SELECT password
		FROM usuarioEmpresas
		WHERE idusuarioEmpresa=?
	`, idEmpresa).Scan(&passwordBD)

	if err != nil {
		json.NewEncoder(w).Encode(map[string]interface{}{
			"ok":      false,
			"mensaje": "No se encontró el usuario.",
		})
		return
	}

	err = bcrypt.CompareHashAndPassword(
		[]byte(passwordBD),
		[]byte(actual),
	)

	if err != nil {
		json.NewEncoder(w).Encode(map[string]interface{}{
			"ok":      false,
			"mensaje": "La contraseña actual es incorrecta.",
		})
		return
	}

	hash, err := bcrypt.GenerateFromPassword(
		[]byte(nueva),
		bcrypt.DefaultCost,
	)

	if err != nil {
		json.NewEncoder(w).Encode(map[string]interface{}{
			"ok":      false,
			"mensaje": "Error al generar la contraseña.",
		})
		return
	}

	_, err = conectar.Db.Exec(`
		UPDATE usuarioEmpresas
		SET password=?
		WHERE idusuarioEmpresa=?
	`, string(hash), idEmpresa)

	if err != nil {
		json.NewEncoder(w).Encode(map[string]interface{}{
			"ok":      false,
			"mensaje": "No se pudo actualizar la contraseña.",
		})
		return
	}

	// 🔒 Destruir sesión
	session, _ := utilidades.Store.Get(r, "session-empresa")
	session.Options.MaxAge = -1
	session.Save(r, w)

	json.NewEncoder(w).Encode(map[string]interface{}{
		"ok":     true,
		"logout": true,
	})
}

//ESTO PARA EMPRESAS

func Seguridad_login_empresas_post(w http.ResponseWriter, r *http.Request) {

	// 🔥 BLOQUEAR CACHE
	w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate, max-age=0")
	w.Header().Set("Pragma", "no-cache")
	w.Header().Set("Expires", "0")

	var id int
	var nombre string
	var estado string
	var passwordBD string

	err := conectar.Db.QueryRow(`
		SELECT idusuarioEmpresa, nombreUsuario, estado, password
		FROM usuarioEmpresas
		WHERE correo=?`,
		r.FormValue("usuario"),
	).Scan(&id, &nombre, &estado, &passwordBD)

	if err != nil {
		utilidades.MensajesFlash(w, r, "danger", "Credenciales inválidas")
		http.Redirect(w, r, "/Ecoplanet/Empresas", http.StatusSeeOther)
		return
	}

	// 🔒 validar estado
	if estado != "ACTIVO" {
		utilidades.MensajesFlash(w, r, "danger", "Usuario inactivo")
		http.Redirect(w, r, "/Ecoplanet/Empresas", http.StatusSeeOther)
		return
	}

	// 🔐 validar contraseña
	err = bcrypt.CompareHashAndPassword([]byte(passwordBD), []byte(r.FormValue("password")))
	if err != nil {
		utilidades.MensajesFlash(w, r, "danger", "Credenciales inválidas")
		http.Redirect(w, r, "/Ecoplanet/Empresas", http.StatusSeeOther)
		return
	}

	// 🔥 SESIÓN EMPRESA (SEPARADA)
	session, _ := utilidades.Store.Get(r, "session-empresa")

	session.Values["empresa_id"] = id
	session.Values["empresa_nombre"] = nombre

	// 🔥 AQUÍ SE GUARDA LA ACTIVIDAD
	session.Values["ultima_actividad"] = time.Now().Unix()

	err = session.Save(r, w)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// 🚀 REDIRECCIÓN
	http.Redirect(w, r, "/empresa/home", http.StatusSeeOther)
}

// Para asignar a usuarios empresas.
func ListarSucursalesUsuarioEmpresa(w http.ResponseWriter, r *http.Request) {

	idUsuarioStr := r.FormValue("idusuario")
	idProveedorStr := r.FormValue("idproveedor")

	idUsuario, err := strconv.Atoi(idUsuarioStr)
	if err != nil {
		http.Error(w, "idusuario invalido", 400)
		return
	}

	type Item struct {
		ID     int    `json:"id"`
		Nombre string `json:"nombre"`
	}

	asignados := []Item{}
	disponibles := []Item{}

	// =========================
	// 🔥 ASIGNADOS (SIEMPRE)
	// =========================
	rowsA, err := conectar.Db.Query(`
		SELECT s.idSucursal, s.nombreSucursal
		FROM usuario_empresa_sucursal ues
		INNER JOIN sucursalesproveedores s ON s.idSucursal = ues.idSucursal
		WHERE ues.idUsuarioEmpresa = ?
	`, idUsuario)

	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	defer rowsA.Close()

	for rowsA.Next() {
		var i Item
		rowsA.Scan(&i.ID, &i.Nombre)
		asignados = append(asignados, i)
	}

	// =========================
	// 🟢 DISPONIBLES (SOLO SI HAY PROVEEDOR)
	// =========================
	if idProveedorStr != "" {

		idProveedor, _ := strconv.Atoi(idProveedorStr)

		rowsD, err := conectar.Db.Query(`
			SELECT s.idSucursal, s.nombreSucursal
			FROM sucursalesproveedores s
			WHERE s.idProveedor = ?
			AND NOT EXISTS (
				SELECT 1 
				FROM usuario_empresa_sucursal ues
				WHERE ues.idSucursal = s.idSucursal
				AND ues.idUsuarioEmpresa = ?
			)
		`, idProveedor, idUsuario)

		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		defer rowsD.Close()

		for rowsD.Next() {
			var i Item
			rowsD.Scan(&i.ID, &i.Nombre)
			disponibles = append(disponibles, i)
		}
	}

	// =========================
	respuesta := map[string]interface{}{
		"asignados":   asignados,
		"disponibles": disponibles,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(respuesta)
}

func AsignarSucursalUsuario(w http.ResponseWriter, r *http.Request) {

	idUsuario, _ := strconv.Atoi(r.FormValue("idusuario"))
	idSucursal, _ := strconv.Atoi(r.FormValue("idsucursal"))

	_, err := conectar.Db.Exec(`
		INSERT IGNORE INTO usuario_empresa_sucursal (idUsuarioEmpresa, idSucursal)
		VALUES (?,?)
	`, idUsuario, idSucursal)

	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	w.Write([]byte("ok"))
}

func QuitarSucursalUsuario(w http.ResponseWriter, r *http.Request) {

	idUsuario, _ := strconv.Atoi(r.FormValue("idusuario"))
	idSucursal, _ := strconv.Atoi(r.FormValue("idsucursal"))

	_, err := conectar.Db.Exec(`
		DELETE FROM usuario_empresa_sucursal
		WHERE idUsuarioEmpresa = ? AND idSucursal = ?
	`, idUsuario, idSucursal)

	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	w.Write([]byte("ok"))
}

func VerAccesosEmpresas(w http.ResponseWriter, r *http.Request) {

	data, err := datosBase(w, r)
	if err != nil {
		return
	}

	// =========================
	// USUARIOS EMPRESA
	// =========================
	rowsUsuarios, err := conectar.Db.Query(`
		SELECT idusuarioEmpresa, correo
		FROM usuarioEmpresas
		WHERE estado = 'ACTIVO'
	`)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer rowsUsuarios.Close()

	var usuarios []map[string]interface{}

	for rowsUsuarios.Next() {
		var id int
		var correo string

		rowsUsuarios.Scan(&id, &correo)

		usuarios = append(usuarios, map[string]interface{}{
			"id":     id,
			"correo": correo,
		})
	}

	// =========================
	// PROVEEDORES
	// =========================
	rowsProv, err := conectar.Db.Query(`
		SELECT id, nombre
		FROM proveedores
		WHERE estado = 'activo'
	`)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer rowsProv.Close()

	var proveedores []map[string]interface{}

	for rowsProv.Next() {
		var id int
		var nombre string

		rowsProv.Scan(&id, &nombre)

		proveedores = append(proveedores, map[string]interface{}{
			"id":     id,
			"nombre": nombre,
		})
	}

	// =========================
	// ENVIAR A LA VISTA
	// =========================
	data["Usuarios"] = usuarios
	data["Proveedores"] = proveedores

	// =========================
	// TEMPLATE (IGUAL A TU SISTEMA)
	// =========================
	tpl := template.Must(template.ParseFiles(
		"templates/principal/accesosEmpresas.html",
		menuOpciones,
		layoutBase,
	))

	_ = tpl.ExecuteTemplate(w, "layout", data)
}

func ObtenerIDEmpresa(r *http.Request) int {

	session, _ := utilidades.Store.Get(r, "session-empresa")

	val := session.Values["empresa_id"]

	switch v := val.(type) {

	case int:
		return v

	case int64:
		return int(v)

	case string:
		id, _ := strconv.Atoi(v)
		return id
	}

	return 0
}

func ListarCertificadosEmpresa(w http.ResponseWriter, r *http.Request) {

	idUsuarioEmpresa := ObtenerIDEmpresa(r)

	inicio := r.URL.Query().Get("inicio")
	fin := r.URL.Query().Get("fin")

	query := `SELECT
		c.idCertificado,
		c.nombreCertificado,
		s.nombreSucursal,
		c.fechaInicio,
		c.fechaCertificado,
		c.archivo
	FROM certificados c
	INNER JOIN sucursalesproveedores s
		ON c.idSucursalProveedor = s.idSucursal
	INNER JOIN usuario_empresa_sucursal ues
		ON ues.idSucursal = s.idSucursal
	WHERE ues.idUsuarioEmpresa = ?`

	var rows *sql.Rows
	var err error

	if inicio != "" && fin != "" {

		query += `
		AND (
			c.fechaInicio BETWEEN ? AND ?
			OR
			c.fechaCertificado BETWEEN ? AND ?
		)
		`

		query += ` ORDER BY c.fechaCertificado ASC`

		rows, err = conectar.Db.Query(
			query,
			idUsuarioEmpresa,
			inicio,
			fin,
			inicio,
			fin,
		)

	} else {

		query += ` ORDER BY c.fechaCertificado ASC`

		rows, err = conectar.Db.Query(
			query,
			idUsuarioEmpresa,
		)
	}

	if err != nil {
		http.Error(w, "Error al consultar certificados", http.StatusInternalServerError)
		return
	}

	defer rows.Close()

	type Certificado struct {
		Id       int    `json:"id"`
		Nombre   string `json:"nombre"`
		Sucursal string `json:"sucursal"`
		FechaIni string `json:"fechaInicio"`
		FechaFin string `json:"fechaFin"`
	}

	var lista []Certificado

	for rows.Next() {

		var c Certificado
		var archivo string
		var fechaIniBytes []byte
		var fechaFinBytes []byte

		err := rows.Scan(
			&c.Id,
			&c.Nombre,
			&c.Sucursal,
			&fechaIniBytes,
			&fechaFinBytes,
			&archivo,
		)

		if err != nil {
			fmt.Println("ERROR SCAN:", err)
			continue
		}

		c.FechaIni = string(fechaIniBytes)
		c.FechaFin = string(fechaFinBytes)

		lista = append(lista, c)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(lista)
}

func DescargarCertificadoEmpresa(w http.ResponseWriter, r *http.Request) {

	// Evitar caché
	w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate, max-age=0")
	w.Header().Set("Pragma", "no-cache")
	w.Header().Set("Expires", "0")

	idEmpresa := ObtenerIDEmpresa(r)

	if idEmpresa == 0 {
		http.Redirect(w, r, "/Ecoplanet/Empresas", http.StatusSeeOther)
		return
	}

	id := r.URL.Query().Get("id")
	if id == "" {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}

	var archivo string

	err := conectar.Db.QueryRow(`
		SELECT c.archivo
		FROM certificados c
		INNER JOIN sucursalesproveedores s
			ON c.idSucursalProveedor = s.idSucursal
		INNER JOIN usuario_empresa_sucursal ues
			ON ues.idSucursal = s.idSucursal
		WHERE c.idCertificado = ?
		AND ues.idUsuarioEmpresa = ?
	`, id, idEmpresa).Scan(&archivo)

	if err == sql.ErrNoRows {
		http.Error(w, "No autorizado", http.StatusForbidden)
		return
	}

	if err != nil {
		http.Error(w, "Error del servidor", http.StatusInternalServerError)
		return
	}

	ruta := filepath.Join("public", "certificados", archivo)

	if _, err := os.Stat(ruta); os.IsNotExist(err) {
		http.Error(w, "Archivo no encontrado", http.StatusNotFound)
		return
	}

	// Forzar descarga
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", "attachment; filename=\""+archivo+"\"")

	http.ServeFile(w, r, ruta)
}
func VerCertificadosEmpresa(w http.ResponseWriter, r *http.Request) {

	// BLOQUEAR CACHE
	w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate, max-age=0")
	w.Header().Set("Pragma", "no-cache")
	w.Header().Set("Expires", "0")

	tpl := template.Must(template.ParseFiles(
		"templates/web/certificados.html",
		"templates/web/menuopcionesempresas.html",
		"templates/web/frontedempresas.html",
	))

	session, _ := utilidades.Store.Get(r, "session-empresa")

	data := map[string]interface{}{
		"nombre": session.Values["empresa_nombre"],
	}

	tpl.ExecuteTemplate(w, "layout", data)
}

// PARA RUTAS.
func Programacion_Ruta(w http.ResponseWriter, r *http.Request) {
	renderPagina(w, r, "templates/principal/rutas.html", nil)
}

func Programacion_CargaCalendario(w http.ResponseWriter, r *http.Request) {

	fechaInicio := r.URL.Query().Get("fechaInicio")
	fechaFin := r.URL.Query().Get("fechaFin")

	if fechaInicio == "" {
		fechaInicio = time.Now().Format("2006-01-02")
	}
	if fechaFin == "" {
		fechaFin = fechaInicio
	}

	rutas, err := obtenerDatosCalendarioDesdeDB(fechaInicio, fechaFin)
	if err != nil {
		fmt.Println("❌ ERROR CALENDARIO:", err)

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"rutas": []map[string]string{}, // 🔥 IMPORTANTE
			"error": err.Error(),
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"rutas": rutas,
	})
}

func CreacionRutaPiloto(w http.ResponseWriter, r *http.Request) {

	pilotos, err := ObtenerPilotos()
	if err != nil {
		http.Error(w, "Error al obtener pilotos", http.StatusInternalServerError)
		return
	}

	type PilotoDTO struct {
		ID     string `json:"id"`
		Nombre string `json:"nombre"`
	}

	var result []PilotoDTO

	for _, p := range pilotos {
		result = append(result, PilotoDTO{
			ID:     p.Id,
			Nombre: p.Nombre,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

// Esto para la pagina de programacion Carga
func Programacion_CargaTabla(w http.ResponseWriter, r *http.Request) {

	fechaInicio := r.URL.Query().Get("fechaInicio")
	fechaFin := r.URL.Query().Get("fechaFin")

	if fechaInicio == "" {
		fechaInicio = time.Now().Format("2006-01-02")
	}
	if fechaFin == "" {
		fechaFin = fechaInicio
	}

	rutas, err := obtenerRutasDesdeDB(fechaInicio, fechaFin)
	if err != nil {
		fmt.Println("❌ ERROR TABLA:", err)

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"rutas": []modelos.Ruta{},
			"error": err.Error(),
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"rutas": rutas,
	})
}

func Programacion_Carga(w http.ResponseWriter, r *http.Request) {

	data, err := datosBase(w, r)
	if err != nil {
		return
	}

	fechaInicio := r.URL.Query().Get("fechaInicio")
	fechaFin := r.URL.Query().Get("fechaFin")

	if fechaInicio == "" {
		fechaInicio = time.Now().Format("2006-01-02")
	}
	if fechaFin == "" {
		fechaFin = fechaInicio
	}

	rutas, err := obtenerRutasDesdeDB(fechaInicio, fechaFin)
	if err != nil {
		fmt.Println("❌ ERROR OBTENER RUTAS:", err)
	}

	data["rutas"] = rutas
	data["fechaInicio"] = fechaInicio
	data["fechaFin"] = fechaFin

	tpl := template.Must(template.ParseFiles(
		"templates/principal/programacioncarga.html",
		menuOpciones,
		layoutBase,
	))

	err = tpl.ExecuteTemplate(w, "layout", data)
	if err != nil {
		fmt.Println("❌ ERROR RENDER:", err)
	}
}

// articulos por proveedor
func ArticulosProveedor(w http.ResponseWriter, r *http.Request) {
	// primero datos base
	data, err := datosBase(w, r)
	if err != nil {
		return
	}

	// cargar proveedores
	proveedores, err := ObtenerProveedores()
	if err != nil {
		http.Error(w, "Error al obtener proveedores", http.StatusInternalServerError)
		return
	}
	data["proveedores"] = proveedores

	tpl := template.Must(template.ParseFiles(
		"templates/principal/articulosProveedor.html",
		menuOpciones,
		layoutBase,
	))
	_ = tpl.ExecuteTemplate(w, "layout", data)
}

func RegistroArticulo(w http.ResponseWriter, r *http.Request) {
	mensaje := ""

	if len(r.FormValue("nombreArticulo")) == 0 {
		mensaje += " El campo Nombre no puede estar vacío."
	}
	if len(r.FormValue("descripcion")) == 0 {
		mensaje += " El campo descripcion no puede estar vacío."
	}
	if len(r.FormValue("tipo")) == 0 {
		mensaje += " El campo tipo no puede estar vacío."
	}
	if len(r.FormValue("estado")) == 0 {
		mensaje += " El campo estado no puede estar vacío."
	}

	if mensaje != "" {
		utilidades.MensajesFlash(w, r, "danger", mensaje)
		http.Redirect(w, r, "/registrouser", http.StatusSeeOther)
		return
	}

	conectar.Conectar()
	sql := "INSERT INTO articulos (nombre, descripcion, tipo) VALUES (?, ?, ?)"

	_, err := conectar.Db.Exec(sql,
		r.FormValue("nombreArticulo"),
		r.FormValue("descripcion"),
		r.FormValue("tipo"),
	)

	if err != nil {
		fmt.Println("ERROR AL REGISTRAR ARTICULO: " + err.Error())
		utilidades.MensajesFlash(w, r, "danger", "Error al Registrar Articulo: "+err.Error())
		http.Redirect(w, r, "/Ecoplanet/articulos", http.StatusSeeOther)
		return
	}

	utilidades.MensajesFlash(w, r, "success", " Articulo registrado Correctamente.")
	http.Redirect(w, r, "/Ecoplanet/articulos", http.StatusSeeOther)
}

func UpdataProductoProveedor(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	type ActualizacionProducto struct {
		ID     string  `json:"id"`
		Codigo string  `json:"codigo"`
		Alias  string  `json:"alias"`
		Unidad string  `json:"unidad"`
		Precio float64 `json:"precio"`
	}

	var prod ActualizacionProducto

	err := json.NewDecoder(r.Body).Decode(&prod)

	if err != nil {
		http.Error(w, "Error al leer JSON: "+err.Error(), http.StatusBadRequest)
		return
	}

	usuarioID, _ := utilidades.RetornarLogin(r)

	query := `
		UPDATE productos_sucursal
		SET
			codigoProveedor = ?,
			aliasArticulo = ?,
			unidadMedida = ?,
			precio = ?,
			modificado_por = ?,
			fecha_modificacion = NOW()
		WHERE id = ?
	`

	stmt, err := conectar.Db.Prepare(query)

	if err != nil {
		http.Error(w, "Error preparando query: "+err.Error(), http.StatusInternalServerError)
		return
	}

	defer stmt.Close()

	_, err = stmt.Exec(
		prod.Codigo,
		prod.Alias,
		prod.Unidad,
		prod.Precio,
		usuarioID,
		prod.ID,
	)

	if err != nil {
		http.Error(w, "Error actualizando producto: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Producto actualizado correctamente",
	})
}
func DeleteProductoProveedor(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		ID int `json:"id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Error al leer JSON: "+err.Error(), http.StatusBadRequest)
		return
	}

	if req.ID == 0 {
		http.Error(w, "ID no válido", http.StatusBadRequest)
		return
	}

	stmt, err := conectar.Db.Prepare(`
		DELETE FROM productos_sucursal
		WHERE id = ?
	`)

	if err != nil {
		http.Error(w, "Error preparando consulta: "+err.Error(), http.StatusInternalServerError)
		return
	}

	defer stmt.Close()

	res, err := stmt.Exec(req.ID)

	if err != nil {
		http.Error(w, "Error al ejecutar eliminación: "+err.Error(), http.StatusInternalServerError)
		return
	}

	rowsAffected, err := res.RowsAffected()

	if err != nil {
		http.Error(w, "Error obteniendo resultado: "+err.Error(), http.StatusInternalServerError)
		return
	}

	if rowsAffected == 0 {
		http.Error(w, "No se encontró el producto para eliminar", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Producto eliminado correctamente",
	})
}

func AsignarrticulosProveedor(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	defer r.Body.Close()

	type ProductoAsignado struct {
		Idproducto    string `json:"idproducto"`
		IdSucursal    string `json:"idSucursal"`
		AliasArticulo string `json:"aliasProducto"`
	}

	var productos []ProductoAsignado

	err := json.NewDecoder(r.Body).Decode(&productos)

	if err != nil {
		http.Error(w, "Error al decodificar JSON: "+err.Error(), http.StatusBadRequest)
		return
	}

	if len(productos) == 0 {
		http.Error(w, "No se enviaron productos para asignar", http.StatusBadRequest)
		return
	}

	// USUARIO LOGUEADO
	usuarioID, _ := utilidades.RetornarLogin(r)

	tx, err := conectar.Db.Begin()

	if err != nil {
		http.Error(w, "Error al iniciar transacción: "+err.Error(), http.StatusInternalServerError)
		return
	}

	stmt, err := tx.Prepare(`
		INSERT INTO productos_sucursal
		(
			idproducto,
			idSucursal,
			codigoProveedor,
			aliasArticulo,
			unidadMedida,
			precio,
			activo,
			creado_por
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`)

	if err != nil {

		tx.Rollback()

		http.Error(w, "Error al preparar consulta: "+err.Error(), http.StatusInternalServerError)
		return
	}

	defer stmt.Close()

	for _, p := range productos {

		_, err = stmt.Exec(
			p.Idproducto,
			p.IdSucursal,
			nil,
			p.AliasArticulo,
			"KILOGRAMO",
			0,
			1,
			usuarioID,
		)

		if err != nil {

			tx.Rollback()

			http.Error(w, "Error al insertar producto: "+err.Error(), http.StatusInternalServerError)
			return
		}
	}

	err = tx.Commit()

	if err != nil {
		http.Error(w, "Error al confirmar transacción: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Productos asignados correctamente",
	})
}
func ObtenerProductosAsignados(w http.ResponseWriter, r *http.Request) {

	sucursalID := r.URL.Query().Get("idSucursal")

	if sucursalID == "" {
		http.Error(w, "ID de sucursal requerido", http.StatusBadRequest)
		return
	}

	query := `
		SELECT 
			ps.id,
			IFNULL(ps.codigoProveedor, ''),
			mg.nombre,
			IFNULL(ps.aliasArticulo, ''),
			ps.unidadMedida,
			ps.precio
		FROM productos_sucursal ps
		INNER JOIN materiales_generales mg
			ON ps.idproducto = mg.id
		WHERE ps.idSucursal = ?
		AND ps.activo = 1
		ORDER BY mg.nombre
	`

	rows, err := conectar.Db.Query(query, sucursalID)

	if err != nil {

		fmt.Println("ERROR CONSULTA:", err)

		http.Error(w, "Error al consultar productos asignados", http.StatusInternalServerError)
		return
	}

	defer rows.Close()

	type ProductoAsignado struct {
		Id     string  `json:"id"`
		Codigo string  `json:"codigo"`
		Nombre string  `json:"nombre"`
		Alias  string  `json:"alias"`
		Unidad string  `json:"unidad"`
		Precio float64 `json:"precio"`
	}

	var productos []ProductoAsignado

	for rows.Next() {

		var p ProductoAsignado

		err := rows.Scan(
			&p.Id,
			&p.Codigo,
			&p.Nombre,
			&p.Alias,
			&p.Unidad,
			&p.Precio,
		)

		if err != nil {

			fmt.Println("ERROR SCAN:", err)
			continue
		}

		productos = append(productos, p)
	}

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(productos)
}

func CargaArticulos(w http.ResponseWriter, r *http.Request) {

	query := `
		SELECT
			id,
			nombre,
			clasificacion_id
		FROM materiales_generales
		WHERE activo = 1
		ORDER BY nombre
	`

	rows, err := conectar.Db.Query(query)

	if err != nil {

		fmt.Println("error query:", err)

		http.Error(w, "Error al obtener artículos", 500)
		return

	}

	defer rows.Close()

	type Articulo struct {
		ID     int    `json:"id"`
		Nombre string `json:"nombre"`
		Tipo   string `json:"Tipo"`
	}

	var articulos []Articulo

	for rows.Next() {

		var a Articulo

		err := rows.Scan(
			&a.ID,
			&a.Nombre,
			&a.Tipo,
		)

		if err != nil {

			fmt.Println("ERROR SCAN:", err)

			continue
		}

		articulos = append(articulos, a)

	}

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(articulos)
}

// COMPRAS EN PROGRAMACION CARGA
func NuevaCompra(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {

		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	err := r.ParseForm()

	if err != nil {

		http.Error(w, "Error procesando formulario", http.StatusBadRequest)
		return
	}

	usuarioID, _ := utilidades.RetornarLogin(r)

	idRuta := r.FormValue("idruta")
	idProducto := r.FormValue("idproducto")

	precio, _ := strconv.ParseFloat(r.FormValue("precio"), 64)
	cantidad, _ := strconv.ParseFloat(r.FormValue("CantidadUnidades"), 64)

	pesoVacio, _ := strconv.ParseFloat(r.FormValue("PesoVacio"), 64)
	pesoBruto, _ := strconv.ParseFloat(r.FormValue("PesoBruto"), 64)
	pesoNeto, _ := strconv.ParseFloat(r.FormValue("pesoNeto"), 64)

	tipoCambio, _ := strconv.ParseFloat(r.FormValue("TipoCambio"), 64)

	query := `
		INSERT INTO detalle_compra_ruta
		(
			idruta,
			idproducto_sucursal,
			ordenCompra,
			noIngreso,
			cantidadUnidades,
			paseSalida,
			noMarchamo,
			noBascula,
			pesoVacio,
			pesoBruto,
			pesoNeto,
			tipoCambio,
			motivoDescuento,
			precio,
			activo,
			creado_por
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	_, err = conectar.Db.Exec(
		query,

		idRuta,
		idProducto,

		r.FormValue("OrdenCompra"),
		r.FormValue("NoIngreso"),

		cantidad,

		r.FormValue("paseSalida"),
		r.FormValue("NoMarchamo"),
		r.FormValue("NoBascula"),

		pesoVacio,
		pesoBruto,
		pesoNeto,

		tipoCambio,

		r.FormValue("motivoDescuento"),

		precio,

		1,
		usuarioID,
	)

	if err != nil {

		fmt.Println("ERROR NUEVA COMPRA:", err)

		http.Error(w, "Error guardando compra", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Compra registrada correctamente",
	})
}

func CompraDetalle(w http.ResponseWriter, r *http.Request) {

	plan := r.URL.Query().Get("plan")

	if plan == "" {

		http.Error(w, "Plan requerido", http.StatusBadRequest)
		return
	}

	query := `
		SELECT
			dcr.id,

			IFNULL(ps.codigoProveedor, '') AS codigo,

			CASE
				WHEN ps.aliasArticulo IS NOT NULL
				AND ps.aliasArticulo <> ''
				THEN ps.aliasArticulo
				ELSE mg.nombre
			END AS articulo,

			dcr.ordenCompra,
			dcr.paseSalida,
			dcr.noMarchamo,
			dcr.noBascula,

			dcr.pesoNeto,

			dcr.precio,

			(dcr.pesoNeto * dcr.precio) AS total

		FROM detalle_compra_ruta dcr

		INNER JOIN productos_sucursal ps
			ON dcr.idproducto_sucursal = ps.id

		INNER JOIN materiales_generales mg
			ON ps.idproducto = mg.id

		WHERE dcr.idruta = ?
		AND dcr.activo = 1

		ORDER BY dcr.id DESC
	`

	rows, err := conectar.Db.Query(query, plan)

	if err != nil {

		fmt.Println("ERROR CONSULTA DETALLE:", err)

		http.Error(w, "Error obteniendo detalle", http.StatusInternalServerError)
		return
	}

	defer rows.Close()

	type Detalle struct {
		ID       int     `json:"id"`
		Codigo   string  `json:"codigo"`
		Articulo string  `json:"articulo"`
		Orden    string  `json:"orden"`
		Pase     string  `json:"pase"`
		Marchamo string  `json:"marchamo"`
		Bascula  string  `json:"bascula"`
		PesoNeto float64 `json:"cantidad"`
		Precio   float64 `json:"precio"`
		Total    float64 `json:"total"`
	}

	var items []Detalle

	for rows.Next() {

		var d Detalle

		err := rows.Scan(
			&d.ID,
			&d.Codigo,
			&d.Articulo,
			&d.Orden,
			&d.Pase,
			&d.Marchamo,
			&d.Bascula,
			&d.PesoNeto,
			&d.Precio,
			&d.Total,
		)

		if err != nil {

			fmt.Println("ERROR SCAN:", err)
			continue
		}

		items = append(items, d)
	}

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(map[string]interface{}{
		"items": items,
	})
}

func EliminarDetalleCompra(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	responder := func(status int, success bool, mensaje string) {
		w.WriteHeader(status)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": success,
			"message": mensaje,
		})
	}

	if r.Method != http.MethodPost {
		responder(http.StatusMethodNotAllowed, false, "Método no permitido")
		return
	}

	var req struct {
		ID       int    `json:"id"`
		Usuario  string `json:"usuario"`
		Password string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		responder(http.StatusBadRequest, false, "Error leyendo los datos")
		return
	}

	if req.ID <= 0 {
		responder(http.StatusBadRequest, false, "ID inválido")
		return
	}

	if strings.TrimSpace(req.Usuario) == "" || req.Password == "" {
		responder(http.StatusUnauthorized, false, "Debes ingresar las credenciales de autorización")
		return
	}

	// Validar las credenciales y los permisos antes de eliminar.
	// Sustituye esta llamada por la firma exacta de tu AutorizarValidacion.
	if !ValidarAutorizacion(
		req.Usuario,
		req.Password,
		"/Ecoplanet/programacionCarga",
	) {
		responder(http.StatusForbidden, false, "No tienes autorización para eliminar esta compra")
		return
	}

	result, err := conectar.Db.Exec(`
		DELETE FROM detalle_compra_ruta
		WHERE id = ?
	`, req.ID)

	if err != nil {
		fmt.Println("ERROR DELETE:", err)
		responder(http.StatusInternalServerError, false, "Error al eliminar el detalle de compra")
		return
	}

	rows, err := result.RowsAffected()
	if err != nil {
		responder(http.StatusInternalServerError, false, "No se pudo verificar la eliminación")
		return
	}

	if rows == 0 {
		responder(http.StatusNotFound, false, "No se encontró el registro")
		return
	}

	responder(http.StatusOK, true, "Detalle de compra eliminado correctamente")
}

func CompraDetalleById(w http.ResponseWriter, r *http.Request) {

	id := r.URL.Query().Get("id")

	if id == "" {

		http.Error(w, "ID requerido", http.StatusBadRequest)
		return
	}

	query := `
		SELECT

			dcr.id,
			dcr.idproducto_sucursal,

			CASE
				WHEN ps.aliasArticulo IS NOT NULL
				AND ps.aliasArticulo <> ''
				THEN ps.aliasArticulo
				ELSE mg.nombre
			END AS articulo,

			ps.unidadMedida,

			dcr.precio,
			dcr.ordenCompra,
			dcr.noIngreso,
			dcr.cantidadUnidades,
			dcr.paseSalida,
			dcr.noMarchamo,
			dcr.noBascula,
			dcr.pesoVacio,
			dcr.pesoBruto,
			dcr.pesoNeto,
			dcr.tipoCambio,
			dcr.motivoDescuento

		FROM detalle_compra_ruta dcr

		INNER JOIN productos_sucursal ps
			ON dcr.idproducto_sucursal = ps.id

		INNER JOIN materiales_generales mg
			ON ps.idproducto = mg.id

		WHERE dcr.id = ?
		LIMIT 1
	`

	type Detalle struct {
		ID              int     `json:"id"`
		ProductoID      int     `json:"producto_id"`
		Articulo        string  `json:"articulo"`
		Unidad          string  `json:"unidad"`
		Precio          float64 `json:"precio"`
		Orden           string  `json:"orden"`
		Ingreso         string  `json:"ingreso"`
		Cantidad        float64 `json:"cantidad"`
		Pase            string  `json:"pase"`
		Marchamo        string  `json:"marchamo"`
		Bascula         string  `json:"bascula"`
		PesoVacio       float64 `json:"peso_vacio"`
		PesoBruto       float64 `json:"peso_bruto"`
		PesoNeto        float64 `json:"peso_neto"`
		TipoCambio      float64 `json:"tipo_cambio"`
		MotivoDescuento string  `json:"motivo_descuento"`
	}

	var d Detalle

	err := conectar.Db.QueryRow(query, id).Scan(
		&d.ID,
		&d.ProductoID,
		&d.Articulo,
		&d.Unidad,
		&d.Precio,
		&d.Orden,
		&d.Ingreso,
		&d.Cantidad,
		&d.Pase,
		&d.Marchamo,
		&d.Bascula,
		&d.PesoVacio,
		&d.PesoBruto,
		&d.PesoNeto,
		&d.TipoCambio,
		&d.MotivoDescuento,
	)

	if err != nil {

		fmt.Println("ERROR DETALLE BY ID:", err)

		http.Error(w, "Registro no encontrado", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(d)
}

func ActualizarCompraDetalle(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {

		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	err := r.ParseForm()

	if err != nil {

		http.Error(w, "Error procesando formulario", http.StatusBadRequest)
		return
	}

	id := r.FormValue("id")

	if id == "" {

		http.Error(w, "ID requerido", http.StatusBadRequest)
		return
	}

	precio, _ := strconv.ParseFloat(r.FormValue("precio"), 64)
	cantidad, _ := strconv.ParseFloat(r.FormValue("CantidadUnidades"), 64)

	pesoVacio, _ := strconv.ParseFloat(r.FormValue("PesoVacio"), 64)
	pesoBruto, _ := strconv.ParseFloat(r.FormValue("PesoBruto"), 64)
	pesoNeto, _ := strconv.ParseFloat(r.FormValue("pesoNeto"), 64)

	tipoCambio, _ := strconv.ParseFloat(r.FormValue("TipoCambio"), 64)

	query := `
		UPDATE detalle_compra_ruta
		SET
			precio = ?,
			ordenCompra = ?,
			noIngreso = ?,
			cantidadUnidades = ?,
			paseSalida = ?,
			noMarchamo = ?,
			noBascula = ?,
			pesoVacio = ?,
			pesoBruto = ?,
			pesoNeto = ?,
			tipoCambio = ?,
			motivoDescuento = ?
		WHERE id = ?
	`

	_, err = conectar.Db.Exec(
		query,

		precio,
		r.FormValue("OrdenCompra"),
		r.FormValue("NoIngreso"),
		cantidad,
		r.FormValue("paseSalida"),
		r.FormValue("NoMarchamo"),
		r.FormValue("NoBascula"),
		pesoVacio,
		pesoBruto,
		pesoNeto,
		tipoCambio,
		r.FormValue("motivoDescuento"),

		id,
	)

	if err != nil {

		fmt.Println("ERROR UPDATE:", err)

		http.Error(w, "Error actualizando", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
	})
}

func CerrarCompra(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {

		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	type Request struct {
		IDRuta int `json:"idruta"`
	}

	var req Request

	err := json.NewDecoder(r.Body).Decode(&req)

	if err != nil {

		w.Header().Set("Content-Type", "application/json")

		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"message": "Error leyendo datos",
		})

		return
		return
	}

	if req.IDRuta == 0 {

		http.Error(w, "Ruta inválida", http.StatusBadRequest)
		return
	}

	// VALIDAR QUE EXISTA AL MENOS UN DETALLE

	var total int

	err = conectar.Db.QueryRow(`
		SELECT COUNT(*)
		FROM detalle_compra_ruta
		WHERE idruta = ?
	`, req.IDRuta).Scan(&total)

	if err != nil {

		http.Error(w, "Error validando detalle", http.StatusInternalServerError)
		return
	}

	if total == 0 {

		http.Error(w, "La compra no tiene artículos", http.StatusBadRequest)
		return
	}

	// ACTUALIZAR ESTADO

	_, err = conectar.Db.Exec(`
		UPDATE ruta
		SET estado_compra = 'DESHABILITADO'
		WHERE idruta = ?
	`, req.IDRuta)

	if err != nil {

		http.Error(w, "Error cerrando compra", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Compra guardada correctamente",
	})
}

// ESTO PARA CLIENTES ECOPLANET
func CreateClientes(w http.ResponseWriter, r *http.Request) {

	tpl := template.Must(template.ParseFiles(
		"templates/principal/clientes.html",
		menuOpciones,
		layoutBase,
	))

	data, err := datosBase(w, r)
	if err != nil {
		return
	}

	rows, err := conectar.Db.Query(`
		SELECT id, nombre, estado
		FROM clientes
		ORDER BY nombre ASC
	`)
	if err != nil {
		fmt.Println("ERROR QUERY:", err)
	}
	defer rows.Close()

	type Cliente struct {
		Id     int
		Nombre string
		Estado string
	}

	var lista []Cliente

	for rows.Next() {
		var c Cliente

		err := rows.Scan(
			&c.Id,
			&c.Nombre,
			&c.Estado,
		)

		if err != nil {
			fmt.Println("ERROR SCAN:", err)
			continue
		}

		lista = append(lista, c)
	}

	data["clientes"] = lista

	css, mensaje := utilidades.RetornarMensajeFlash(w, r)
	data["flash_css"] = css
	data["flash_mensaje"] = mensaje

	err = tpl.ExecuteTemplate(w, "layout", data)
	if err != nil {
		fmt.Println("ERROR TEMPLATE:", err)
	}
}

func CrearCliente(w http.ResponseWriter, r *http.Request) {

	if r.Method != "POST" {
		http.Redirect(w, r, "/Ecoplanet/Clientes", http.StatusSeeOther)
		return
	}

	nombre := r.FormValue("nombre")

	if nombre == "" {
		utilidades.MensajesFlash(w, r, "danger", "Ingrese nombre del cliente")
		http.Redirect(w, r, "/Ecoplanet/Clientes", http.StatusSeeOther)
		return
	}

	_, err := conectar.Db.Exec(`
		INSERT INTO clientes (nombre, estado)
		VALUES (?, 'activo')
	`, nombre)

	if err != nil {
		fmt.Println("ERROR INSERT:", err)

		utilidades.MensajesFlash(
			w,
			r,
			"danger",
			"Error al crear cliente",
		)

	} else {

		utilidades.MensajesFlash(
			w,
			r,
			"success",
			"Cliente creado correctamente",
		)
	}

	http.Redirect(w, r, "/Ecoplanet/Clientes", http.StatusSeeOther)
}

func EditarClientes(w http.ResponseWriter, r *http.Request) {

	if r.Method != "POST" {
		http.Redirect(w, r, "/Ecoplanet/Clientes", http.StatusSeeOther)
		return
	}

	id := r.FormValue("id")
	nombre := r.FormValue("nombre")
	estado := r.FormValue("estado")

	if id == "" || nombre == "" || estado == "" {

		utilidades.MensajesFlash(
			w,
			r,
			"danger",
			"Datos incompletos",
		)

		http.Redirect(w, r, "/Ecoplanet/Clientes", http.StatusSeeOther)
		return
	}

	_, err := conectar.Db.Exec(`
		UPDATE clientes
		SET nombre = ?, estado = ?
		WHERE id = ?
	`, nombre, estado, id)

	if err != nil {

		fmt.Println("ERROR UPDATE:", err)

		utilidades.MensajesFlash(
			w,
			r,
			"danger",
			"Error al actualizar cliente",
		)

	} else {

		utilidades.MensajesFlash(
			w,
			r,
			"success",
			"Cliente actualizado correctamente",
		)
	}

	http.Redirect(w, r, "/Ecoplanet/Clientes", http.StatusSeeOther)
}

func ListarSucursalesClientes(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")

	rows, err := conectar.Db.Query(`
	SELECT 
		idSucursal,
		nombreSucursal,
		direccionFiscal,
		direccionCarga
	FROM sucursalesclientes
	WHERE idCliente = ?
	`, id)

	if err != nil {
		http.Error(w, "Error al consultar", http.StatusInternalServerError)
		return
	}

	type Sucursal struct {
		ID              string `json:"id"`
		Nombre          string `json:"nombre"`
		DireccionFiscal string `json:"direccionFiscal"`
		DireccionCarga  string `json:"direccionCarga"`
	}

	var lista []Sucursal

	for rows.Next() {

		var s Sucursal

		rows.Scan(
			&s.ID,
			&s.Nombre,
			&s.DireccionFiscal,
			&s.DireccionCarga,
		)

		lista = append(lista, s)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(lista)
}

func CrearSucursalCliente(w http.ResponseWriter, r *http.Request) {

	if r.Method != "POST" {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	_, err := conectar.Db.Exec(`
		INSERT INTO sucursalesclientes (
			idCliente,
			nombreSucursal,
			direccionCarga,
			direccionFiscal,
			correo,
			telefono,
			nombreContacto,
			diasCredito,
			nombreBanco,
			numeroCuenta,
			nit
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`,
		r.FormValue("idCliente"),
		r.FormValue("sucursal"),
		r.FormValue("direccionCarga"),
		r.FormValue("direccionFiscal"),
		r.FormValue("correo"),
		r.FormValue("telefono"),
		r.FormValue("contacto"),
		r.FormValue("diasCredito"),
		r.FormValue("banco"),
		r.FormValue("cuenta"),
		r.FormValue("nit"),
	)

	if err != nil {
		fmt.Println("ERROR INSERT:", err)
		http.Error(w, "Error al crear sucursal", http.StatusInternalServerError)
		return
	}

	w.Write([]byte("OK"))
}

func ObtenerSucursalCliente(w http.ResponseWriter, r *http.Request) {

	if r.Method != "POST" {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	idSucursal := r.FormValue("idSucursal")

	row := conectar.Db.QueryRow(`
		SELECT 
			idSucursal,
			idCliente,
			nombreSucursal,
			direccionCarga,
			direccionFiscal,
			correo,
			telefono,
			nombreContacto,
			diasCredito,
			nombreBanco,
			numeroCuenta,
			nit
		FROM sucursalesclientes
		WHERE idSucursal = ?
	`, idSucursal)

	var s struct {
		ID              string
		IDCliente       string
		Nombre          string
		DireccionCarga  string
		DireccionFiscal string
		Correo          string
		Telefono        string
		Contacto        string
		DiasCredito     string
		Banco           string
		Cuenta          string
		Nit             string
	}

	err := row.Scan(
		&s.ID,
		&s.IDCliente,
		&s.Nombre,
		&s.DireccionCarga,
		&s.DireccionFiscal,
		&s.Correo,
		&s.Telefono,
		&s.Contacto,
		&s.DiasCredito,
		&s.Banco,
		&s.Cuenta,
		&s.Nit,
	)

	if err != nil {
		http.Error(w, "No se encontró la sucursal", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(s)
}

func EditarSucursalCliente(w http.ResponseWriter, r *http.Request) {

	if r.Method != "POST" {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	id := r.FormValue("idSucursal")

	_, err := conectar.Db.Exec(`
		UPDATE sucursalesclientes SET
			nombreSucursal = ?,
			direccionCarga = ?,
			direccionFiscal = ?,
			correo = ?,
			telefono = ?,
			nombreContacto = ?,
			diasCredito = ?,
			nombreBanco = ?,
			numeroCuenta = ?,
			nit = ?
		WHERE idSucursal = ?
	`,
		r.FormValue("sucursal"),
		r.FormValue("direccionCarga"),
		r.FormValue("direccionFiscal"),
		r.FormValue("correo"),
		r.FormValue("telefono"),
		r.FormValue("contacto"),
		r.FormValue("diasCredito"),
		r.FormValue("banco"),
		r.FormValue("cuenta"),
		r.FormValue("nit"),
		id,
	)

	if err != nil {
		fmt.Println("ERROR UPDATE:", err)
		http.Error(w, "Error al actualizar sucursal", http.StatusInternalServerError)
		return
	}

	w.Write([]byte("OK"))
}

func ArticulosClientes(w http.ResponseWriter, r *http.Request) {

	// DATOS BASE
	data, err := datosBase(w, r)

	if err != nil {
		return
	}

	// CARGAR CLIENTES
	rows, err := conectar.Db.Query(`
			SELECT id, nombre
			FROM clientes
			WHERE estado = 'activo'
			ORDER BY nombre ASC
		`)

	if err != nil {
		http.Error(w, "Error al obtener clientes", http.StatusInternalServerError)
		return
	}

	defer rows.Close()

	type Cliente struct {
		Id     int
		Nombre string
	}

	var clientes []Cliente

	for rows.Next() {

		var c Cliente

		rows.Scan(
			&c.Id,
			&c.Nombre,
		)

		clientes = append(clientes, c)
	}

	data["clientes"] = clientes

	tpl := template.Must(template.ParseFiles(
		"templates/principal/articulosClientes.html",
		menuOpciones,
		layoutBase,
	))

	_ = tpl.ExecuteTemplate(w, "layout", data)
}

func AsignarArticulosCliente(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	defer r.Body.Close()

	type ProductoAsignado struct {
		Idproducto    string `json:"idproducto"`
		IdCliente     string `json:"idCliente"`
		IdSucursal    string `json:"idSucursal"`
		AliasArticulo string `json:"aliasProducto"`
	}

	var productos []ProductoAsignado

	err := json.NewDecoder(r.Body).Decode(&productos)

	if err != nil {
		http.Error(w, "Error al decodificar JSON: "+err.Error(), http.StatusBadRequest)
		return
	}

	if len(productos) == 0 {
		http.Error(w, "No se enviaron productos", http.StatusBadRequest)
		return
	}

	usuarioID, _ := utilidades.RetornarLogin(r)

	tx, err := conectar.Db.Begin()

	if err != nil {
		http.Error(w, "Error al iniciar transacción", http.StatusInternalServerError)
		return
	}

	stmt, err := tx.Prepare(`
			INSERT INTO productos_clientes
			(
				idproducto,
				idCliente,
				idSucursal,
				codigoCliente,
				aliasArticulo,
				unidadMedida,
				precio,
				activo,
				creado_por
			)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		`)

	if err != nil {

		tx.Rollback()

		http.Error(w, "Error prepare", http.StatusInternalServerError)
		return
	}

	defer stmt.Close()

	for _, p := range productos {

		_, err = stmt.Exec(
			p.Idproducto,
			p.IdCliente,
			p.IdSucursal,
			nil,
			p.AliasArticulo,
			"KILOGRAMO",
			0,
			1,
			usuarioID,
		)

		if err != nil {

			tx.Rollback()

			http.Error(w, "Error insert", http.StatusInternalServerError)
			return
		}
	}

	err = tx.Commit()

	if err != nil {
		http.Error(w, "Error commit", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Productos asignados correctamente",
	})
}

func ObtenerProductosAsignadosCliente(w http.ResponseWriter, r *http.Request) {

	sucursalID := r.URL.Query().Get("idSucursal")

	if sucursalID == "" {
		http.Error(w, "Sucursal requerida", http.StatusBadRequest)
		return
	}

	query := `
			SELECT 
				pc.id,
				IFNULL(pc.codigoCliente, ''),
				mg.nombre,
				IFNULL(pc.aliasArticulo, ''),
				pc.unidadMedida,
				pc.precio
			FROM productos_clientes pc
			INNER JOIN materiales_generales mg
				ON pc.idproducto = mg.id
			WHERE pc.idSucursal = ?
			AND pc.activo = 1
			ORDER BY mg.nombre
		`

	rows, err := conectar.Db.Query(query, sucursalID)

	if err != nil {
		http.Error(w, "Error consulta", http.StatusInternalServerError)
		return
	}

	defer rows.Close()

	type Producto struct {
		Id     string  `json:"id"`
		Codigo string  `json:"codigo"`
		Nombre string  `json:"nombre"`
		Alias  string  `json:"alias"`
		Unidad string  `json:"unidad"`
		Precio float64 `json:"precio"`
	}

	var productos []Producto

	for rows.Next() {

		var p Producto

		rows.Scan(
			&p.Id,
			&p.Codigo,
			&p.Nombre,
			&p.Alias,
			&p.Unidad,
			&p.Precio,
		)

		productos = append(productos, p)
	}

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(productos)
}

func UpdateProductoCliente(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	type ActualizacionProducto struct {
		ID     string  `json:"id"`
		Codigo string  `json:"codigo"`
		Alias  string  `json:"alias"`
		Unidad string  `json:"unidad"`
		Precio float64 `json:"precio"`
	}

	var prod ActualizacionProducto

	err := json.NewDecoder(r.Body).Decode(&prod)

	if err != nil {
		http.Error(w, "Error JSON", http.StatusBadRequest)
		return
	}

	usuarioID, _ := utilidades.RetornarLogin(r)

	query := `
			UPDATE productos_clientes
			SET
				codigoCliente = ?,
				aliasArticulo = ?,
				unidadMedida = ?,
				precio = ?,
				modificado_por = ?,
				fecha_modificacion = NOW()
			WHERE id = ?
		`

	stmt, err := conectar.Db.Prepare(query)

	if err != nil {
		http.Error(w, "Error prepare", http.StatusInternalServerError)
		return
	}

	defer stmt.Close()

	_, err = stmt.Exec(
		prod.Codigo,
		prod.Alias,
		prod.Unidad,
		prod.Precio,
		usuarioID,
		prod.ID,
	)

	if err != nil {
		http.Error(w, "Error update", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Producto actualizado correctamente",
	})
}

func DeleteProductoCliente(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		ID int `json:"id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Error JSON", http.StatusBadRequest)
		return
	}

	stmt, err := conectar.Db.Prepare(`
			DELETE FROM productos_clientes
			WHERE id = ?
		`)

	if err != nil {
		http.Error(w, "Error prepare", http.StatusInternalServerError)
		return
	}

	defer stmt.Close()

	_, err = stmt.Exec(req.ID)

	if err != nil {
		http.Error(w, "Error delete", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Producto eliminado correctamente",
	})
}

//ACA PAR DESPACHOS.
// ===============================
// ===============================
// DESPACHOS
// ===============================

func Despachos(w http.ResponseWriter, r *http.Request) {

	data, err := datosBase(w, r)

	if err != nil {
		return
	}

	// =========================
	// CLIENTES
	// =========================

	rowsClientes, err := conectar.Db.Query(`
		SELECT
			id,
			nombre
		FROM clientes
		WHERE estado = 'activo'
		ORDER BY nombre
	`)

	if err != nil {

		http.Error(w, "Error clientes", http.StatusInternalServerError)
		return
	}

	defer rowsClientes.Close()

	type Cliente struct {
		Id     int
		Nombre string
	}

	var clientes []Cliente

	for rowsClientes.Next() {

		var c Cliente

		rowsClientes.Scan(
			&c.Id,
			&c.Nombre,
		)

		clientes = append(clientes, c)
	}

	data["clientes"] = clientes

	// =========================
	// VEHICULOS
	// =========================

	rowsVehiculos, err := conectar.Db.Query(`
		SELECT
			idVehiculo,
			placa
		FROM vehiculos
		WHERE estado = 'activo'
		ORDER BY placa
	`)

	if err != nil {

		http.Error(w, "Error vehículos", http.StatusInternalServerError)
		return
	}

	defer rowsVehiculos.Close()

	type Vehiculo struct {
		Id    int
		Placa string
	}

	var vehiculos []Vehiculo

	for rowsVehiculos.Next() {

		var v Vehiculo

		rowsVehiculos.Scan(
			&v.Id,
			&v.Placa,
		)

		vehiculos = append(vehiculos, v)
	}

	data["vehiculos"] = vehiculos

	// =========================
	// PILOTOS
	// =========================

	rowsPilotos, err := conectar.Db.Query(`
		SELECT
			id,
			nombre
		FROM pilotos
		WHERE estado = 'activo'
		ORDER BY nombre
	`)

	if err != nil {

		http.Error(w, "Error pilotos", http.StatusInternalServerError)
		return
	}

	defer rowsPilotos.Close()

	type Piloto struct {
		Id     int
		Nombre string
	}

	var pilotos []Piloto

	for rowsPilotos.Next() {

		var p Piloto

		rowsPilotos.Scan(
			&p.Id,
			&p.Nombre,
		)

		pilotos = append(pilotos, p)
	}

	data["pilotos"] = pilotos

	// =========================
	// FILTROS FECHAS
	// =========================

	inicio := r.URL.Query().Get("inicio")
	fin := r.URL.Query().Get("fin")

	if inicio == "" || fin == "" {

		hoy := time.Now().Format("2006-01-02")

		inicio = hoy
		fin = hoy
	}

	data["fechaInicio"] = inicio
	data["fechaFin"] = fin

	// =========================
	// DESPACHOS
	// =========================

	rowsDespachos, err := conectar.Db.Query(`
		SELECT
			d.id,
			c.nombre,
			s.nombreSucursal,
			DATE_FORMAT(d.fecha, '%d/%m/%Y %H:%i'),
			u.nombreusuario,
			d.estado
		FROM despachos d

		INNER JOIN clientes c
			ON d.idCliente = c.id

		INNER JOIN sucursalesclientes s
			ON d.idSucursal = s.idSucursal

		INNER JOIN usuario u
			ON d.elaborado_por = u.idusuario

		WHERE DATE(d.fecha)
		BETWEEN ? AND ?

		ORDER BY d.id DESC
	`,
		inicio,
		fin,
	)

	if err != nil {

		fmt.Println(err)

		http.Error(w, "Error despachos", http.StatusInternalServerError)
		return
	}

	defer rowsDespachos.Close()

	type Despacho struct {
		Id       int
		Cliente  string
		Sucursal string
		Fecha    string
		Usuario  string
		Estado   string
	}

	var despachos []Despacho

	for rowsDespachos.Next() {

		var d Despacho

		rowsDespachos.Scan(
			&d.Id,
			&d.Cliente,
			&d.Sucursal,
			&d.Fecha,
			&d.Usuario,
			&d.Estado,
		)

		despachos = append(despachos, d)
	}

	data["despachos"] = despachos

	// =========================
	// TEMPLATE
	// =========================

	tpl := template.Must(template.ParseFiles(
		"templates/principal/despachos.html",
		menuOpciones,
		layoutBase,
	))

	err = tpl.ExecuteTemplate(w, "layout", data)

	if err != nil {

		fmt.Println("ERROR TEMPLATE:", err)

		http.Error(w, "Error template", http.StatusInternalServerError)
		return
	}
}
func ObtenerSucursalesCliente(w http.ResponseWriter, r *http.Request) {

	idCliente := r.URL.Query().Get("id")

	if idCliente == "" {

		http.Error(w, "Cliente requerido", http.StatusBadRequest)
		return
	}

	rows, err := conectar.Db.Query(`
		SELECT
			idSucursal,
			nombreSucursal
		FROM sucursalesclientes
		WHERE idCliente = ?
		ORDER BY nombreSucursal
	`, idCliente)

	if err != nil {

		fmt.Println(err)

		http.Error(w, "Error sucursales", http.StatusInternalServerError)
		return
	}

	defer rows.Close()

	type Sucursal struct {
		Id     int    `json:"id"`
		Nombre string `json:"nombre"`
	}

	var sucursales []Sucursal

	for rows.Next() {

		var s Sucursal

		rows.Scan(
			&s.Id,
			&s.Nombre,
		)

		sucursales = append(sucursales, s)
	}

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(sucursales)
}

func ObtenerClientes(w http.ResponseWriter, r *http.Request) {
	rows, err := conectar.Db.Query(`
		SELECT
			id,
			nombre
		FROM clientes
		ORDER BY nombre ASC
	`)

	fmt.Println(rows)

	if err != nil {
		http.Error(w, "Error al consultar clientes", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	type Cliente struct {
		ID     string `json:"id"`
		Nombre string `json:"nombre"`
	}

	var clientes []Cliente

	for rows.Next() {

		var c Cliente

		err := rows.Scan(
			&c.ID,
			&c.Nombre,
		)

		if err != nil {
			continue
		}

		clientes = append(clientes, c)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(clientes)
}

const (
	maxPDFSize = 20 << 20
	carpetaPDF = "documentos/programacion_carga"
)

// ============================================================
// RESPUESTA JSON
// ============================================================

func responderDocumentoJSON(w http.ResponseWriter, status int, mensaje string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)

	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": status >= 200 && status < 300,
		"message": mensaje,
	})
}

// ============================================================
// CARGAR PDF COMPRA
// ============================================================

func CargarPDFCompra(w http.ResponseWriter, r *http.Request) {
	guardarPDFRuta(w, r, "doc_compra", "compras")
}

// ============================================================
// CARGAR PDF VENTA
// ============================================================

func CargarPDFVenta(w http.ResponseWriter, r *http.Request) {
	guardarPDFRuta(w, r, "doc_venta", "ventas")
}

// ============================================================
// FUNCIÓN GENERAL PARA GUARDAR PDF
// ============================================================

func guardarPDFRuta(w http.ResponseWriter, r *http.Request, campoBD, tipo string) {

	if r.Method != http.MethodPost {
		responderDocumentoJSON(w, http.StatusMethodNotAllowed, "Método no permitido")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxPDFSize+(1<<20))

	if err := r.ParseMultipartForm(maxPDFSize); err != nil {
		responderDocumentoJSON(w, http.StatusBadRequest, "Archivo demasiado grande o formulario inválido")
		return
	}

	idRuta, err := strconv.Atoi(strings.TrimSpace(r.FormValue("plan")))
	if err != nil || idRuta <= 0 {
		responderDocumentoJSON(w, http.StatusBadRequest, "Número de ruta inválido")
		return
	}

	archivo, _, err := r.FormFile("file")
	if err != nil {
		responderDocumentoJSON(w, http.StatusBadRequest, "Debes seleccionar un archivo PDF")
		return
	}
	defer archivo.Close()

	contenido, err := io.ReadAll(io.LimitReader(archivo, maxPDFSize+1))
	if err != nil || len(contenido) == 0 {
		responderDocumentoJSON(w, http.StatusBadRequest, "No se pudo leer el archivo")
		return
	}

	if len(contenido) > maxPDFSize {
		responderDocumentoJSON(w, http.StatusBadRequest, "El PDF supera los 20 MB")
		return
	}

	if !bytes.HasPrefix(contenido, []byte("%PDF-")) {
		responderDocumentoJSON(w, http.StatusBadRequest, "El archivo no es un PDF válido")
		return
	}

	conectar.Conectar()

	// Obtener documento anterior.
	// COALESCE evita errores cuando el campo contiene NULL.

	var documentoAnterior string

	err = conectar.Db.QueryRow(
		"SELECT COALESCE("+campoBD+", '') FROM ruta WHERE idruta = ?",
		idRuta,
	).Scan(&documentoAnterior)

	if err != nil {
		fmt.Println("ERROR CONSULTANDO RUTA:", err)
		responderDocumentoJSON(w, http.StatusNotFound, "No existe la ruta indicada")
		return
	}

	// Crear directorio privado.

	directorio := filepath.Join(carpetaPDF, tipo)

	if err := os.MkdirAll(directorio, 0750); err != nil {
		fmt.Println("ERROR CREANDO CARPETA:", err)
		responderDocumentoJSON(w, http.StatusInternalServerError, "Error creando carpeta de documentos")
		return
	}

	// Nombre único del archivo.

	nombreArchivo := fmt.Sprintf(
		"ruta_%d_%d.pdf",
		idRuta,
		time.Now().UnixNano(),
	)

	rutaArchivo := filepath.Join(directorio, nombreArchivo)

	// Guardar archivo físicamente.

	if err := os.WriteFile(rutaArchivo, contenido, 0640); err != nil {
		fmt.Println("ERROR GUARDANDO PDF:", err)
		responderDocumentoJSON(w, http.StatusInternalServerError, "No se pudo guardar el PDF")
		return
	}

	// Guardar referencia en MySQL.

	rutaBD := filepath.ToSlash(rutaArchivo)

	_, err = conectar.Db.Exec(
		"UPDATE ruta SET "+campoBD+" = ? WHERE idruta = ?",
		rutaBD,
		idRuta,
	)

	if err != nil {
		os.Remove(rutaArchivo)

		fmt.Println("ERROR ACTUALIZANDO BD:", err)
		responderDocumentoJSON(w, http.StatusInternalServerError, "Error registrando el documento")
		return
	}

	// Eliminar documento anterior si existía.

	if documentoAnterior != "" {
		if err := eliminarArchivoPrivado(documentoAnterior); err != nil {
			fmt.Println("ERROR ELIMINANDO DOCUMENTO ANTERIOR:", err)
		}
	}

	responderDocumentoJSON(w, http.StatusOK, "PDF cargado correctamente")
}

// ============================================================
// DESCARGAR PDF COMPRA
// ============================================================

func DescargarPDFCompra(w http.ResponseWriter, r *http.Request) {
	descargarPDFRuta(w, r, "doc_compra", "compra")
}

// ============================================================
// DESCARGAR PDF VENTA
// ============================================================

func DescargarPDFVenta(w http.ResponseWriter, r *http.Request) {
	descargarPDFRuta(w, r, "doc_venta", "venta")
}

// ============================================================
// FUNCIÓN GENERAL PARA DESCARGAR PDF
// ============================================================

func descargarPDFRuta(w http.ResponseWriter, r *http.Request, campoBD, tipo string) {

	idRuta, err := strconv.Atoi(r.URL.Query().Get("idruta"))

	if err != nil || idRuta <= 0 {
		http.Error(w, "Ruta inválida", http.StatusBadRequest)
		return
	}

	conectar.Conectar()

	var rutaArchivo string

	// COALESCE permite manejar campos NULL.

	err = conectar.Db.QueryRow(
		"SELECT COALESCE("+campoBD+", '') FROM ruta WHERE idruta = ?",
		idRuta,
	).Scan(&rutaArchivo)

	if err != nil {
		fmt.Println("ERROR CONSULTANDO DOCUMENTO:", err)
		http.Error(w, "No se encontró la ruta", http.StatusNotFound)
		return
	}

	if rutaArchivo == "" {
		http.Error(w, "No hay documento cargado", http.StatusNotFound)
		return
	}

	rutaArchivo, err = validarRutaDocumento(rutaArchivo)

	if err != nil {
		fmt.Println("ERROR VALIDANDO RUTA:", err)
		http.Error(w, "Ruta de documento inválida", http.StatusForbidden)
		return
	}

	archivo, err := os.Open(rutaArchivo)

	if err != nil {
		http.Error(w, "No se encontró el archivo PDF", http.StatusNotFound)
		return
	}
	defer archivo.Close()

	info, err := archivo.Stat()

	if err != nil {
		http.Error(w, "Error leyendo documento", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/pdf")

	w.Header().Set(
		"Content-Disposition",
		fmt.Sprintf(`attachment; filename="%s_%d.pdf"`, tipo, idRuta),
	)

	w.Header().Set("X-Content-Type-Options", "nosniff")

	http.ServeContent(w, r, tipo+".pdf", info.ModTime(), archivo)
}

// ============================================================
// ELIMINAR PDF COMPRA
// ============================================================

func EliminarPDFCompra(w http.ResponseWriter, r *http.Request) {
	eliminarPDFRuta(w, r, "doc_compra")
}

// ============================================================
// ELIMINAR PDF VENTA
// ============================================================

func EliminarPDFVenta(w http.ResponseWriter, r *http.Request) {
	eliminarPDFRuta(w, r, "doc_venta")
}

// ============================================================
// FUNCIÓN GENERAL PARA ELIMINAR PDF
// ============================================================

func eliminarPDFRuta(w http.ResponseWriter, r *http.Request, campoBD string) {

	if r.Method != http.MethodPost {
		responderDocumentoJSON(w, http.StatusMethodNotAllowed, "Método no permitido")
		return
	}

	idRuta, err := strconv.Atoi(strings.TrimSpace(r.FormValue("idruta")))

	if err != nil || idRuta <= 0 {
		responderDocumentoJSON(w, http.StatusBadRequest, "Ruta inválida")
		return
	}

	conectar.Conectar()

	var rutaArchivo string

	// COALESCE evita errores cuando el documento es NULL.

	err = conectar.Db.QueryRow(
		"SELECT COALESCE("+campoBD+", '') FROM ruta WHERE idruta = ?",
		idRuta,
	).Scan(&rutaArchivo)

	if err != nil {
		fmt.Println("ERROR CONSULTANDO RUTA:", err)
		responderDocumentoJSON(w, http.StatusNotFound, "No existe la ruta indicada")
		return
	}

	if rutaArchivo == "" {
		responderDocumentoJSON(w, http.StatusNotFound, "No hay documento cargado")
		return
	}

	_, err = conectar.Db.Exec(
		"UPDATE ruta SET "+campoBD+" = NULL WHERE idruta = ?",
		idRuta,
	)

	if err != nil {
		fmt.Println("ERROR ELIMINANDO REFERENCIA:", err)
		responderDocumentoJSON(w, http.StatusInternalServerError, "No se pudo eliminar el documento")
		return
	}

	if err := eliminarArchivoPrivado(rutaArchivo); err != nil {
		fmt.Println("ERROR ELIMINANDO ARCHIVO:", err)
	}

	responderDocumentoJSON(w, http.StatusOK, "Documento eliminado correctamente")
}

// ============================================================
// VALIDAR RUTA PRIVADA
// ============================================================

func validarRutaDocumento(ruta string) (string, error) {

	base, err := filepath.Abs(carpetaPDF)

	if err != nil {
		return "", err
	}

	archivo, err := filepath.Abs(
		filepath.Clean(filepath.FromSlash(ruta)),
	)

	if err != nil {
		return "", err
	}

	relativa, err := filepath.Rel(base, archivo)

	if err != nil ||
		relativa == "." ||
		relativa == ".." ||
		strings.HasPrefix(relativa, ".."+string(os.PathSeparator)) {

		return "", fmt.Errorf("ruta fuera del directorio permitido")
	}

	return archivo, nil
}

// ============================================================
// ELIMINAR ARCHIVO FÍSICO
// ============================================================

func eliminarArchivoPrivado(ruta string) error {

	if ruta == "" {
		return nil
	}

	rutaValidada, err := validarRutaDocumento(ruta)

	if err != nil {
		return err
	}

	err = os.Remove(rutaValidada)

	if os.IsNotExist(err) {
		return nil
	}

	return err
}
