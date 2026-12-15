package rutas

import (
	"Ecoplanet/conectar"
	"Ecoplanet/utilidades"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/jung-kurt/gofpdf"
)

func ObtenerProductosDespacho(w http.ResponseWriter, r *http.Request) {

	idSucursal := r.URL.Query().Get("idSucursal")

	if idSucursal == "" {

		http.Error(w, "Sucursal requerida", http.StatusBadRequest)
		return
	}

	rows, err := conectar.Db.Query(`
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
	`, idSucursal)

	if err != nil {

		fmt.Println(err)

		http.Error(w, "Error productos", http.StatusInternalServerError)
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

func PDFDespacho(w http.ResponseWriter, r *http.Request) {

	id := r.URL.Query().Get("id")

	if id == "" {

		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}

	// =========================
	// ENCABEZADO
	// =========================

	type Encabezado struct {
		ID       int
		Fecha    string
		Cliente  string
		Sucursal string
		Piloto   string
		Vehiculo string
		Usuario  string
		Estado   string
	}

	var e Encabezado

	query := `
		SELECT
			d.id,
			DATE_FORMAT(d.fecha, '%d/%m/%Y %H:%i'),
			c.nombre,
			s.nombreSucursal,
			IFNULL(p.nombre, ''),
			IFNULL(v.placa, ''),
			u.nombreusuario,
			d.estado
		FROM despachos d

		INNER JOIN clientes c
			ON d.idCliente = c.id

		INNER JOIN sucursalesclientes s
			ON d.idSucursal = s.idSucursal

		LEFT JOIN pilotos p
			ON d.idPiloto = p.id

		LEFT JOIN vehiculos v
			ON d.idVehiculo = v.idVehiculo

		INNER JOIN usuario u
			ON d.elaborado_por = u.idusuario

		WHERE d.id = ?
	`

	err := conectar.Db.QueryRow(query, id).Scan(
		&e.ID,
		&e.Fecha,
		&e.Cliente,
		&e.Sucursal,
		&e.Piloto,
		&e.Vehiculo,
		&e.Usuario,
		&e.Estado,
	)

	if err != nil {

		fmt.Println(err)

		http.Error(w, "Error encabezado", http.StatusInternalServerError)
		return
	}

	// =========================
	// DETALLE
	// =========================

	rows, err := conectar.Db.Query(`
		SELECT
			nombreProducto,
			unidadMedida,
			cantidad
		FROM detalle_despachos
		WHERE idDespacho = ?
	`, id)

	if err != nil {

		http.Error(w, "Error detalle", http.StatusInternalServerError)
		return
	}

	defer rows.Close()

	type Detalle struct {
		Nombre   string
		Unidad   string
		Cantidad float64
	}

	var detalle []Detalle

	for rows.Next() {

		var d Detalle

		rows.Scan(
			&d.Nombre,
			&d.Unidad,
			&d.Cantidad,
		)

		detalle = append(detalle, d)
	}

	// =========================
	// PDF
	// =========================

	pdf := gofpdf.New("P", "mm", "Letter", "")

	pdf.SetMargins(10, 10, 10)

	pdf.SetAutoPageBreak(false, 0)

	pdf.AddPage()

	// =========================
	// LOGO
	// =========================

	logo := "public/img/ecoplanetlogo.png"

	pdf.Image(
		logo,
		10,
		10,
		28,
		0,
		false,
		"",
		0,
		"",
	)

	// =========================
	// TITULOS
	// =========================

	pdf.SetFont("Arial", "B", 15)

	pdf.CellFormat(
		0,
		7,
		"RECICLADORA ECOPLANET DE GUATEMALA S.A",
		"",
		1,
		"C",
		false,
		0,
		"",
	)

	pdf.SetFont("Arial", "B", 12)

	pdf.CellFormat(
		0,
		6,
		"DESPACHO DE MATERIALES",
		"",
		1,
		"C",
		false,
		0,
		"",
	)

	pdf.Ln(3)

	// =========================
	// CORRELATIVO
	// =========================

	pdf.SetFont("Arial", "B", 13)

	pdf.CellFormat(
		0,
		7,
		fmt.Sprintf("DSP-%06d", e.ID),
		"",
		1,
		"R",
		false,
		0,
		"",
	)

	pdf.Ln(2)

	// =========================
	// DATOS
	// =========================

	pdf.SetFont("Arial", "B", 10)

	pdf.Cell(28, 6, "Fecha:")

	pdf.SetFont("Arial", "", 10)

	pdf.Cell(70, 6, e.Fecha)

	pdf.Ln(6)

	pdf.SetFont("Arial", "B", 10)

	pdf.Cell(28, 6, "Cliente:")

	pdf.SetFont("Arial", "", 10)

	pdf.Cell(120, 6, e.Cliente)

	pdf.Ln(6)

	pdf.SetFont("Arial", "B", 10)

	pdf.Cell(28, 6, "Sucursal:")

	pdf.SetFont("Arial", "", 10)

	pdf.Cell(70, 6, e.Sucursal)

	pdf.Ln(6)

	pdf.SetFont("Arial", "B", 10)

	pdf.Cell(28, 6, "Piloto:")

	pdf.SetFont("Arial", "", 10)

	pdf.Cell(70, 6, e.Piloto)

	pdf.SetFont("Arial", "B", 10)

	pdf.Cell(28, 6, "Vehiculo:")

	pdf.SetFont("Arial", "", 10)

	pdf.Cell(40, 6, e.Vehiculo)

	pdf.Ln(10)

	// =========================
	// TABLA HEADER
	// =========================

	pdf.SetFillColor(76, 175, 80)

	pdf.SetTextColor(255, 255, 255)

	pdf.SetFont("Arial", "B", 10)

	pdf.CellFormat(120, 8, "PRODUCTO", "1", 0, "C", true, 0, "")
	pdf.CellFormat(35, 8, "UNIDAD", "1", 0, "C", true, 0, "")
	pdf.CellFormat(30, 8, "CANTIDAD", "1", 1, "C", true, 0, "")

	// =========================
	// DETALLE RAPIDO
	// =========================

	pdf.SetTextColor(0, 0, 0)

	pdf.SetFont("Arial", "", 10)

	for _, d := range detalle {

		pdf.CellFormat(
			120,
			7,
			d.Nombre,
			"1",
			0,
			"L",
			false,
			0,
			"",
		)

		pdf.CellFormat(
			35,
			7,
			d.Unidad,
			"1",
			0,
			"C",
			false,
			0,
			"",
		)

		pdf.CellFormat(
			30,
			7,
			fmt.Sprintf("%.2f", d.Cantidad),
			"1",
			1,
			"C",
			false,
			0,
			"",
		)
	}

	// =========================
	// DOCUMENTO ANULADO
	// =========================

	if e.Estado == "anulado" {

		pdf.Ln(6)

		pdf.SetFont("Arial", "B", 14)

		pdf.SetTextColor(220, 38, 38)

		pdf.CellFormat(
			0,
			10,
			"DOCUMENTO ANULADO",
			"",
			1,
			"C",
			false,
			0,
			"",
		)

		pdf.SetTextColor(0, 0, 0)
	}

	// =========================
	// FIRMAS
	// =========================

	pdf.Ln(25)

	yFirmas := pdf.GetY()

	pdf.Line(25, yFirmas, 90, yFirmas)
	pdf.Line(120, yFirmas, 185, yFirmas)

	pdf.Ln(2)

	pdf.SetFont("Arial", "B", 10)

	pdf.CellFormat(
		95,
		8,
		"QUIEN DESPACHA",
		"",
		0,
		"C",
		false,
		0,
		"",
	)

	pdf.CellFormat(
		95,
		8,
		"QUIEN RECIBE",
		"",
		1,
		"C",
		false,
		0,
		"",
	)

	pdf.SetFont("Arial", "", 9)

	pdf.CellFormat(
		95,
		6,
		e.Usuario,
		"",
		0,
		"C",
		false,
		0,
		"",
	)

	pdf.CellFormat(
		95,
		6,
		"",
		"",
		1,
		"C",
		false,
		0,
		"",
	)

	// =========================
	// SELLO
	// =========================

	pdf.Ln(10)

	x := 150.0
	y := pdf.GetY()

	pdf.Rect(
		x,
		y,
		40,
		25,
		"D",
	)

	pdf.SetXY(x, y+9)

	pdf.SetFont("Arial", "B", 10)

	pdf.CellFormat(
		40,
		5,
		"SELLO",
		"",
		0,
		"C",
		false,
		0,
		"",
	)

	// =========================
	// OUTPUT
	// =========================

	w.Header().Set(
		"Content-Type",
		"application/pdf",
	)

	w.Header().Set(
		"Content-Disposition",
		fmt.Sprintf(
			"inline; filename=DSP_%06d.pdf",
			e.ID,
		),
	)

	err = pdf.Output(w)

	if err != nil {

		fmt.Println(err)

		http.Error(w, "Error PDF", http.StatusInternalServerError)
		return
	}
}

// ===============================
// GUARDAR DESPACHO
// ===============================

func GuardarDespacho(w http.ResponseWriter, r *http.Request) {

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
		Cliente       string     `json:"cliente"`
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

	// =========================
	// INSERT DESPACHO
	// =========================

	resultado, err := tx.Exec(`
		INSERT INTO despachos
		(
			idCliente,
			idSucursal,
			idVehiculo,
			idPiloto,
			fecha,
			elaborado_por,
			observaciones
		)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`,
		req.Cliente,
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

		http.Error(w, "Error insert despacho", http.StatusInternalServerError)
		return
	}

	idInsertado, err := resultado.LastInsertId()

	if err != nil {

		tx.Rollback()

		http.Error(w, "Error ID despacho", http.StatusInternalServerError)
		return
	}

	idDespacho := int(idInsertado)

	// =========================
	// DETALLE
	// =========================

	stmt, err := tx.Prepare(`
		INSERT INTO detalle_despachos
		(
			idDespacho,
			idProductoCliente,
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
			idDespacho,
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

	// =========================
	// RESPUESTA JSON
	// =========================

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"id":      idDespacho,
	})
}

// ===============================
// DETALLE DESPACHO
// ===============================

func DetalleDespacho(w http.ResponseWriter, r *http.Request) {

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
		FROM detalle_despachos
		WHERE idDespacho = ?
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

		rows.Scan(
			&d.Codigo,
			&d.Nombre,
			&d.Alias,
			&d.Unidad,
			&d.Cantidad,
			&d.Precio,
			&d.Total,
		)

		detalle = append(detalle, d)
	}

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(detalle)
}

// ===============================
// ANULAR DESPACHO
// ===============================

func AnularDespacho(w http.ResponseWriter, r *http.Request) {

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

	if !ValidarAutorizacionCompra(usuario, password, 18) {

		w.Header().Set("Content-Type", "application/json")

		json.NewEncoder(w).Encode(map[string]interface{}{
			"ok":      false,
			"mensaje": "Usuario o contraseña incorrectos, o no posee permisos.",
		})

		return
	}

	//===============================
	// ANULAR DESPACHO
	//===============================

	_, err := conectar.Db.Exec(`
		UPDATE despachos
		SET
			estado = 'anulado',
			observaciones = CONCAT(
				IFNULL(observaciones,''),
				CASE
					WHEN ? <> '' THEN CONCAT('\n\nMotivo de anulación: ', ?)
					ELSE ''
				END
			)
		WHERE id = ?
	`,
		motivo,
		motivo,
		id,
	)

	if err != nil {

		http.Error(w, "Error al anular despacho", http.StatusInternalServerError)
		return
	}

	//===============================
	// RESPUESTA
	//===============================

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(map[string]interface{}{
		"ok":      true,
		"mensaje": "Despacho anulado correctamente.",
	})
}
