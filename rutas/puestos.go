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

func Puestos(w http.ResponseWriter, r *http.Request) {

	data, err := datosBase(w, r)
	if err != nil {
		return
	}

	puestos, err := ObtenerPuestos()
	if err != nil {
		http.Error(w, "Error al obtener Puestos", http.StatusInternalServerError)
		return
	}

	data["puestos"] = puestos

	tpl := template.Must(template.ParseFiles(
		"templates/principal/Puestos.html",
		menuOpciones,
		layoutBase,
	))

	_ = tpl.ExecuteTemplate(w, "layout", data)
}

func ObtenerPuestos() ([]modelos.Puesto, error) {

	sql := `
	SELECT
		idPuesto,
		nombre,
		descripcion,
		estado,
		fechaRegistro,
		IFNULL(fechaModificacion,''),
		idUsuarioRegistro,
		IFNULL(idUsuarioModificacion,0)
	FROM puestos
	ORDER BY idPuesto DESC
	`

	rows, err := conectar.Db.Query(sql)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var puestos []modelos.Puesto

	for rows.Next() {

		var p modelos.Puesto

		err := rows.Scan(
			&p.IDPuesto,
			&p.Nombre,
			&p.Descripcion,
			&p.Estado,
			&p.FechaRegistro,
			&p.FechaModificacion,
			&p.IDUsuarioRegistro,
			&p.IDUsuarioModificacion,
		)

		if err != nil {
			return nil, err
		}

		puestos = append(puestos, p)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return puestos, nil
}

func GuardarPuesto(w http.ResponseWriter, r *http.Request) {

	fmt.Println("=== GuardarPuesto ===")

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

	var puesto modelos.Puesto

	puesto.Nombre = strings.TrimSpace(r.FormValue("nombre"))
	puesto.Descripcion = strings.TrimSpace(r.FormValue("descripcion"))

	if puesto.Nombre == "" {

		w.Header().Set("Content-Type", "application/json")

		json.NewEncoder(w).Encode(map[string]interface{}{
			"ok":      false,
			"mensaje": "Debe ingresar el nombre del puesto.",
		})
		return
	}

	puesto.IDUsuarioRegistro = ObtenerIDUsuario(r)

	err = InsertarPuesto(puesto)
	if err != nil {

		w.Header().Set("Content-Type", "application/json")

		json.NewEncoder(w).Encode(map[string]interface{}{
			"ok":      false,
			"mensaje": err.Error(),
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(map[string]interface{}{
		"ok":      true,
		"mensaje": "Puesto registrado correctamente.",
	})
}

func InsertarPuesto(puesto modelos.Puesto) error {

	var existe int

	err := conectar.Db.QueryRow(`
		SELECT COUNT(*)
		FROM puestos
		WHERE nombre = ?
	`,
		puesto.Nombre,
	).Scan(&existe)

	if err != nil {
		return err
	}

	if existe > 0 {
		return fmt.Errorf("Ya existe un puesto con ese nombre.")
	}

	_, err = conectar.Db.Exec(`
		INSERT INTO puestos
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
		puesto.Nombre,
		puesto.Descripcion,
		puesto.IDUsuarioRegistro,
	)

	return err
}
func ActualizarPuesto(puesto modelos.Puesto) error {

	var existe int

	err := conectar.Db.QueryRow(`
		SELECT COUNT(*)
		FROM puestos
		WHERE nombre = ?
		AND idPuesto <> ?
	`,
		puesto.Nombre,
		puesto.IDPuesto,
	).Scan(&existe)

	if err != nil {
		return err
	}

	if existe > 0 {
		return fmt.Errorf("Ya existe un puesto con ese nombre.")
	}

	_, err = conectar.Db.Exec(`
		UPDATE puestos
		SET
			nombre=?,
			descripcion=?,
			fechaModificacion=NOW(),
			idUsuarioModificacion=?
		WHERE idPuesto=?
	`,
		puesto.Nombre,
		puesto.Descripcion,
		puesto.IDUsuarioModificacion,
		puesto.IDPuesto,
	)

	return err
}

func EditarPuesto(w http.ResponseWriter, r *http.Request) {

	fmt.Println("=== EditarPuesto ===")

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

	id, err := strconv.Atoi(r.FormValue("idPuesto"))
	if err != nil {

		w.Header().Set("Content-Type", "application/json")

		json.NewEncoder(w).Encode(map[string]interface{}{
			"ok":      false,
			"mensaje": "ID inválido.",
		})
		return
	}

	var puesto modelos.Puesto

	puesto.IDPuesto = id
	puesto.Nombre = strings.TrimSpace(r.FormValue("nombre"))
	puesto.Descripcion = strings.TrimSpace(r.FormValue("descripcion"))

	if puesto.Nombre == "" {

		w.Header().Set("Content-Type", "application/json")

		json.NewEncoder(w).Encode(map[string]interface{}{
			"ok":      false,
			"mensaje": "Debe ingresar el nombre.",
		})
		return
	}

	puesto.IDUsuarioModificacion = ObtenerIDUsuario(r)

	err = ActualizarPuesto(puesto)
	if err != nil {

		w.Header().Set("Content-Type", "application/json")

		json.NewEncoder(w).Encode(map[string]interface{}{
			"ok":      false,
			"mensaje": err.Error(),
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(map[string]interface{}{
		"ok":      true,
		"mensaje": "Puesto actualizado correctamente.",
	})

}

func ObtenerPuesto(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodGet {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	id, err := strconv.Atoi(r.URL.Query().Get("id"))
	if err != nil {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}

	var puesto modelos.Puesto

	err = conectar.Db.QueryRow(`
		SELECT
			idPuesto,
			nombre,
			descripcion,
			estado
		FROM puestos
		WHERE idPuesto = ?
	`, id).Scan(
		&puesto.IDPuesto,
		&puesto.Nombre,
		&puesto.Descripcion,
		&puesto.Estado,
	)

	if err != nil {
		http.Error(w, "Puesto no encontrado", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(puesto)
}

func CambiarEstadoPuesto(w http.ResponseWriter, r *http.Request) {

	fmt.Println("=== CambiarEstadoPuesto ===")

	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	err := r.ParseMultipartForm(10 << 20)
	if err != nil {
		err = r.ParseForm()
		if err != nil {

			w.Header().Set("Content-Type", "application/json")

			json.NewEncoder(w).Encode(map[string]interface{}{
				"ok":      false,
				"mensaje": "Error al procesar el formulario.",
			})
			return
		}
	}

	id, err := strconv.Atoi(r.FormValue("idPuesto"))
	if err != nil {

		fmt.Println("Error ID:", err)

		w.Header().Set("Content-Type", "application/json")

		json.NewEncoder(w).Encode(map[string]interface{}{
			"ok":      false,
			"mensaje": "ID inválido.",
		})
		return
	}

	fmt.Println("ID:", id)

	var estado int

	err = conectar.Db.QueryRow(`
		SELECT estado
		FROM puestos
		WHERE idPuesto = ?
	`, id).Scan(&estado)

	if err != nil {

		fmt.Println("Error SELECT:", err)

		w.Header().Set("Content-Type", "application/json")

		json.NewEncoder(w).Encode(map[string]interface{}{
			"ok":      false,
			"mensaje": "No se encontró el puesto.",
		})
		return
	}

	fmt.Println("Estado actual:", estado)

	if estado == 1 {
		estado = 0
	} else {
		estado = 1
	}

	fmt.Println("Nuevo estado:", estado)

	resultado, err := conectar.Db.Exec(`
		UPDATE puestos
		SET
			estado = ?,
			fechaModificacion = NOW(),
			idUsuarioModificacion = ?
		WHERE idPuesto = ?
	`,
		estado,
		ObtenerIDUsuario(r),
		id,
	)

	if err != nil {

		fmt.Println("Error UPDATE:", err)

		w.Header().Set("Content-Type", "application/json")

		json.NewEncoder(w).Encode(map[string]interface{}{
			"ok":      false,
			"mensaje": "No fue posible actualizar el estado.",
		})
		return
	}

	filas, _ := resultado.RowsAffected()
	fmt.Println("Filas actualizadas:", filas)

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(map[string]interface{}{
		"ok":      true,
		"mensaje": "Estado actualizado correctamente.",
	})
}
