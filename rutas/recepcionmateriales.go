package rutas

import (
	"Ecoplanet/conectar"
	"Ecoplanet/utilidades"
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"time"
)

func Recepciones(w http.ResponseWriter, r *http.Request) {

	data, err := datosBase(w, r)

	if err != nil {
		return
	}

	// =========================
	// PROVEEDORES
	// =========================

	rowsProveedores, err := conectar.Db.Query(`
		SELECT
			id,
			nombre
		FROM proveedores
		WHERE estado = 'activo'
		ORDER BY nombre
	`)

	if err != nil {
		fmt.Println("Error proveedores:", err)
		http.Error(w, "Error al cargar proveedores", http.StatusInternalServerError)
		return
	}

	type Proveedor struct {
		Id     int
		Nombre string
	}

	var proveedores []Proveedor

	for rowsProveedores.Next() {

		var p Proveedor

		err := rowsProveedores.Scan(
			&p.Id,
			&p.Nombre,
		)

		if err != nil {
			fmt.Println("Error al leer proveedor:", err)
			rowsProveedores.Close()
			http.Error(w, "Error al leer proveedores", http.StatusInternalServerError)
			return
		}

		proveedores = append(proveedores, p)
	}

	if err := rowsProveedores.Err(); err != nil {
		fmt.Println("Error recorriendo proveedores:", err)
		rowsProveedores.Close()
		http.Error(w, "Error al leer proveedores", http.StatusInternalServerError)
		return
	}

	rowsProveedores.Close()

	data["proveedors"] = proveedores

	// =========================
	// VEHÍCULOS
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
		fmt.Println("Error vehículos:", err)
		http.Error(w, "Error vehículos", http.StatusInternalServerError)
		return
	}

	type Vehiculo struct {
		Id    int
		Placa string
	}

	var vehiculos []Vehiculo

	for rowsVehiculos.Next() {

		var v Vehiculo

		if err := rowsVehiculos.Scan(&v.Id, &v.Placa); err != nil {
			fmt.Println("Error leyendo vehículo:", err)
			rowsVehiculos.Close()
			http.Error(w, "Error leyendo vehículos", http.StatusInternalServerError)
			return
		}

		vehiculos = append(vehiculos, v)
	}

	if err := rowsVehiculos.Err(); err != nil {
		fmt.Println(err)
		rowsVehiculos.Close()
		http.Error(w, "Error recorriendo vehículos", http.StatusInternalServerError)
		return
	}

	rowsVehiculos.Close()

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
		fmt.Println("Error pilotos:", err)
		http.Error(w, "Error pilotos", http.StatusInternalServerError)
		return
	}

	type Piloto struct {
		Id     int
		Nombre string
	}

	var pilotos []Piloto

	for rowsPilotos.Next() {

		var p Piloto

		if err := rowsPilotos.Scan(&p.Id, &p.Nombre); err != nil {
			fmt.Println("Error leyendo piloto:", err)
			rowsPilotos.Close()
			http.Error(w, "Error leyendo pilotos", http.StatusInternalServerError)
			return
		}

		pilotos = append(pilotos, p)
	}

	if err := rowsPilotos.Err(); err != nil {
		fmt.Println(err)
		rowsPilotos.Close()
		http.Error(w, "Error recorriendo pilotos", http.StatusInternalServerError)
		return
	}

	rowsPilotos.Close()

	data["pilotos"] = pilotos

	// =========================
	// FILTROS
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
	// RECEPCIONES
	// =========================

	rowsRecepciones, err := conectar.Db.Query(`
		SELECT
			r.id,
			p.nombre,
			s.nombreSucursal,
			DATE_FORMAT(r.fecha, '%d/%m/%Y %H:%i'),
			u.nombreusuario,
			r.estado
		FROM recepciones r

		INNER JOIN proveedores p
			ON r.idProveedor = p.id

		INNER JOIN sucursalesproveedores s
			ON r.idSucursal = s.idSucursal

		INNER JOIN usuario u
			ON r.elaborado_por = u.idusuario

		WHERE DATE(r.fecha) BETWEEN ? AND ?

		ORDER BY r.id DESC
	`, inicio, fin)

	if err != nil {
		fmt.Println("Error recepciones:", err)
		http.Error(w, "Error recepciones", http.StatusInternalServerError)
		return
	}

	type Recepcion struct {
		Id        int
		Proveedor string
		Sucursal  string
		Fecha     string
		Usuario   string
		Estado    string
	}

	var recepciones []Recepcion

	for rowsRecepciones.Next() {

		var rec Recepcion

		if err := rowsRecepciones.Scan(
			&rec.Id,
			&rec.Proveedor,
			&rec.Sucursal,
			&rec.Fecha,
			&rec.Usuario,
			&rec.Estado,
		); err != nil {

			fmt.Println("Error leyendo recepción:", err)
			rowsRecepciones.Close()
			http.Error(w, "Error leyendo recepciones", http.StatusInternalServerError)
			return
		}

		recepciones = append(recepciones, rec)
	}

	if err := rowsRecepciones.Err(); err != nil {
		fmt.Println(err)
		rowsRecepciones.Close()
		http.Error(w, "Error recorriendo recepciones", http.StatusInternalServerError)
		return
	}

	rowsRecepciones.Close()

	data["recepciones"] = recepciones

	// =========================
	// TEMPLATE
	// =========================

	tpl := template.Must(template.ParseFiles(
		"templates/principal/recepciones.html",
		menuOpciones,
		layoutBase,
	))

	err = tpl.ExecuteTemplate(w, "layout", data)

	if err != nil {
		fmt.Println("Error template:", err)
		http.Error(w, "Error template", http.StatusInternalServerError)
		return
	}
}

