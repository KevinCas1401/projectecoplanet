package rutas

import (
	"Ecoplanet/conectar"
	"Ecoplanet/modelos"
	"Ecoplanet/utilidades"
	"database/sql"
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/sessions"
	"golang.org/x/crypto/bcrypt"
)

////*************TODO LO QUE TIENE QUE VER CON LA WEB************************

// ********************TODO LO QUE TIENE QUE VER CON EL SISTEMA**************************
// -------------------PRINCIPAL-------------------------
func Registro_Uusuario(response http.ResponseWriter, request *http.Request) {

	template := template.Must(template.ParseFiles(
		"templates/principal/registroUsuarios.html",
		"templates/principal/menuopciones.html",
		"templates/layout/fronted.html",
	))

	css_session, css_mensaje := utilidades.RetornarMensajeFlash(response, request)
	tamila_id_str, tamila_nombre := utilidades.RetornarLogin(request)

	// 🔥 convertir string → int
	tamila_id, err := strconv.Atoi(tamila_id_str)
	if err != nil {
		http.Error(response, "Sesión inválida", http.StatusUnauthorized)
		return
	}

	session, _ := utilidades.Store.Get(request, "session-name")
	empresaID := session.Values["empresa_id"]
	empresaNombre := session.Values["empresa_nombre"]

	// ✅ ahora sí correcto
	accesos, err := ObtenerAccesos(tamila_id)
	if err != nil {
		http.Error(response, "Error al obtener accesos", http.StatusInternalServerError)
		return
	}

	data := map[string]interface{}{
		"css":            css_session,
		"mensaje":        css_mensaje,
		"tamila_id":      tamila_id,
		"tamila_nombre":  tamila_nombre,
		"empresa_id":     empresaID,
		"empresa_nombre": empresaNombre,
		"accesos":        accesos,
	}

	template.ExecuteTemplate(response, "layout", data)
}

