package rutas

import (
	"Ecoplanet/conectar"
	"Ecoplanet/modelos"
	"bytes"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"net/http"
	"strconv"
	"strings"
)

func TiposContrato(w http.ResponseWriter, r *http.Request) {

	data, err := datosBase(w, r)
	if err != nil {
		return
	}

	tiposContrato, err := ObtenerTiposContrato()
	if err != nil {
		http.Error(w, "Error al obtener Tipos de Contrato", http.StatusInternalServerError)
		return
	}

	data["tiposContrato"] = tiposContrato

	tpl := template.Must(template.ParseFiles(
		"templates/principal/TiposContrato.html",
		menuOpciones,
		layoutBase,
	))

	_ = tpl.ExecuteTemplate(w, "layout", data)
}

func ObtenerTiposContrato() ([]modelos.TipoContrato, error) {

	sql := `
SELECT
	idTipoContrato,
	nombre,
	descripcion,
	estado,
	fechaRegistro,
	idUsuarioRegistro
FROM tipos_contrato
ORDER BY idTipoContrato DESC
`

	rows, err := conectar.Db.Query(sql)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tipos []modelos.TipoContrato

	for rows.Next() {

		var t modelos.TipoContrato

		err := rows.Scan(
			&t.IDTipoContrato,
			&t.Nombre,
			&t.Descripcion,
			&t.Estado,
			&t.FechaRegistro,
			&t.IDUsuarioRegistro,
		)
		if err != nil {
			return nil, err
		}

		tipos = append(tipos, t)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return tipos, nil
}

func GuardarTipoContrato(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	err := r.ParseMultipartForm(10 << 20)
	if err != nil {
		fmt.Println("Error ParseMultipartForm:", err)

		err = r.ParseForm()
		if err != nil {
			fmt.Println("Error ParseForm:", err)
			http.Error(w, "Error procesando formulario", http.StatusInternalServerError)
			return
		}
	}

	var tipo modelos.TipoContrato

	tipo.Nombre = strings.TrimSpace(r.FormValue("nombre"))
	tipo.Descripcion = strings.TrimSpace(r.FormValue("descripcion"))

	fmt.Println("Nombre:", tipo.Nombre)
	fmt.Println("Descripcion:", tipo.Descripcion)

	if tipo.Nombre == "" {

		w.Header().Set("Content-Type", "application/json")

		json.NewEncoder(w).Encode(map[string]interface{}{
			"ok":      false,
			"mensaje": "Debe ingresar el nombre.",
		})
		return
	}

	tipo.IDUsuarioRegistro = ObtenerIDUsuario(r)

	fmt.Println("Usuario:", tipo.IDUsuarioRegistro)

	if tipo.IDUsuarioRegistro == 0 {
		http.Error(w, "No autorizado.", http.StatusUnauthorized)
		return
	}

	err = InsertarTipoContrato(tipo)
	if err != nil {

		fmt.Println("ERROR INSERT:", err)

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
		"mensaje": "Tipo de Contrato registrado correctamente.",
	})
}

func InsertarTipoContrato(tipo modelos.TipoContrato) error {

	fmt.Println("1. Entró")

	var existe int

	err := conectar.Db.QueryRow(`
        SELECT COUNT(*)
        FROM tipos_contrato
        WHERE nombre = ?
    `, tipo.Nombre).Scan(&existe)

	fmt.Println("2. Después del QueryRow")

	if err != nil {
		fmt.Println("Error Query:", err)
		return err
	}

	fmt.Println("Existe:", existe)

	if existe > 0 {
		return fmt.Errorf("Ya existe.")
	}

	fmt.Println("3. Antes del INSERT")

	_, err = conectar.Db.Exec(`
        INSERT INTO tipos_contrato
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
		tipo.Nombre,
		tipo.Descripcion,
		tipo.IDUsuarioRegistro,
	)

	fmt.Println("4. Después del INSERT")

	if err != nil {
		fmt.Println("Error INSERT:", err)
		return err
	}

	fmt.Println("5. Fin")

	return nil
}

func ActualizarTipoContrato(tipo modelos.TipoContrato) error {
	fmt.Println("LLegue a actualizar contrato.")
	var existe int

	err := conectar.Db.QueryRow(`
		SELECT COUNT(*)
		FROM tipos_contrato
		WHERE nombre = ?
		AND idTipoContrato <> ?
	`,
		tipo.Nombre,
		tipo.IDTipoContrato,
	).Scan(&existe)

	if err != nil {
		return err
	}

	if existe > 0 {
		return fmt.Errorf("Ya existe un Tipo de Contrato con ese nombre.")
	}

	_, err = conectar.Db.Exec(`
		UPDATE tipos_contrato
		SET
			nombre=?,
			descripcion=?,
			fechaModificacion=NOW(),
			idUsuarioModificacion=?
		WHERE idTipoContrato=?
	`,
		tipo.Nombre,
		tipo.Descripcion,
		tipo.IDUsuarioModificacion,
		tipo.IDTipoContrato,
	)

	return err
}

func EditarTipoContrato(w http.ResponseWriter, r *http.Request) {

	fmt.Println("====================================")
	fmt.Println("Llegue a editar contrato")
	fmt.Println("Método:", r.Method)
	fmt.Println("Content-Type:", r.Header.Get("Content-Type"))

	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	// Leer el body únicamente para depuración
	body, _ := io.ReadAll(r.Body)
	fmt.Println("BODY:", string(body))

	// Restaurar el Body para que pueda volver a leerse
	r.Body = io.NopCloser(bytes.NewBuffer(body))

	err := r.ParseMultipartForm(10 << 20)
	if err != nil {

		fmt.Println("Error ParseMultipartForm:", err)

		err = r.ParseForm()
		if err != nil {

			fmt.Println("Error ParseForm:", err)

			w.Header().Set("Content-Type", "application/json")

			json.NewEncoder(w).Encode(map[string]interface{}{
				"ok":      false,
				"mensaje": "Error procesando formulario.",
			})
			return
		}
	}

	fmt.Println("POST Form:", r.PostForm)
	fmt.Println("Form:", r.Form)

	fmt.Println("ID recibido:", r.FormValue("idTipoContrato"))
	fmt.Println("Nombre:", r.FormValue("nombre"))
	fmt.Println("Descripcion:", r.FormValue("descripcion"))

	id, err := strconv.Atoi(r.FormValue("idTipoContrato"))
	if err != nil {

		w.Header().Set("Content-Type", "application/json")

		json.NewEncoder(w).Encode(map[string]interface{}{
			"ok":      false,
			"mensaje": "ID inválido.",
		})
		return
	}

	var tipo modelos.TipoContrato

	tipo.IDTipoContrato = id
	tipo.Nombre = strings.TrimSpace(r.FormValue("nombre"))
	tipo.Descripcion = strings.TrimSpace(r.FormValue("descripcion"))

	if tipo.Nombre == "" {

		w.Header().Set("Content-Type", "application/json")

		json.NewEncoder(w).Encode(map[string]interface{}{
			"ok":      false,
			"mensaje": "Debe ingresar el nombre.",
		})
		return
	}

	tipo.IDUsuarioModificacion = ObtenerIDUsuario(r)

	err = ActualizarTipoContrato(tipo)
	if err != nil {

		fmt.Println("ERROR UPDATE:", err)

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
		"mensaje": "Tipo de Contrato actualizado correctamente.",
	})
}