func GuardarRecepcion(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {

		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	type Producto struct {
		Id       string  `json:"id"`
		Codigo   string  `json:"codigo"`
		Nombre   string  `json:"nombre"`
		Alias    string  `json:"alias"`
		Unidad   string  `json:"unidad"`
		Cantidad float64 `json:"cantidad"`
		Precio   float64 `json:"precio"`
	}

	type Request struct {
		Proveedor     string     `json:"proveedor"`
		Sucursal      string     `json:"sucursal"`
		Vehiculo      string     `json:"vehiculo"`
		Piloto        string     `json:"piloto"`
		Fecha         string     `json:"fecha"`
		Observaciones string     `json:"observaciones"`
		Detalle       []Producto `json:"detalle"`
	}

	var req Request

	err := json.NewDecoder(r.Body).Decode(&req)

	if err != nil {

		http.Error(w, "Error JSON", http.StatusBadRequest)
		return
	}

	if len(req.Detalle) == 0 {

		http.Error(w, "No hay productos", http.StatusBadRequest)
		return
	}

	if req.Fecha == "" {

		http.Error(w, "Fecha requerida", http.StatusBadRequest)
		return
	}

	usuarioID, _ := utilidades.RetornarLogin(r)

	tx, err := conectar.Db.Begin()

	if err != nil {

		http.Error(w, "Error transacción", http.StatusInternalServerError)
		return
	}

	//=========================================
	// INSERT RECEPCION
	//=========================================

	resultado, err := tx.Exec(`
		INSERT INTO recepciones
		(
			idProveedor,
			idSucursal,
			idVehiculo,
			idPiloto,
			fecha,
			elaborado_por,
			observaciones
		)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`,
		req.Proveedor,
		req.Sucursal,
		req.Vehiculo,
		req.Piloto,
		req.Fecha,
		usuarioID,
		req.Observaciones,
	)

	if err != nil {

		tx.Rollback()

		fmt.Println(err)

		http.Error(w, "Error insert recepción", http.StatusInternalServerError)
		return
	}

	idInsertado, err := resultado.LastInsertId()

	if err != nil {

		tx.Rollback()

		http.Error(w, "Error ID recepción", http.StatusInternalServerError)
		return
	}

	idRecepcion := int(idInsertado)

	//=========================================
	// DETALLE
	//=========================================

	stmt, err := tx.Prepare(`
		INSERT INTO detalle_recepciones
		(
			idRecepcion,
			idProductoProveedor,
			codigoProducto,
			nombreProducto,
			aliasProducto,
			unidadMedida,
			cantidad,
			precio,
			total
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`)

	if err != nil {

		tx.Rollback()

		http.Error(w, "Error prepare detalle", http.StatusInternalServerError)
		return
	}

	defer stmt.Close()

	for _, p := range req.Detalle {

		total := p.Cantidad * p.Precio

		_, err = stmt.Exec(
			idRecepcion,
			p.Id,
			p.Codigo,
			p.Nombre,
			p.Alias,
			p.Unidad,
			p.Cantidad,
			p.Precio,
			total,
		)

		if err != nil {

			tx.Rollback()

			fmt.Println(err)

			http.Error(w, "Error insert detalle", http.StatusInternalServerError)
			return
		}
	}

	err = tx.Commit()

	if err != nil {

		http.Error(w, "Error commit", http.StatusInternalServerError)
		return
	}

	//=========================================
	// RESPUESTA
	//=========================================

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"id":      idRecepcion,
	})
}