func Registro_Uusuario_Post(response http.ResponseWriter, request *http.Request) {
	fmt.Println("INGRESE ACA USUARIOS")
	mensaje := ""

	if len(request.FormValue("nombre")) == 0 {
		mensaje += " El campo Nombre no puede estar vacío."
	}

	if len(request.FormValue("usuario")) == 0 {
		mensaje += " El campo Usuario no puede estar vacío."
	}

	if len(request.FormValue("dpi")) == 0 {
		mensaje += " El campo DPI no puede estar vacío."
	}

	if len(request.FormValue("password")) == 0 {
		mensaje += " El campo Contraseña no puede estar vacío."
	}

	if mensaje != "" {
		utilidades.MensajesFlash(response, request, "danger", mensaje)
		http.Redirect(response, request, "/registrouser", http.StatusSeeOther)
		return
	}

	// 🔍 VALIDAR SI YA EXISTE
	var existe int
	err := conectar.Db.QueryRow(
		"SELECT COUNT(*) FROM usuario WHERE usuario = ?",
		request.FormValue("usuario"),
	).Scan(&existe)

	if err != nil {
		fmt.Println("ERROR VALIDANDO USUARIO:", err)
	}

	if existe > 0 {
		utilidades.MensajesFlash(response, request, "danger", "El usuario ya existe.")
		http.Redirect(response, request, "/Ecoplanet/registrouser", http.StatusSeeOther)
		return
	}

	sql := "INSERT INTO usuario (nombreusuario, dpi, idtipousuario, estado, usuario, password) VALUES (?, ?, ?, ?, ?, ?)"

	costo := 8
	bytes, _ := bcrypt.GenerateFromPassword([]byte(request.FormValue("password")), costo)

	_, err = conectar.Db.Exec(sql,
		request.FormValue("nombre"),
		request.FormValue("dpi"),
		1,
		1,
		request.FormValue("usuario"),
		string(bytes),
	)

	if err != nil {
		fmt.Println("ERROR AL REGISTRAR USUARIO: " + err.Error())
		utilidades.MensajesFlash(response, request, "danger", "Error al registrar el usuario: "+err.Error())
		http.Redirect(response, request, "/Ecoplanet/Usuariosecoplanet", http.StatusSeeOther)
		return
	}

	utilidades.MensajesFlash(response, request, "success", "Usuario creado correctamente.")
	http.Redirect(response, request, "/Ecoplanet/Usuariosecoplanet", http.StatusSeeOther)
}
func Seguridad_login_post(response http.ResponseWriter, request *http.Request) {

	// Evitar caché
	response.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
	response.Header().Set("Pragma", "no-cache")
	response.Header().Set("Expires", "0")

	fmt.Println("LLEGUÉ PARA INICIAR SESIÓN")

	sql := `
		SELECT idusuario, nombreusuario, idtipousuario, estado, password
		FROM usuario
		WHERE usuario = ?
	`

	datos, err := conectar.Db.Query(sql, request.FormValue("usuario"))
	if err != nil {
		fmt.Println("ERROR AL OBTENER LOS DATOS:", err)
		http.Redirect(response, request, "/Principal", http.StatusSeeOther)
		return
	}
	defer datos.Close()

	var dato modelos.Usuario

	if !datos.Next() {
		utilidades.MensajesFlash(response, request, "danger", "Las credenciales son inválidas.")
		http.Redirect(response, request, "/Principal", http.StatusSeeOther)
		return
	}

	err = datos.Scan(
		&dato.Id,
		&dato.Nombre,
		&dato.Idtipousuario,
		&dato.Estado,
		&dato.Password,
	)

	if err != nil {
		utilidades.MensajesFlash(response, request, "danger", "Las credenciales son inválidas.")
		http.Redirect(response, request, "/Principal", http.StatusSeeOther)
		return
	}

	// Validar contraseña
	err = bcrypt.CompareHashAndPassword(
		[]byte(dato.Password),
		[]byte(request.FormValue("password")),
	)

	if err != nil {
		utilidades.MensajesFlash(response, request, "danger", "Las credenciales son inválidas.")
		http.Redirect(response, request, "/Principal", http.StatusSeeOther)
		return
	}

	// ==========================
	// ELIMINAR SESIÓN ANTERIOR
	// ==========================

	session, _ := utilidades.Store.Get(request, "session-name")

	session.Options.MaxAge = -1

	if err := session.Save(request, response); err != nil {
		fmt.Println("Error eliminando sesión:", err)
	}

	// ==========================
	// CREAR NUEVA SESIÓN
	// ==========================

	session, _ = utilidades.Store.Get(request, "session-name")

	session.Values["tamila_id"] = dato.Id
	session.Values["tamila_nombre"] = dato.Nombre
	session.Values["ultima_actividad"] = time.Now().Unix()

	session.Options = &sessions.Options{
		Path:     "/",
		MaxAge:   0, // Muere al cerrar el navegador
		HttpOnly: true,
	}

	if err := session.Save(request, response); err != nil {
		http.Error(response, err.Error(), http.StatusInternalServerError)
		return
	}

	http.Redirect(response, request, "/home", http.StatusSeeOther)
}

func CambiarPassword(w http.ResponseWriter, r *http.Request) {

	session, _ := utilidades.Store.Get(r, "session-name")

	idUsuario := session.Values["tamila_id"]
	if idUsuario == nil {
		http.Redirect(w, r, "/Principal", http.StatusSeeOther)
		return
	}

	// datos del form
	actual := r.FormValue("actual")
	nueva := r.FormValue("nueva")
	confirmar := r.FormValue("confirmar")

	if nueva != confirmar {
		utilidades.MensajesFlash(w, r, "danger", "Las contraseñas no coinciden")
		http.Redirect(w, r, "/home", http.StatusSeeOther)
		return
	}

	// obtener password actual BD
	var passwordBD string

	sql := "SELECT password FROM usuario WHERE idusuario=?"
	err := conectar.Db.QueryRow(sql, idUsuario).Scan(&passwordBD)
	if err != nil {
		utilidades.MensajesFlash(w, r, "danger", "Error al validar contraseña")
		http.Redirect(w, r, "/home", http.StatusSeeOther)
		return
	}

	// validar password actual
	err = bcrypt.CompareHashAndPassword([]byte(passwordBD), []byte(actual))
	if err != nil {
		utilidades.MensajesFlash(w, r, "danger", "Contraseña actual incorrecta")
		http.Redirect(w, r, "/home", http.StatusSeeOther)
		return
	}

	// encriptar nueva password
	hash, err := bcrypt.GenerateFromPassword([]byte(nueva), bcrypt.DefaultCost)
	if err != nil {
		utilidades.MensajesFlash(w, r, "danger", "Error al generar contraseña")
		http.Redirect(w, r, "/home", http.StatusSeeOther)
		return
	}

	// actualizar
	sqlUpdate := "UPDATE usuario SET password=? WHERE idusuario=?"
	_, err = conectar.Db.Exec(sqlUpdate, string(hash), idUsuario)
	if err != nil {
		utilidades.MensajesFlash(w, r, "danger", "Error al actualizar contraseña")
		http.Redirect(w, r, "/home", http.StatusSeeOther)
		return
	}

	// destruir sesión
	session.Options.MaxAge = -1
	session.Save(r, w)

	// avisar
	utilidades.MensajesFlash(w, r, "success", "Contraseña actualizada. Inicie sesión nuevamente")

	// redirigir al login
	http.Redirect(w, r, "/Principal", http.StatusSeeOther)
}
func Seguridad_logout(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
	w.Header().Set("Pragma", "no-cache")
	w.Header().Set("Expires", "0")

	session, _ := utilidades.Store.Get(r, "session-name")
	session.Options.MaxAge = -1
	_ = session.Save(r, w)

	http.Redirect(w, r, "/Principal", http.StatusSeeOther)
}

