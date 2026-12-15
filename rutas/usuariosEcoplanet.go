package rutas

import (
	"Ecoplanet/conectar"
	"Ecoplanet/modelos"
	"Ecoplanet/utilidades"
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"strconv"
)

func CreateUser(w http.ResponseWriter, r *http.Request) {

	tpl := template.Must(template.ParseFiles(
		"templates/principal/usuarios.html",
		menuOpciones,
		layoutBase,
	))

	data, err := datosBase(w, r)
	if err != nil {
		return
	}

	rows, err := conectar.Db.Query(`
		SELECT idusuario, nombreusuario, usuario, estado
		FROM usuario
		ORDER BY idusuario DESC
	`)
	if err != nil {
		fmt.Println("ERROR QUERY:", err)
	}
	defer rows.Close()

	type Usuario struct {
		Id      int
		Nombre  string
		Usuario string
		Estado  int
	}

	var lista []Usuario

	for rows.Next() {
		var u Usuario
		err := rows.Scan(&u.Id, &u.Nombre, &u.Usuario, &u.Estado)
		if err != nil {
			fmt.Println("ERROR SCAN:", err)
			continue
		}
		lista = append(lista, u)
	}

	fmt.Println("TOTAL USUARIOS:", len(lista))

	data["usuarios"] = lista

	css, mensaje := utilidades.RetornarMensajeFlash(w, r)
	data["flash_css"] = css
	data["flash_mensaje"] = mensaje

	err = tpl.ExecuteTemplate(w, "layout", data)
	if err != nil {
		fmt.Println("ERROR TEMPLATE:", err)
	}
}

func VerAccesos(w http.ResponseWriter, r *http.Request) {

	data, err := datosBase(w, r)
	if err != nil {
		return
	}

	rowsUsuarios, err := conectar.Db.Query(`
		SELECT idusuario, nombreusuario 
		FROM usuario 
		WHERE estado = 1
	`)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer rowsUsuarios.Close()

	var usuarios []map[string]interface{}

	for rowsUsuarios.Next() {
		var id int
		var nombre string

		rowsUsuarios.Scan(&id, &nombre)

		usuarios = append(usuarios, map[string]interface{}{
			"id":     id,
			"nombre": nombre,
		})
	}

	data["Usuarios"] = usuarios

	tpl := template.Must(template.ParseFiles(
		"templates/principal/accesos.html",
		menuOpciones,
		layoutBase,
	))

	_ = tpl.ExecuteTemplate(w, "layout", data)
}

// -----------------------------------------------------------------------------
// ACCESOS
// -----------------------------------------------------------------------------

