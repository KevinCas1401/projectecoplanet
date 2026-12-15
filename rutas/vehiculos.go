package rutas

import (
	"Ecoplanet/conectar"
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"strings"
)

func VehiculosProveedores(w http.ResponseWriter, r *http.Request) {
	data, err := datosBase(w, r)
	if err != nil {
		return
	}

	vehiculos, err := ObtenerVehiculos()
	if err != nil {
		http.Error(w, "Error al obtener Vehiculos", http.StatusInternalServerError)
		return
	}
	data["vehiculos"] = vehiculos

	tpl := template.Must(template.ParseFiles(
		"templates/principal/Vehiculos.html",
		menuOpciones,
		layoutBase,
	))
	_ = tpl.ExecuteTemplate(w, "layout", data)
}

func EditarVehiculo(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	//===============================
	// DATOS RECIBIDOS
	//===============================

	id := strings.TrimSpace(r.FormValue("idVehiculo"))

	placa := strings.TrimSpace(r.FormValue("placa"))
	tonelaje := strings.TrimSpace(r.FormValue("tonelaje"))
	marca := strings.TrimSpace(r.FormValue("marca"))
	tarjeta := strings.TrimSpace(r.FormValue("noTarjetaCirculacion"))
	color := strings.TrimSpace(r.FormValue("color"))
	estado := strings.TrimSpace(r.FormValue("estado"))
	modelo := strings.TrimSpace(r.FormValue("modelo"))
	observaciones := strings.TrimSpace(r.FormValue("observaciones"))
	tipo := strings.TrimSpace(r.FormValue("tipo"))

	usuario := strings.TrimSpace(r.FormValue("usuario"))
	password := r.FormValue("password")

	if id == "" {

		http.Error(w, "ID de vehículo inválido", http.StatusBadRequest)
		return
	}

	if placa == "" || marca == "" || estado == "" || tipo == "" {

		w.Header().Set("Content-Type", "application/json")

		json.NewEncoder(w).Encode(map[string]interface{}{
			"ok":      false,
			"mensaje": "Los campos placa, marca, estado y tipo son obligatorios.",
		})

		return
	}

	//===============================
	// VALIDAR AUTORIZACIÓN
	//===============================

	if !ValidarAutorizacionCompra(usuario, password, 16) {

		w.Header().Set("Content-Type", "application/json")

		json.NewEncoder(w).Encode(map[string]interface{}{
			"ok":      false,
			"mensaje": "Usuario o contraseña incorrectos, o no posee permisos.",
		})

		return
	}

	//===============================
	// OBTENER DATOS ACTUALES
	//===============================

	var dbPlaca, dbTonelaje, dbMarca, dbTarjeta, dbColor, dbEstado, dbModelo, dbObs, dbTipo string

	err := conectar.Db.QueryRow(`
		SELECT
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
		WHERE idVehiculo = ?
	`, id).Scan(
		&dbPlaca,
		&dbTonelaje,
		&dbMarca,
		&dbTarjeta,
		&dbColor,
		&dbEstado,
		&dbModelo,
		&dbObs,
		&dbTipo,
	)

	if err != nil {

		fmt.Println("ERROR OBTENIENDO VEHÍCULO:", err)

		http.Error(w, "Error al obtener vehículo", http.StatusInternalServerError)
		return
	}

	//===============================
	// COMPLETAR CAMPOS VACÍOS
	//===============================

	if placa == "" {
		placa = dbPlaca
	}

	if tonelaje == "" {
		tonelaje = dbTonelaje
	}

	if marca == "" {
		marca = dbMarca
	}

	if tarjeta == "" {
		tarjeta = dbTarjeta
	}

	if color == "" {
		color = dbColor
	}

	if estado == "" {
		estado = dbEstado
	}

	if modelo == "" {
		modelo = dbModelo
	}

	if observaciones == "" {
		observaciones = dbObs
	}

	if tipo == "" {
		tipo = dbTipo
	}

	//===============================
	// ACTUALIZAR VEHÍCULO
	//===============================

	_, err = conectar.Db.Exec(`
		UPDATE vehiculos
		SET
			placa = ?,
			tonelaje = ?,
			marca = ?,
			tarjetacirculacion = ?,
			color = ?,
			estado = ?,
			modelo = ?,
			observaciones = ?,
			tipo = ?
		WHERE idVehiculo = ?
	`,
		placa,
		tonelaje,
		marca,
		tarjeta,
		color,
		estado,
		modelo,
		observaciones,
		tipo,
		id,
	)

	if err != nil {

		fmt.Println("ERROR ACTUALIZANDO VEHÍCULO:", err)

		http.Error(w, "Error al actualizar vehículo", http.StatusInternalServerError)
		return
	}

	//===============================
	// RESPUESTA
	//===============================

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(map[string]interface{}{
		"ok":      true,
		"mensaje": "Vehículo actualizado correctamente.",
	})
}

func ObtenerVehiculo(w http.ResponseWriter, r *http.Request) {

	id := r.URL.Query().Get("id")

	row := conectar.Db.QueryRow(`
		SELECT placa, tonelaje, marca, tarjetacirculacion, color, estado, modelo, observaciones, tipo
		FROM vehiculos
		WHERE idVehiculo = ?`, id)

	var v struct {
		Placa, Tonelaje, Marca, Tarjeta, Color, Estado, Modelo, Observaciones, Tipo string
	}

	err := row.Scan(
		&v.Placa, &v.Tonelaje, &v.Marca, &v.Tarjeta,
		&v.Color, &v.Estado, &v.Modelo, &v.Observaciones, &v.Tipo,
	)

	if err != nil {
		http.Error(w, "Error", 500)
		return
	}

	json.NewEncoder(w).Encode(v)
}