// Valida usuario+password del modal y que tenga acceso admin/jefe (1,2)
// al mismo link (rutaBase) y empresa (empresaID) de la sesión.
func ValidarCredencialesYRolModal(usuario, pass string, empresaID int64, rutaBase string) (bool, error) {

	// 1) Traer hash y idusuario
	var idUsuario int64
	var hash string
	err := conectar.Db.QueryRow(`
        SELECT idusuario, password
        FROM usuario
        WHERE usuario = ? AND estado = 1
        LIMIT 1
    `, usuario).Scan(&idUsuario, &hash)
	if err == sql.ErrNoRows {
		return false, nil // usuario no existe o inactivo
	}
	if err != nil {
		return false, err
	}

	// 2) Verificar password (bcrypt)
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(pass)) != nil {
		return false, nil // password incorrecto
	}

	// 3) Verificar que tenga acceso al link con rol 1 ó 2 en la misma empresa
	var exists int
	err = conectar.Db.QueryRow(`
        SELECT 1
        FROM LinkUsuarioAccesos AS lua
        JOIN Links AS l ON l.idLinks = lua.idLink
        WHERE lua.idUsuario = ?
          AND lua.idEmpresa = ?
          AND l.idEmpresa   = ?
          AND LOWER(l.enlace) = LOWER(?)
          AND lua.idTipoAcceso IN (1,2)   -- admin(1) o jefe(2)
        LIMIT 1
    `, idUsuario, empresaID, empresaID, strings.TrimRight(strings.ToLower(rutaBase), "/")).Scan(&exists)
	if err == sql.ErrNoRows {
		return false, nil // no tiene el link o no tiene rol 1/2
	}
	if err != nil {
		return false, err
	}

	return true, nil
}

func ListarUsuarios(response http.ResponseWriter, request *http.Request) {
	response.Header().Set("Content-Type", "application/json")

	usuarios, err := ObtenerUsuarios()
	if err != nil {
		http.Error(response, "Error al obtener usuarios", http.StatusInternalServerError)
		return
	}

	//Opción 2 (opcional): Si quieres mapearlos a claves personalizadas:
	var lista []map[string]interface{}
	for _, u := range usuarios {
		lista = append(lista, map[string]interface{}{
			"id":     u.Id,
			"nombre": u.Nombre,
		})
	}
	json.NewEncoder(response).Encode(lista)
}

func ObtenerUsuarios() (modelos.Usuarios, error) {

	sql := "SELECT idusuario, nombreusuario FROM usuario"
	datos, err := conectar.Db.Query(sql)
	if err != nil {
		fmt.Println("ERROR AL OBTENER LOS DATOS:", err)
		return nil, err
	}
	defer datos.Close()

	var usuarios modelos.Usuarios

	for datos.Next() {
		var dato modelos.Usuario
		err := datos.Scan(&dato.Id, &dato.Nombre)
		if err != nil {
			fmt.Println("ERROR AL LEER UN DATO:", err)
			return nil, err
		}
		usuarios = append(usuarios, dato)
	}

	return usuarios, nil
}