func ObtenerAccesos(idUsuario int) ([]modelos.AccesoAgrupado, error) {

	if conectar.Db == nil {
		return nil, fmt.Errorf("BD no inicializada")
	}

	var accesosAgrupados []modelos.AccesoAgrupado

	sqlQuery := `
	SELECT 
		tl.nombretipo,
		l.idLinks,
		l.nombrelink,
		l.enlace
	FROM linkUsuarioAccesos lua
	JOIN Links l ON lua.idLink = l.idLinks
	JOIN TIPOLINK tl ON l.idtipoLink = tl.idtipo
	WHERE lua.idUsuario = ?
	ORDER BY
		tl.idtipo,
		l.idLinks;
	`

	rows, err := conectar.Db.Query(sqlQuery, idUsuario)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tipoActual string
	var indiceGrupo = -1

	for rows.Next() {

		var tipo string
		var link modelos.Link

		err := rows.Scan(
			&tipo,
			&link.ID,
			&link.Nombre,
			&link.Enlace,
		)
		if err != nil {
			return nil, err
		}

		// Si cambia el tipo, crear un nuevo grupo
		if tipo != tipoActual {
			accesosAgrupados = append(accesosAgrupados, modelos.AccesoAgrupado{
				Tipo:  tipo,
				Links: []modelos.Link{},
			})

			indiceGrupo++
			tipoActual = tipo
		}

		// Agregar el link al grupo actual
		accesosAgrupados[indiceGrupo].Links = append(
			accesosAgrupados[indiceGrupo].Links,
			link,
		)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return accesosAgrupados, nil
}

// -----------------------------------------------------------------------------
// ECOPLANET: Artículos, proveedores, clientes, rutas, etc.
// -----------------------------------------------------------------------------

// ************+++ACA LO DE ASIGNAR A LOS USUARIOS ACCESOS****************

func ObtenerLinksUsuario(w http.ResponseWriter, r *http.Request) {
	fmt.Println("OBTENIENDO ACCESOS")
	idUsuarioStr := r.FormValue("idusuario")

	idUsuario, err := strconv.Atoi(idUsuarioStr)
	if err != nil {
		http.Error(w, "idusuario invalido", 400)
		return
	}

	type LinkAsignado struct {
		ID     int    `json:"id"`
		Nombre string `json:"nombre"`
		Tipo   int    `json:"tipo"`
	}

	type LinkDisponible struct {
		ID     int    `json:"id"`
		Nombre string `json:"nombre"`
	}

	// IMPORTANTE: inicializados (evita NULL)
	asignadosList := []LinkAsignado{}
	disponiblesList := []LinkDisponible{}

	rowsAsignados, err := conectar.Db.Query(`
		SELECT l.idLinks, l.nombrelink, lua.idTipoAcceso
		FROM linkUsuarioAccesos lua
		INNER JOIN Links l ON l.idLinks = lua.idLink
		WHERE lua.idUsuario = ?
	`, idUsuario)

	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	defer rowsAsignados.Close()

	for rowsAsignados.Next() {
		var l LinkAsignado
		rowsAsignados.Scan(&l.ID, &l.Nombre, &l.Tipo)
		asignadosList = append(asignadosList, l)
	}

	rowsDisponibles, err := conectar.Db.Query(`
		SELECT idLinks, nombrelink
		FROM Links
		WHERE idLinks NOT IN (
			SELECT idLink 
			FROM linkUsuarioAccesos 
			WHERE idUsuario = ?
		)
	`, idUsuario)

	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	defer rowsDisponibles.Close()

	for rowsDisponibles.Next() {
		var l LinkDisponible
		rowsDisponibles.Scan(&l.ID, &l.Nombre)
		disponiblesList = append(disponiblesList, l)
	}

	respuesta := map[string]interface{}{
		"asignados":   asignadosList,
		"disponibles": disponiblesList,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(respuesta)
}

func AsignarAcceso(w http.ResponseWriter, r *http.Request) {

	idUsuarioStr := r.FormValue("idusuario")
	idLinkStr := r.FormValue("idlink")
	tipoStr := r.FormValue("tipo")

	idUsuario, _ := strconv.Atoi(idUsuarioStr)
	idLink, _ := strconv.Atoi(idLinkStr)
	tipo, _ := strconv.Atoi(tipoStr)

	_, err := conectar.Db.Exec(`
		INSERT INTO linkUsuarioAccesos (idLink,idUsuario,idTipoAcceso)
		VALUES (?,?,?)
	`, idLink, idUsuario, tipo)

	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	w.Write([]byte("ok"))
}

func QuitarAcceso(w http.ResponseWriter, r *http.Request) {

	idUsuarioStr := r.FormValue("idusuario")
	idLinkStr := r.FormValue("idlink")

	idUsuario, _ := strconv.Atoi(idUsuarioStr)
	idLink, _ := strconv.Atoi(idLinkStr)

	_, err := conectar.Db.Exec(`
		DELETE FROM linkUsuarioAccesos
		WHERE idUsuario = ? AND idLink = ?
	`, idUsuario, idLink)

	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	w.Write([]byte("ok"))
}

func ObtenerIDUsuario(r *http.Request) int {

	session, err := utilidades.Store.Get(r, "session-name")
	if err != nil {
		return 0
	}

	val, ok := session.Values["tamila_id"]
	if !ok || val == nil {
		return 0
	}

	switch v := val.(type) {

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
