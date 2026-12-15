package rutas

import (
	"Ecoplanet/conectar"
	"Ecoplanet/modelos"
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"strconv"
	"strings"
)

func Departamentos(w http.ResponseWriter, r *http.Request) {

	data, err := datosBase(w, r)
	if err != nil {
		return
	}

	departamentos, err := ObtenerDepartamentos()
	if err != nil {
		http.Error(w, "Error al obtener Departamentos", http.StatusInternalServerError)
		return
	}

	data["departamentos"] = departamentos

	tmpl := template.Must(template.ParseFiles(
		"templates/principal/Departamentos.html",
		menuOpciones,
		layoutBase,
	))

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	err = tmpl.ExecuteTemplate(w, "layout", data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func ObtenerDepartamento(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodGet {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	id, err := strconv.Atoi(r.URL.Query().Get("id"))
	if err != nil {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}

	var departamento modelos.Departamento

	err = conectar.Db.QueryRow(`
		SELECT
			idDepartamento,
			nombre,
			descripcion,
			estado
		FROM departamentos
		WHERE idDepartamento = ?
	`, id).Scan(
		&departamento.IDDepartamento,
		&departamento.Nombre,
		&departamento.Descripcion,
		&departamento.Estado,
	)

	if err != nil {
		http.Error(w, "Departamento no encontrado", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(departamento)
}

func ObtenerDepartamentos() ([]modelos.Departamento, error) {

	sql := `
	SELECT
		idDepartamento,
		nombre,
		descripcion,
		estado,
		IFNULL(fechaRegistro,''),
		IFNULL(fechaModificacion,''),
		idUsuarioRegistro,
		IFNULL(idUsuarioModificacion,0)
	FROM departamentos
	ORDER BY idDepartamento DESC
	`

	rows, err := conectar.Db.Query(sql)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var departamentos []modelos.Departamento

	for rows.Next() {

		var d modelos.Departamento

		err := rows.Scan(
			&d.IDDepartamento,
			&d.Nombre,
			&d.Descripcion,
			&d.Estado,
			&d.FechaRegistro,
			&d.FechaModificacion,
			&d.IDUsuarioRegistro,
			&d.IDUsuarioModificacion,
		)
		if err != nil {
			fmt.Println("Error Scan Departamento:", err)
			return nil, err
		}

		departamentos = append(departamentos, d)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return departamentos, nil
}

func GuardarDepartamento(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	err := r.ParseMultipartForm(10 << 20)
	if err != nil {
		err = r.ParseForm()
		if err != nil {
			http.Error(w, "Error al procesar formulario", http.StatusBadRequest)
			return
		}
	}

	var departamento modelos.Departamento

	departamento.Nombre = strings.TrimSpace(r.FormValue("nombre"))
	departamento.Descripcion = strings.TrimSpace(r.FormValue("descripcion"))

	if departamento.Nombre == "" {
		http.Error(w, "Debe ingresar el nombre.", http.StatusBadRequest)
		return
	}

	departamento.IDUsuarioRegistro = ObtenerIDUsuario(r)

	err = InsertarDepartamento(departamento)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(map[string]interface{}{
		"ok":      true,
		"mensaje": "Departamento registrado correctamente.",
	})
}

func InsertarDepartamento(departamento modelos.Departamento) error {

	var existe int

	err := conectar.Db.QueryRow(`
		SELECT COUNT(*)
		FROM departamentos
		WHERE nombre=?
	`, departamento.Nombre).Scan(&existe)

	if err != nil {
		return err
	}

	if existe > 0 {
		return fmt.Errorf("Ya existe un Departamento con ese nombre.")
	}

	_, err = conectar.Db.Exec(`
		INSERT INTO departamentos
		(
			nombre,
			descripcion,
			estado,
			fechaRegistro,
			idUsuarioRegistro
		)
		VALUES
		(
			?,
			?,
			1,
			NOW(),
			?
		)
	`,
		departamento.Nombre,
		departamento.Descripcion,
		departamento.IDUsuarioRegistro,
	)

	return err
}

func EditarDepartamento(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	err := r.ParseMultipartForm(10 << 20)
	if err != nil {
		err = r.ParseForm()
		if err != nil {
			http.Error(w, "Error al procesar formulario", http.StatusBadRequest)
			return
		}
	}

	id, err := strconv.Atoi(r.FormValue("idDepartamento"))
	if err != nil {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}

	var departamento modelos.Departamento

	departamento.IDDepartamento = id
	departamento.Nombre = strings.TrimSpace(r.FormValue("nombre"))
	departamento.Descripcion = strings.TrimSpace(r.FormValue("descripcion"))
	departamento.IDUsuarioModificacion = ObtenerIDUsuario(r)

	err = ActualizarDepartamento(departamento)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(map[string]interface{}{
		"ok":      true,
		"mensaje": "Departamento actualizado correctamente.",
	})
}

func ActualizarDepartamento(departamento modelos.Departamento) error {

	var existe int

	err := conectar.Db.QueryRow(`
		SELECT COUNT(*)
		FROM departamentos
		WHERE nombre=?
		AND idDepartamento<>?
	`,
		departamento.Nombre,
		departamento.IDDepartamento,
	).Scan(&existe)

	if err != nil {
		return err
	}

	if existe > 0 {
		return fmt.Errorf("Ya existe un Departamento con ese nombre.")
	}

	_, err = conectar.Db.Exec(`
		UPDATE departamentos
		SET
			nombre=?,
			descripcion=?,
			fechaModificacion=NOW(),
			idUsuarioModificacion=?
		WHERE idDepartamento=?
	`,
		departamento.Nombre,
		departamento.Descripcion,
		departamento.IDUsuarioModificacion,
		departamento.IDDepartamento,
	)

	return err
}

func CambiarEstadoDepartamento(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	err := r.ParseMultipartForm(10 << 20)
	if err != nil {
		err = r.ParseForm()
		if err != nil {
			http.Error(w, "Error al procesar formulario", http.StatusBadRequest)
			return
		}
	}

	id, err := strconv.Atoi(r.FormValue("idDepartamento"))
	if err != nil {

		w.Header().Set("Content-Type", "application/json")

		json.NewEncoder(w).Encode(map[string]interface{}{
			"ok":      false,
			"mensaje": "ID inválido.",
		})
		return
	}

	var estado int

	err = conectar.Db.QueryRow(`
		SELECT estado
		FROM departamentos
		WHERE idDepartamento=?
	`, id).Scan(&estado)

	if err != nil {

		w.Header().Set("Content-Type", "application/json")

		json.NewEncoder(w).Encode(map[string]interface{}{
			"ok":      false,
			"mensaje": "Departamento no encontrado.",
		})
		return
	}

	if estado == 1 {
		estado = 0
	} else {
		estado = 1
	}

	_, err = conectar.Db.Exec(`
		UPDATE departamentos
		SET
			estado=?,
			fechaModificacion=NOW(),
			idUsuarioModificacion=?
		WHERE idDepartamento=?
	`,
		estado,
		ObtenerIDUsuario(r),
		id,
	)

	if err != nil {

		w.Header().Set("Content-Type", "application/json")

		json.NewEncoder(w).Encode(map[string]interface{}{
			"ok":      false,
			"mensaje": "No fue posible actualizar el estado.",
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(map[string]interface{}{
		"ok":      true,
		"mensaje": "Estado actualizado correctamente.",
	})
}