func UsuarioTieneAccesoDirecto(idUsuario interface{}, idEmpresa interface{}, enlace string) bool {
	query := `
		SELECT 1 FROM LinkUsuarioAccesos lua
		JOIN Links l ON lua.idLink = l.idLinks
		WHERE lua.idUsuario = ? AND lua.idEmpresa = ? AND l.enlace = ?
		LIMIT 1;
	`

	var exists int
	err := conectar.Db.QueryRow(query, idUsuario, idEmpresa, enlace).Scan(&exists)
	if err != nil {
		return false // No tiene acceso
	}

	return true
}
func UsuarioTieneAcceso(idUsuario int, enlace string) bool {

	var existe int

	err := conectar.Db.QueryRow(`
		SELECT 1
		FROM linkUsuarioAccesos lua
		INNER JOIN Links l
			ON l.idLinks = lua.idLink
		WHERE lua.idUsuario = ?
		AND l.enlace = ?
		LIMIT 1
	`, idUsuario, enlace).Scan(&existe)

	if err != nil {
		fmt.Println("error query:", err)
		return false
	}

	return true
}

func UsuarioTieneTipoAcceso(idUsuario int, enlace string, tipo int) bool {

	var existe int

	err := conectar.Db.QueryRow(`
		SELECT COUNT(*)
		FROM linkUsuarioAccesos lua
		INNER JOIN Links l
			ON l.idLinks = lua.idLink
		WHERE lua.idUsuario = ?
		AND l.enlace = ?
		AND lua.idTipoAcceso = ?
	`, idUsuario, enlace, tipo).Scan(&existe)

	if err != nil {
		fmt.Println("Error:", err)
		return false
	}

	return existe > 0
}

//ESTO PARA EMPRESAS.

func LogoutEmpresa(w http.ResponseWriter, r *http.Request) {

	// Evitar caché
	w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate, max-age=0")
	w.Header().Set("Pragma", "no-cache")
	w.Header().Set("Expires", "0")

	session, _ := utilidades.Store.Get(r, "session-empresa")

	// Limpiar todos los datos de la sesión
	session.Values = make(map[interface{}]interface{})

	// Eliminar la cookie del navegador
	session.Options.MaxAge = -1

	if err := session.Save(r, w); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/Ecoplanet/Empresas", http.StatusSeeOther)
}

func ObtenerClasificacionesInternas() ([]modelos.ClasificacionInterna, error) {

	// 🔥 solo esto

	sql := `
	SELECT 
		ci.id,
		ci.nombre,
		ci.disposicion_final,
		ci.fecha_creacion,
		ci.activo,
		IFNULL(u.nombreusuario,'') usuario
	FROM clasificaciones_internas ci
	LEFT JOIN usuario u 
		ON ci.creado_por = u.idusuario
	ORDER BY ci.id ASC
	`

	rows, err := conectar.Db.Query(sql)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var lista []modelos.ClasificacionInterna

	for rows.Next() {

		var c modelos.ClasificacionInterna

		err := rows.Scan(
			&c.Id,
			&c.Nombre,
			&c.DisposicionFinal,
			&c.FechaCreacion,
			&c.Activo,
			&c.Usuario,
		)
		if err != nil {
			return nil, err
		}

		lista = append(lista, c)
	}

	// 🔥 buena práctica
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return lista, nil
}

func ObtenerMateriales() ([]modelos.Material, error) {

	sql := `
	SELECT 
		m.id,
		m.nombre,
		c.id,
		c.nombre,
		c.disposicion_final,
		m.activo
	FROM materiales_generales m
	JOIN clasificaciones_internas c 
		ON m.clasificacion_id = c.id
	ORDER BY m.id DESC
	`

	rows, err := conectar.Db.Query(sql)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var lista []modelos.Material

	for rows.Next() {

		var m modelos.Material

		err := rows.Scan(
			&m.Id,
			&m.Nombre,
			&m.ClasificacionId,
			&m.Clasificacion,
			&m.Disposicion,
			&m.Activo,
		)
		if err != nil {
			return nil, err
		}

		lista = append(lista, m)
	}

	// 🔥 buena práctica
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return lista, nil
}