func DetalleRecepcion(w http.ResponseWriter, r *http.Request) {

	id := r.URL.Query().Get("id")

	rows, err := conectar.Db.Query(`
		SELECT
			codigoProducto,
			nombreProducto,
			aliasProducto,
			unidadMedida,
			cantidad,
			precio,
			total
		FROM detalle_recepciones
		WHERE idRecepcion = ?
	`, id)

	if err != nil {

		http.Error(w, "Error detalle", http.StatusInternalServerError)
		return
	}

	defer rows.Close()

	type Detalle struct {
		Codigo   string  `json:"codigo"`
		Nombre   string  `json:"nombre"`
		Alias    string  `json:"alias"`
		Unidad   string  `json:"unidad"`
		Cantidad float64 `json:"cantidad"`
		Precio   float64 `json:"precio"`
		Total    float64 `json:"total"`
	}

	var detalle []Detalle

	for rows.Next() {

		var d Detalle

		err := rows.Scan(
			&d.Codigo,
			&d.Nombre,
			&d.Alias,
			&d.Unidad,
			&d.Cantidad,
			&d.Precio,
			&d.Total,
		)

		if err != nil {

			fmt.Println(err)
			continue
		}

		detalle = append(detalle, d)
	}

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(detalle)
}

func ObtenerSucursalesProveedor(w http.ResponseWriter, r *http.Request) {

	idProveedor := r.URL.Query().Get("id")

	if idProveedor == "" {
		http.Error(w, "Proveedor no especificado", http.StatusBadRequest)
		return
	}

	rows, err := conectar.Db.Query(`
		SELECT
			idSucursal,
			nombreSucursal
		FROM sucursalesproveedores
		WHERE idProveedor = ?
		ORDER BY nombreSucursal
	`, idProveedor)

	if err != nil {
		fmt.Println("Error al obtener sucursales:", err)
		http.Error(w, "Error al consultar sucursales", http.StatusInternalServerError)
		return
	}

	defer rows.Close()

	type Sucursal struct {
		ID     int    `json:"id"`
		Nombre string `json:"nombre"`
	}

	var sucursales []Sucursal

	for rows.Next() {

		var s Sucursal

		if err := rows.Scan(&s.ID, &s.Nombre); err != nil {
			fmt.Println("Error leyendo sucursal:", err)
			http.Error(w, "Error al leer sucursales", http.StatusInternalServerError)
			return
		}

		sucursales = append(sucursales, s)
	}

	if err := rows.Err(); err != nil {
		fmt.Println("Error recorriendo sucursales:", err)
		http.Error(w, "Error al obtener sucursales", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(sucursales)
}

/*func AnularRecepcion(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	//===============================
	// DATOS RECIBIDOS
	//===============================

	id := r.FormValue("id")
	usuario := strings.TrimSpace(r.FormValue("usuario"))
	password := r.FormValue("password")
	motivo := strings.TrimSpace(r.FormValue("motivo"))

	if id == "" {

		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}

	//===============================
	// VALIDAR AUTORIZACIÓN
	//===============================

	if !ValidarAutorizacionCompra(usuario, password, 21) {

		w.Header().Set("Content-Type", "application/json")

		json.NewEncoder(w).Encode(map[string]interface{}{
			"ok":      false,
			"mensaje": "Usuario o contraseña incorrectos, o no posee permisos.",
		})

		return
	}

	//===============================
	// OBTENER USUARIO QUE ANULA
	//===============================

	idUsuarioAnula, err := ObtenerIDUsuario(usuario)

	if err != nil {

		http.Error(w, "No se pudo obtener el usuario", http.StatusInternalServerError)
		return
	}

	//===============================
	// ANULAR RECEPCIÓN
	//===============================

	_, err = conectar.Db.Exec(`
		UPDATE recepciones
		SET
			estado = 'anulado',
			anulado_por = ?,
			fecha_anulado = NOW(),
			observaciones = CONCAT(
				IFNULL(observaciones,''),
				CASE
					WHEN ? <> '' THEN CONCAT('\n\nMotivo de anulación: ', ?)
					ELSE ''
				END
			)
		WHERE id = ?
	`,
		idUsuarioAnula,
		motivo,
		motivo,
		id,
	)

	if err != nil {

		fmt.Println(err)

		http.Error(w, "Error al anular recepción", http.StatusInternalServerError)
		return
	}

	//===============================
	// RESPUESTA
	//===============================

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(map[string]interface{}{
		"ok":      true,
		"mensaje": "Recepción anulada correctamente.",
	})
}*/