func ObtenerVehiculos() ([]modelos.Vehiculo, error) {

	sql := `
	SELECT 
		idVehiculo, 
		placa, 
		tonelaje, 
		marca, 
		tarjetacirculacion, 
		color, 
		estado, 
		modelo, 
		observaciones, 
		tipo 
	FROM vehiculos 
	ORDER BY idVehiculo
	`

	rows, err := conectar.Db.Query(sql)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var vehiculos []modelos.Vehiculo

	for rows.Next() {

		var v modelos.Vehiculo
		var tonelajeRaw []byte

		err := rows.Scan(
			&v.Id,
			&v.Placa,
			&tonelajeRaw,
			&v.Marca,
			&v.Tarjeta,
			&v.Color,
			&v.Estado,
			&v.Modelo,
			&v.Observaciones,
			&v.Tipo,
		)
		if err != nil {
			return nil, err
		}

		v.Tonelaje = string(tonelajeRaw)

		vehiculos = append(vehiculos, v)
	}

	// 🔥 importante
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return vehiculos, nil
}

func RegistroVehiculo(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/Ecoplanet/Vehiculos", http.StatusSeeOther)
		return
	}

	// 🔥 LIMPIAR DATOS
	placa := strings.TrimSpace(r.FormValue("placa"))
	tonelaje := strings.TrimSpace(r.FormValue("tonelaje"))
	marca := strings.TrimSpace(r.FormValue("marca"))
	tarjeta := strings.TrimSpace(r.FormValue("noTarjetaCirculacion"))
	color := strings.TrimSpace(r.FormValue("color"))
	estado := strings.TrimSpace(r.FormValue("estado"))
	modelo := strings.TrimSpace(r.FormValue("modelo"))
	observaciones := strings.TrimSpace(r.FormValue("observaciones"))
	tipo := strings.TrimSpace(r.FormValue("tipo"))

	// 🔥 VALIDACIÓN REAL
	if placa == "" || marca == "" || estado == "" || tipo == "" {
		utilidades.MensajesFlash(w, r, "danger", "Los campos placa, marca, estado y tipo son obligatorios")
		http.Redirect(w, r, "/Ecoplanet/Vehiculos", http.StatusSeeOther)
		return
	}

	// 🔥 INSERT
	_, err := conectar.Db.Exec(`
		INSERT INTO vehiculos 
		(placa, tonelaje, marca, tarjetacirculacion, color, estado, modelo, observaciones, tipo) 
		VALUES (?,?,?,?,?,?,?,?,?)`,
		placa, tonelaje, marca, tarjeta, color, estado, modelo, observaciones, tipo,
	)

	if err != nil {
		fmt.Println("❌ ERROR INSERT VEHICULO:", err)
		utilidades.MensajesFlash(w, r, "danger", "Error al registrar vehículo")
		http.Redirect(w, r, "/Ecoplanet/Vehiculos", http.StatusSeeOther)
		return
	}

	utilidades.MensajesFlash(w, r, "success", "Vehículo creado correctamente")
	http.Redirect(w, r, "/Ecoplanet/Vehiculos", http.StatusSeeOther)
}

func ObtenerPiloto(w http.ResponseWriter, r *http.Request) {

	id := r.URL.Query().Get("id")

	if id == "" {
		http.Error(w, "ID vacío", http.StatusBadRequest)
		return
	}

	var nombre, dpi, fechanac, licencia, tipo, fechaven, telefono, estado sql.NullString

	err := conectar.Db.QueryRow(`
		SELECT nombre, dpi, fecha_nacimiento, numero_licencia, tipo_licencia, fecha_vencimiento, telefono, estado
		FROM pilotos
		WHERE id = ?`, id).
		Scan(&nombre, &dpi, &fechanac, &licencia, &tipo, &fechaven, &telefono, &estado)

	if err != nil {
		fmt.Println("❌ ERROR OBTENER PILOTO:", err)
		http.Error(w, err.Error(), 500)
		return
	}

	respuesta := map[string]string{
		"Nombre":           nombre.String,
		"Dpi":              dpi.String,
		"FechaNacimiento":  fechanac.String,
		"Licencia":         licencia.String,
		"Tipo":             tipo.String,
		"FechaVencimiento": fechaven.String,
		"Telefono":         telefono.String,
		"Estado":           estado.String,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(respuesta)
}

// ACA PARA RUTAS
// Obtener datos para creacion de rutas
func CreacionRutasPlacas(w http.ResponseWriter, r *http.Request) {

	placas, err := ObtenerVehiculos()
	if err != nil {
		http.Error(w, "Error al obtener placas", http.StatusInternalServerError)
		return
	}

	type PlacaDTO struct {
		ID    string `json:"id"`
		Placa string `json:"placa"`
	}

	var result []PlacaDTO

	for _, v := range placas {
		result = append(result, PlacaDTO{
			ID:    v.Id,
			Placa: v.Placa,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

func CreacionRutaProveedor(w http.ResponseWriter, r *http.Request) {

	proveedores, err := ObtenerProveedores()
	if err != nil {
		fmt.Println("❌ ERROR PROVEEDORES:", err)
		http.Error(w, "Error al obtener proveedores", 500)
		return
	}

	type ProveedorDTO struct {
		ID     string `json:"id"`
		Nombre string `json:"nombre"`
	}

	var result []ProveedorDTO

	for _, p := range proveedores {
		result = append(result, ProveedorDTO{
			ID:     p.Codigo,
			Nombre: p.Nombre,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

func ObtenerRuta(w http.ResponseWriter, r *http.Request) {

	id := r.URL.Query().Get("id")

	type Ruta struct {
		ID            int    `json:"id"`
		Fecha         string `json:"fecha"`
		Placa         string `json:"placa"`
		Piloto        string `json:"piloto"`
		Tipo          string `json:"tipo"`
		Empresa       string `json:"empresa"`
		Sucursal      string `json:"sucursal"`
		Descarga      string `json:"descarga"`
		Observaciones string `json:"observaciones"`
	}

	var ruta Ruta

	err := conectar.Db.QueryRow(`
	SELECT
		r.idruta,
		r.fecha_ruta,
		r.placaUnidad,
		r.piloto,
		r.tipo,
		sp.idProveedor,
		r.proveedorSucursal,
		r.direccionDescarga,
		r.observaciones
	FROM ruta r
	JOIN sucursalesproveedores sp
		ON r.proveedorSucursal = sp.idSucursal
	WHERE r.idruta = ?`, id).Scan(
		&ruta.ID,
		&ruta.Fecha,
		&ruta.Placa,
		&ruta.Piloto,
		&ruta.Tipo,
		&ruta.Empresa,
		&ruta.Sucursal,
		&ruta.Descarga,
		&ruta.Observaciones,
	)

	if err != nil {
		fmt.Println("❌ ERROR OBTENER RUTA:", err)
		http.Error(w, "Ruta no encontrada", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(ruta)
}
func CreacionRuta(w http.ResponseWriter, r *http.Request) {

	if err := r.ParseForm(); err != nil {
		http.Error(w, "Error al procesar formulario", http.StatusBadRequest)
		return
	}

	tamila_id, _ := utilidades.RetornarLogin(r)

	fecha := r.FormValue("fecha")
	placaID := r.FormValue("placa")
	pilotoID := r.FormValue("piloto")
	tipo := r.FormValue("tipo")
	sucursalID := r.FormValue("sucursal")
	descarga := r.FormValue("descarga")
	observaciones := r.FormValue("observaciones")

	if fecha == "" || placaID == "" || pilotoID == "" {
		utilidades.MensajesFlash(w, r, "danger", "Campos obligatorios incompletos")
		http.Redirect(w, r, "/Ecoplanet/programacionRuta", http.StatusSeeOther)
		return
	}

	_, err := conectar.Db.Exec(`
		INSERT INTO ruta (
			proveedorSucursal,
			direccionDescarga,
			observaciones,
			fecha_ruta,
			piloto,
			placaUnidad,
			tipo,
			usuario_crea
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		sucursalID, descarga, observaciones, fecha, pilotoID, placaID, tipo, tamila_id,
	)

	if err != nil {
		fmt.Println("❌ ERROR CREAR RUTA:", err)
		utilidades.MensajesFlash(w, r, "danger", "Error al registrar ruta")
		return
	}

	utilidades.MensajesFlash(w, r, "success", "Ruta creada correctamente")
	http.Redirect(w, r, "/Ecoplanet/programacionRuta", http.StatusSeeOther)
}

func EditarRuta(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Editar ruta")
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Error al procesar formulario", http.StatusBadRequest)
		return
	}

	idRuta := r.FormValue("idRuta")

	fecha := r.FormValue("fecha")
	placaID := r.FormValue("placa")
	pilotoID := r.FormValue("piloto")
	tipo := r.FormValue("tipo")
	sucursalID := r.FormValue("sucursal")
	descarga := r.FormValue("descarga")
	observaciones := r.FormValue("observaciones")

	if idRuta == "" {
		utilidades.MensajesFlash(w, r, "danger", "Ruta inválida")
		http.Redirect(w, r, "/Ecoplanet/programacionRuta", http.StatusSeeOther)
		return
	}

	_, err := conectar.Db.Exec(`
		UPDATE ruta SET
			proveedorSucursal = ?,
			direccionDescarga = ?,
			observaciones = ?,
			fecha_ruta = ?,
			piloto = ?,
			placaUnidad = ?,
			tipo = ?
		WHERE idruta = ?`,
		sucursalID,
		descarga,
		observaciones,
		fecha,
		pilotoID,
		placaID,
		tipo,
		idRuta,
	)

	if err != nil {
		fmt.Println("❌ ERROR EDITAR RUTA:", err)

		utilidades.MensajesFlash(w, r, "danger", "Error al editar ruta")
		http.Redirect(w, r, "/Ecoplanet/programacionRuta", http.StatusSeeOther)
		return
	}

	utilidades.MensajesFlash(w, r, "success", "Ruta actualizada correctamente")
	http.Redirect(w, r, "/Ecoplanet/programacionRuta", http.StatusSeeOther)
}

func EliminarRuta(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	id := r.FormValue("id")
	usuario := r.FormValue("usuario")
	password := r.FormValue("password")

	if id == "" {
		json.NewEncoder(w).Encode(map[string]interface{}{
			"ok":      false,
			"mensaje": "ID inválido.",
		})
		return
	}

	if !ValidarAutorizacionCompra(usuario, password, 2) {
		json.NewEncoder(w).Encode(map[string]interface{}{
			"ok":      false,
			"mensaje": "Usuario o contraseña incorrectos.",
		})
		return
	}

	_, err := conectar.Db.Exec(`
		DELETE FROM ruta
		WHERE idruta = ?`, id)

	if err != nil {

		fmt.Println("❌ ERROR ELIMINAR:", err)

		json.NewEncoder(w).Encode(map[string]interface{}{
			"ok":      false,
			"mensaje": "No fue posible eliminar la ruta.",
		})

		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"ok":      true,
		"mensaje": "Ruta eliminada correctamente.",
	})
}

func obtenerDatosCalendarioDesdeDB(fechaInicio, fechaFin string) ([]map[string]string, error) {

	query := `
	SELECT
		r.idruta,
		r.idruta AS plan_numero,
		p.nombre AS empresa,
		s.nombreSucursal AS sucursal_material,
		v.placa,
		DATE_FORMAT(r.fecha_ruta, '%Y-%m-%d') AS fecha,

		CASE
			WHEN r.estado_Compra = 'HABILITADO'
				AND r.estado_venta = 'HABILITADO'
				THEN 'PENDIENTE LIQUIDAR'

			WHEN (r.estado_Compra = 'DESHABILITADO'
				AND r.estado_venta = 'HABILITADO')
				OR (r.estado_Compra = 'HABILITADO'
				AND r.estado_venta = 'DESHABILITADO')
				THEN 'TRANSITO'

			WHEN r.estado_Compra = 'DESHABILITADO'
				AND r.estado_venta = 'DESHABILITADO'
				THEN 'LIQUIDADO'

			ELSE ''
		END AS estado

	FROM ruta r
	JOIN sucursalesproveedores s
		ON r.proveedorSucursal = s.idSucursal
	JOIN proveedores p
		ON s.idProveedor = p.id
	JOIN pilotos pil
		ON r.piloto = pil.id
	JOIN vehiculos v
		ON r.placaUnidad = v.idVehiculo
	JOIN usuario u
		ON r.usuario_crea = u.idusuario
	WHERE r.fecha_ruta BETWEEN ? AND ?
	ORDER BY r.fecha_ruta ASC;
	`

	rows, err := conectar.Db.Query(query, fechaInicio, fechaFin)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var rutas []map[string]string

	for rows.Next() {

		var idRuta, planNumero, empresa, sucursal, placa, fecha, estado string

		err := rows.Scan(
			&idRuta,
			&planNumero,
			&empresa,
			&sucursal,
			&placa,
			&fecha,
			&estado,
		)

		if err != nil {
			return nil, err
		}

		rutas = append(rutas, map[string]string{
			"idRuta":            idRuta,
			"plan_numero":       planNumero,
			"empresa":           empresa,
			"sucursal_material": sucursal,
			"placa":             placa,
			"fecha":             fecha,
			"estado":            estado,
		})
	}

	return rutas, nil
}

func ObtenerProveedores() ([]modelos.Proveedor, error) {

	rows, err := conectar.Db.Query(`
		SELECT id, nombre, estado 
		FROM proveedores 
		ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var proveedores []modelos.Proveedor

	for rows.Next() {
		var p modelos.Proveedor

		err := rows.Scan(&p.Codigo, &p.Nombre, &p.Estado)
		if err != nil {
			return nil, err
		}

		proveedores = append(proveedores, p)
	}

	return proveedores, nil
}
func CreacionRutaSucursal(w http.ResponseWriter, r *http.Request) {

	empresaID := r.URL.Query().Get("idEmpresa")

	if empresaID == "" {
		http.Error(w, "ID empresa vacío", http.StatusBadRequest)
		return
	}

	sucursales, err := ObtenerSucursales(empresaID)
	if err != nil {
		fmt.Println("ERROR SUCURSALES:", err)
		http.Error(w, "Error al obtener sucursales", 500)
		return
	}

	type SucursalDTO struct {
		ID        string `json:"id"`
		Nombre    string `json:"nombre"`
		Direccion string `json:"direccion"`
	}

	var result []SucursalDTO

	for _, p := range sucursales {
		result = append(result, SucursalDTO{
			ID:        p.Codigo,
			Nombre:    p.Nombre,
			Direccion: p.Direccion,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

func ObtenerSucursales(id string) ([]modelos.SucursalP, error) {

	sql := `
	SELECT idSucursal, nombreSucursal, direccionCarga 
	FROM sucursalesproveedores 
	WHERE idProveedor = ? 
	ORDER BY nombreSucursal`

	rows, err := conectar.Db.Query(sql, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sucursales []modelos.SucursalP

	for rows.Next() {
		var s modelos.SucursalP

		err := rows.Scan(&s.Codigo, &s.Nombre, &s.Direccion)
		if err != nil {
			return nil, err
		}

		sucursales = append(sucursales, s)
	}

	return sucursales, nil
}

func obtenerRutasDesdeDB(fechaInicio, fechaFin string) ([]modelos.Ruta, error) {

	query := `
	SELECT
		r.idruta,
		p.nombre AS proveedor,
		sp.nombreSucursal,
		sp.direccionCarga,
		r.direccionDescarga,
		r.observaciones,
		DATE_FORMAT(r.fecha_ruta, '%Y-%m-%d') AS fecha, -- 🔥 IMPORTANTE
		pi.nombre,
		v.placa,
		CASE
			WHEN r.estado_Compra = 'HABILITADO' AND r.estado_venta = 'HABILITADO'
				THEN 'Pendiente Liquidar'
			WHEN (r.estado_Compra = 'DESHABILITADO' AND r.estado_venta = 'HABILITADO')
			  OR (r.estado_Compra = 'HABILITADO' AND r.estado_venta = 'DESHABILITADO')
				THEN 'Transito'
			WHEN r.estado_Compra = 'DESHABILITADO' AND r.estado_venta = 'DESHABILITADO'
				THEN 'Liquidado'
			ELSE 'Estado no definido'
		END,
		r.estado_Compra,
		r.estado_venta,
		r.proveedorSucursal
	FROM ruta r
	JOIN sucursalesproveedores sp
		ON r.proveedorSucursal = sp.idSucursal
	JOIN proveedores p -- 🔥 MINUSCULA
		ON sp.idProveedor = p.id
	JOIN pilotos pi
		ON r.piloto = pi.id
	JOIN vehiculos v
		ON r.placaUnidad = v.idVehiculo
	WHERE r.fecha_ruta BETWEEN ? AND ?
	ORDER BY r.fecha_ruta ASC, r.idruta ASC;
	`

	rows, err := conectar.Db.Query(query, fechaInicio, fechaFin)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var rutas []modelos.Ruta

	for rows.Next() {
		var r modelos.Ruta

		err := rows.Scan(
			&r.PlanNumero,
			&r.ProveedorMaterial,
			&r.SucursalMaterial,
			&r.DireccionCarga,
			&r.DireccionDescarga,
			&r.Observaciones,
			&r.Fecha,
			&r.PilotoDPI,
			&r.Placa,
			&r.Estado,
			&r.EstadoCompra,
			&r.EstadoVenta,
			&r.IdProveedorSucursal,
		)

		if err != nil {
			return nil, err
		}

		rutas = append(rutas, r)
	}

	return rutas, nil
}
