package rutas

import (
	"Ecoplanet/conectar"
	"Ecoplanet/modelos"
	"fmt"
	"html/template"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	"github.com/jung-kurt/gofpdf"
)

func OrdenCompra(w http.ResponseWriter, r *http.Request) {

	// Obtener datos base
	data, err := datosBase(w, r)
	if err != nil {
		return
	}

	// Obtener órdenes de compra
	ordenes, err := ObtenerOrdenesCompra()
	if err != nil {
		http.Error(w, "Error al obtener órdenes de compra", http.StatusInternalServerError)
		return
	}

	// Enviar datos al template
	data["ordenes"] = ordenes

	// Renderizar template
	tpl := template.Must(template.ParseFiles(
		"templates/principal/orden_compra.html",
		menuOpciones,
		layoutBase,
	))

	err = tpl.ExecuteTemplate(w, "layout", data)
	if err != nil {
		fmt.Println("❌ ERROR RENDER ORDEN DE COMPRA:", err)
	}
}

// ============================================================
// OBTENER ÓRDENES DE COMPRA
// ============================================================

func ObtenerOrdenesCompra() ([]modelos.OrdenCompra, error) {

	rows, err := conectar.Db.Query(`
		SELECT
			id,
			numero_oc,
			fecha_emision,
			proveedor_nombre,
			total,
			estado,
			usuario_creacion,
			fecha_creacion
		FROM ordenes_compra
		ORDER BY id DESC
	`)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var ordenes []modelos.OrdenCompra

	for rows.Next() {

		var oc modelos.OrdenCompra

		err := rows.Scan(
			&oc.IDOrdenCompra,
			&oc.NumeroOC,
			&oc.FechaEmision,
			&oc.ProveedorNombre,
			&oc.Total,
			&oc.Estado,
			&oc.UsuarioCreacion,
			&oc.FechaCreacion,
		)

		if err != nil {
			return nil, err
		}

		ordenes = append(ordenes, oc)
	}

	return ordenes, nil
}

func GuardarOrdenCompra(w http.ResponseWriter, r *http.Request) {

	// ============================================================
	// OBTENER USUARIO LOGUEADO
	// ============================================================

	idUsuario := ObtenerIDUsuario(r)

	if idUsuario == 0 {
		http.Error(
			w,
			"No autorizado",
			http.StatusUnauthorized,
		)
		return
	}

	// ============================================================
	// LEER DATOS GENERALES
	// ============================================================

	numeroOC := r.FormValue("numeroOC")
	fechaEmision := r.FormValue("fechaEmision")
	fechaRequerida := r.FormValue("fechaRequerida")

	proveedorNombre := r.FormValue("proveedorNombre")
	proveedorNIT := r.FormValue("proveedorNIT")
	proveedorDireccion := r.FormValue("proveedorDireccion")
	proveedorContacto := r.FormValue("proveedorContacto")
	proveedorTelefono := r.FormValue("proveedorTelefono")
	proveedorCorreo := r.FormValue("proveedorCorreo")

	banco := r.FormValue("banco")
	numeroCuenta := r.FormValue("numeroCuenta")
	tipoCuenta := r.FormValue("tipoCuenta")

	condicionPago := r.FormValue("condicionPago")
	moneda := r.FormValue("moneda")

	observaciones := r.FormValue("observaciones")

	// ============================================================
	// VALIDACIONES
	// ============================================================

	if fechaEmision == "" {
		http.Error(
			w,
			"La fecha de emisión es obligatoria",
			http.StatusBadRequest,
		)
		return
	}

	if proveedorNombre == "" {
		http.Error(
			w,
			"El proveedor es obligatorio",
			http.StatusBadRequest,
		)
		return
	}

	// ============================================================
	// GENERAR NUMERO DE OC
	// ============================================================

	if numeroOC == "" {

		var ultimoID int

		err := conectar.Db.QueryRow(`
			SELECT COALESCE(MAX(id), 0)
			FROM ordenes_compra
		`).Scan(&ultimoID)

		if err != nil {
			fmt.Println("ERROR OBTENIENDO CORRELATIVO:", err)

			http.Error(
				w,
				"Error generando número de OC",
				http.StatusInternalServerError,
			)

			return
		}

		numeroOC = fmt.Sprintf(
			"OC-%06d",
			ultimoID+1,
		)
	}

	// ============================================================
	// RECIBIR TOTALES
	// ============================================================

	subtotal, err := strconv.ParseFloat(
		r.FormValue("subtotal"),
		64,
	)

	if err != nil {
		subtotal = 0
	}

	descuento, err := strconv.ParseFloat(
		r.FormValue("descuento"),
		64,
	)

	if err != nil {
		descuento = 0
	}

	iva, err := strconv.ParseFloat(
		r.FormValue("iva"),
		64,
	)

	if err != nil {
		iva = 0
	}

	total, err := strconv.ParseFloat(
		r.FormValue("total"),
		64,
	)

	if err != nil {
		total = 0
	}

	// ============================================================
	// INICIAR TRANSACCION
	// ============================================================

	tx, err := conectar.Db.Begin()

	if err != nil {

		fmt.Println("ERROR BEGIN:", err)

		http.Error(
			w,
			"Error iniciando transacción",
			http.StatusInternalServerError,
		)

		return
	}

	defer tx.Rollback()

	// ============================================================
	// INSERTAR ENCABEZADO
	// ============================================================

	resultado, err := tx.Exec(`
		INSERT INTO ordenes_compra (
			numero_oc,
			fecha_emision,
			fecha_requerida,

			proveedor_nombre,
			proveedor_nit,
			proveedor_direccion,
			proveedor_contacto,
			proveedor_telefono,
			proveedor_correo,

			banco,
			numero_cuenta,
			tipo_cuenta,

			condicion_pago,
			moneda,

			subtotal,
			descuento,
			iva,
			total,

			observaciones,
			estado,

			usuario_creacion
		)
		VALUES (
			?,
			?,
			NULLIF(?, ''),

			?,
			?,
			?,
			?,
			?,
			?,

			?,
			?,
			?,

			?,
			?,

			?,
			?,
			?,
			?,

			?,
			'BORRADOR',

			?
		)
	`,
		numeroOC,
		fechaEmision,
		fechaRequerida,

		proveedorNombre,
		proveedorNIT,
		proveedorDireccion,
		proveedorContacto,
		proveedorTelefono,
		proveedorCorreo,

		banco,
		numeroCuenta,
		tipoCuenta,

		condicionPago,
		moneda,

		subtotal,
		descuento,
		iva,
		total,

		observaciones,

		idUsuario,
	)

	if err != nil {

		fmt.Println("ERROR INSERT OC:", err)

		http.Error(
			w,
			"Error al guardar la orden de compra",
			http.StatusInternalServerError,
		)

		return
	}

	// ============================================================
	// OBTENER ID DE LA OC
	// ============================================================

	idOC, err := resultado.LastInsertId()

	if err != nil {

		fmt.Println("ERROR ID OC:", err)

		http.Error(
			w,
			"Error obteniendo ID de la orden",
			http.StatusInternalServerError,
		)

		return
	}

	// ============================================================
	// DETALLE
	// ============================================================

	descripciones := r.Form["descripcion[]"]
	cantidades := r.Form["cantidad[]"]
	unidades := r.Form["unidadMedida[]"]
	precios := r.Form["precioUnitario[]"]
	descuentos := r.Form["descuento[]"]

	if len(descripciones) == 0 {

		http.Error(
			w,
			"La orden debe contener al menos una línea",
			http.StatusBadRequest,
		)

		return
	}

	// ============================================================
	// INSERTAR DETALLE
	// ============================================================

	for i := range descripciones {

		cantidad := 0.0
		precio := 0.0
		descuentoLinea := 0.0

		if i < len(cantidades) {
			cantidad, _ = strconv.ParseFloat(
				cantidades[i],
				64,
			)
		}

		if i < len(precios) {
			precio, _ = strconv.ParseFloat(
				precios[i],
				64,
			)
		}

		if i < len(descuentos) {
			descuentoLinea, _ = strconv.ParseFloat(
				descuentos[i],
				64,
			)
		}

		subtotalLinea :=
			cantidad * precio

		totalLinea :=
			subtotalLinea - descuentoLinea

		if totalLinea < 0 {
			totalLinea = 0
		}

		unidad := ""

		if i < len(unidades) {
			unidad = unidades[i]
		}

		_, err = tx.Exec(`
			INSERT INTO detalle_orden_compra (
				orden_compra_id,
				descripcion,
				cantidad,
				unidad_medida,
				precio_unitario,
				descuento,
				subtotal,
				total
			)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		`,
			idOC,
			descripciones[i],
			cantidad,
			unidad,
			precio,
			descuentoLinea,
			subtotalLinea,
			totalLinea,
		)

		if err != nil {

			fmt.Println(
				"ERROR INSERT DETALLE:",
				err,
			)

			http.Error(
				w,
				"Error guardando detalle de la orden",
				http.StatusInternalServerError,
			)

			return
		}

	}

	// ============================================================
	// COMMIT
	// ============================================================

	err = tx.Commit()

	if err != nil {

		fmt.Println("ERROR COMMIT:", err)

		http.Error(
			w,
			"Error confirmando la orden de compra",
			http.StatusInternalServerError,
		)

		return
	}

	// ============================================================
	// GENERAR PDF
	// ============================================================

	err = GenerarPDFOrdenCompra(
		w,
		idOC,
	)

	if err != nil {

		fmt.Println(
			"ERROR GENERANDO PDF:",
			err,
		)

		http.Error(
			w,
			"OC guardada, pero ocurrió un error generando el PDF",
			http.StatusInternalServerError,
		)

		return
	}

}

// ============================================================
// GENERAR PDF DE ORDEN DE COMPRA
// ============================================================

func GenerarPDFOrdenCompra(w http.ResponseWriter, idOC int64) error {

	// ============================================================
	// DATOS DE LA ORDEN
	// ============================================================

	var (
		numeroOC           string
		fechaEmision       string
		fechaRequerida     string
		proveedorNombre    string
		proveedorNIT       string
		proveedorDireccion string
		proveedorContacto  string
		proveedorTelefono  string
		proveedorCorreo    string
		banco              string
		numeroCuenta       string
		tipoCuenta         string
		condicionPago      string
		moneda             string
		subtotal           float64
		descuento          float64
		iva                float64
		total              float64
		observaciones      string
		estado             string
	)

	err := conectar.Db.QueryRow(`
		SELECT
			numero_oc,
			DATE_FORMAT(fecha_emision, '%d/%m/%Y'),
			IFNULL(DATE_FORMAT(fecha_requerida, '%d/%m/%Y'), ''),
			IFNULL(proveedor_nombre, ''),
			IFNULL(proveedor_nit, ''),
			IFNULL(proveedor_direccion, ''),
			IFNULL(proveedor_contacto, ''),
			IFNULL(proveedor_telefono, ''),
			IFNULL(proveedor_correo, ''),
			IFNULL(banco, ''),
			IFNULL(numero_cuenta, ''),
			IFNULL(tipo_cuenta, ''),
			IFNULL(condicion_pago, ''),
			IFNULL(moneda, 'GTQ'),
			IFNULL(subtotal, 0),
			IFNULL(descuento, 0),
			IFNULL(iva, 0),
			IFNULL(total, 0),
			IFNULL(observaciones, ''),
			estado
		FROM ordenes_compra
		WHERE id = ?
	`, idOC).Scan(
		&numeroOC,
		&fechaEmision,
		&fechaRequerida,
		&proveedorNombre,
		&proveedorNIT,
		&proveedorDireccion,
		&proveedorContacto,
		&proveedorTelefono,
		&proveedorCorreo,
		&banco,
		&numeroCuenta,
		&tipoCuenta,
		&condicionPago,
		&moneda,
		&subtotal,
		&descuento,
		&iva,
		&total,
		&observaciones,
		&estado,
	)

	if err != nil {
		return err
	}

	// ============================================================
	// DETALLE
	// ============================================================

	rows, err := conectar.Db.Query(`
		SELECT
			descripcion,
			cantidad,
			unidad_medida,
			precio_unitario,
			descuento,
			subtotal,
			total
		FROM detalle_orden_compra
		WHERE orden_compra_id = ?
		ORDER BY id ASC
	`, idOC)

	if err != nil {
		return err
	}

	defer rows.Close()

	type DetallePDF struct {
		Descripcion string
		Cantidad    float64
		Unidad      string
		Precio      float64
		Descuento   float64
		Subtotal    float64
		Total       float64
	}

	var detalles []DetallePDF

	for rows.Next() {

		var d DetallePDF

		err := rows.Scan(
			&d.Descripcion,
			&d.Cantidad,
			&d.Unidad,
			&d.Precio,
			&d.Descuento,
			&d.Subtotal,
			&d.Total,
		)

		if err != nil {
			return err
		}

		detalles = append(detalles, d)
	}

	if err := rows.Err(); err != nil {
		return err
	}

	// ============================================================
	// CREAR PDF
	// ============================================================

	pdf := gofpdf.New(
		"P",
		"mm",
		"A4",
		"",
	)

	pdf.SetMargins(
		10,
		10,
		10,
	)

	pdf.SetAutoPageBreak(
		false,
		0,
	)

	pdf.AddPage()

	// ============================================================
	// COLORES
	// ============================================================

	azulR := 0
	azulG := 91
	azulB := 145

	azulClaroR := 235
	azulClaroG := 245
	azulClaroB := 251

	verdeR := 25
	verdeG := 145
	verdeB := 83

	grisR := 90
	grisG := 95
	grisB := 100

	grisFondoR := 248
	grisFondoG := 250
	grisFondoB := 252

	// ============================================================
	// PIE DE PAGINA
	// ============================================================

	pdf.SetFillColor(
		azulR,
		azulG,
		azulB,
	)

	pdf.Rect(
		0,
		287,
		210,
		10,
		"F",
	)

	pdf.SetTextColor(
		255,
		255,
		255,
	)

	pdf.SetFont(
		"Arial",
		"B",
		6.5,
	)

	pdf.SetXY(
		10,
		289,
	)

	pdf.Cell(
		45,
		4,
		"ECOPLANET",
	)

	pdf.SetFont(
		"Arial",
		"",
		6.5,
	)

	pdf.SetXY(
		75,
		289,
	)

	pdf.Cell(
		60,
		4,
		"Orden de Compra",
	)

	pdf.SetXY(
		145,
		289,
	)

	pdf.CellFormat(
		30,
		4,
		numeroOC,
		"",
		0,
		"R",
		false,
		0,
		"",
	)

	pdf.SetXY(
		178,
		289,
	)

	pdf.CellFormat(
		22,
		4,
		fmt.Sprintf(
			"Pag. %d",
			pdf.PageNo(),
		),
		"",
		0,
		"R",
		false,
		0,
		"",
	)

	// ============================================================
	// ENCABEZADO
	// ============================================================

	pdf.SetFillColor(
		azulR,
		azulG,
		azulB,
	)

	pdf.Rect(
		0,
		0,
		210,
		28,
		"F",
	)

	// Franja verde

	pdf.SetFillColor(
		verdeR,
		verdeG,
		verdeB,
	)

	pdf.Rect(
		0,
		26,
		210,
		2,
		"F",
	)

	// Nombre empresa

	pdf.SetTextColor(
		255,
		255,
		255,
	)

	pdf.SetFont(
		"Arial",
		"B",
		17,
	)

	pdf.SetXY(
		12,
		6,
	)

	pdf.Cell(
		70,
		7,
		"ECOPLANET",
	)

	pdf.SetFont(
		"Arial",
		"",
		6.5,
	)

	pdf.SetXY(
		12,
		15,
	)

	pdf.Cell(
		80,
		4,
		"Soluciones para un mundo mas limpio",
	)

	// Título

	pdf.SetFont(
		"Arial",
		"B",
		14,
	)

	pdf.SetXY(
		105,
		5,
	)

	pdf.CellFormat(
		93,
		7,
		"ORDEN DE COMPRA",
		"",
		1,
		"R",
		false,
		0,
		"",
	)

	// Número

	pdf.SetFillColor(
		255,
		255,
		255,
	)

	pdf.SetTextColor(
		azulR,
		azulG,
		azulB,
	)

	pdf.SetFont(
		"Arial",
		"B",
		9,
	)

	pdf.SetXY(
		145,
		16,
	)

	pdf.CellFormat(
		53,
		7,
		numeroOC,
		"",
		0,
		"C",
		true,
		0,
		"",
	)

	// ============================================================
	// TITULO DE SECCION
	// ============================================================

	sectionTitle := func(
		x float64,
		y float64,
		ancho float64,
		titulo string,
		verde bool,
	) {

		if verde {

			pdf.SetFillColor(
				verdeR,
				verdeG,
				verdeB,
			)

		} else {

			pdf.SetFillColor(
				azulR,
				azulG,
				azulB,
			)
		}

		pdf.SetTextColor(
			255,
			255,
			255,
		)

		pdf.SetFont(
			"Arial",
			"B",
			7.5,
		)

		pdf.SetXY(
			x,
			y,
		)

		pdf.CellFormat(
			ancho,
			6,
			titulo,
			"",
			0,
			"L",
			true,
			0,
			"",
		)
	}

	// ============================================================
	// DATOS GENERALES
	// ============================================================

	y := 34.0

	sectionTitle(
		10,
		y,
		190,
		"  DATOS DE LA ORDEN",
		false,
	)

	y += 6

	pdf.SetFillColor(
		azulClaroR,
		azulClaroG,
		azulClaroB,
	)

	pdf.Rect(
		10,
		y,
		190,
		21,
		"F",
	)

	pdf.SetTextColor(
		30,
		41,
		59,
	)

	pdf.SetFont(
		"Arial",
		"B",
		7,
	)

	// Fecha emisión

	pdf.SetXY(
		14,
		y+4,
	)

	pdf.Cell(
		25,
		4,
		"Fecha emision:",
	)

	pdf.SetFont(
		"Arial",
		"",
		7,
	)

	pdf.SetXY(
		40,
		y+4,
	)

	pdf.Cell(
		35,
		4,
		fechaEmision,
	)

	// Fecha requerida

	pdf.SetFont(
		"Arial",
		"B",
		7,
	)

	pdf.SetXY(
		14,
		y+12,
	)

	pdf.Cell(
		25,
		4,
		"Fecha requerida:",
	)

	pdf.SetFont(
		"Arial",
		"",
		7,
	)

	pdf.SetXY(
		40,
		y+12,
	)

	pdf.Cell(
		35,
		4,
		fechaRequerida,
	)

	// Separador

	pdf.SetDrawColor(
		190,
		205,
		215,
	)

	pdf.Line(
		93,
		y+3,
		93,
		y+18,
	)

	// Condición de pago

	pdf.SetFont(
		"Arial",
		"B",
		7,
	)

	pdf.SetXY(
		100,
		y+4,
	)

	pdf.Cell(
		30,
		4,
		"Condicion pago:",
	)

	pdf.SetFont(
		"Arial",
		"",
		7,
	)

	pdf.SetXY(
		130,
		y+4,
	)

	pdf.Cell(
		35,
		4,
		condicionPago,
	)

	// Moneda

	pdf.SetFont(
		"Arial",
		"B",
		7,
	)

	pdf.SetXY(
		100,
		y+12,
	)

	pdf.Cell(
		30,
		4,
		"Moneda:",
	)

	pdf.SetFont(
		"Arial",
		"",
		7,
	)

	pdf.SetXY(
		130,
		y+12,
	)

	monedaMostrar := moneda

	if moneda == "GTQ" {
		monedaMostrar = "GTQ - Quetzales"
	} else if moneda == "USD" {
		monedaMostrar = "USD - Dolares"
	}

	pdf.Cell(
		35,
		4,
		monedaMostrar,
	)

	// Estado

	pdf.SetFont(
		"Arial",
		"B",
		7,
	)

	pdf.SetXY(
		168,
		y+4,
	)

	pdf.Cell(
		18,
		4,
		"Estado:",
	)

	pdf.SetFillColor(
		255,
		255,
		255,
	)

	pdf.SetTextColor(
		azulR,
		azulG,
		azulB,
	)

	pdf.SetFont(
		"Arial",
		"B",
		6.5,
	)

	pdf.SetXY(
		168,
		y+11,
	)

	pdf.CellFormat(
		25,
		6,
		estado,
		"",
		0,
		"C",
		true,
		0,
		"",
	)

	y += 26

	// ============================================================
	// PROVEEDOR / BANCO
	// ============================================================

	sectionTitle(
		10,
		y,
		92,
		"  DATOS DEL PROVEEDOR",
		false,
	)

	sectionTitle(
		106,
		y,
		94,
		"  DATOS BANCARIOS",
		true,
	)

	y += 6

	pdf.SetFillColor(
		grisFondoR,
		grisFondoG,
		grisFondoB,
	)

	pdf.Rect(
		10,
		y,
		92,
		35,
		"F",
	)

	pdf.Rect(
		106,
		y,
		94,
		35,
		"F",
	)

	pdf.SetTextColor(
		30,
		41,
		59,
	)

	// ------------------------------------------------------------
	// PROVEEDOR
	// ------------------------------------------------------------

	pdf.SetFont(
		"Arial",
		"B",
		6.8,
	)

	pdf.SetXY(
		14,
		y+4,
	)

	pdf.Cell(
		20,
		4,
		"Nombre:",
	)

	pdf.SetFont(
		"Arial",
		"",
		6.8,
	)

	pdf.SetXY(
		34,
		y+4,
	)

	pdf.Cell(
		64,
		4,
		proveedorNombre,
	)

	pdf.SetFont(
		"Arial",
		"B",
		6.8,
	)

	pdf.SetXY(
		14,
		y+10,
	)

	pdf.Cell(
		20,
		4,
		"NIT:",
	)

	pdf.SetFont(
		"Arial",
		"",
		6.8,
	)

	pdf.SetXY(
		34,
		y+10,
	)

	pdf.Cell(
		64,
		4,
		proveedorNIT,
	)

	pdf.SetFont(
		"Arial",
		"B",
		6.8,
	)

	pdf.SetXY(
		14,
		y+16,
	)

	pdf.Cell(
		20,
		4,
		"Contacto:",
	)

	pdf.SetFont(
		"Arial",
		"",
		6.8,
	)

	pdf.SetXY(
		34,
		y+16,
	)

	pdf.Cell(
		64,
		4,
		proveedorContacto,
	)

	pdf.SetFont(
		"Arial",
		"B",
		6.8,
	)

	pdf.SetXY(
		14,
		y+22,
	)

	pdf.Cell(
		20,
		4,
		"Telefono:",
	)

	pdf.SetFont(
		"Arial",
		"",
		6.8,
	)

	pdf.SetXY(
		34,
		y+22,
	)

	pdf.Cell(
		64,
		4,
		proveedorTelefono,
	)

	pdf.SetFont(
		"Arial",
		"B",
		6.8,
	)

	pdf.SetXY(
		14,
		y+28,
	)

	pdf.Cell(
		20,
		4,
		"Correo:",
	)

	pdf.SetFont(
		"Arial",
		"",
		6.8,
	)

	pdf.SetXY(
		34,
		y+28,
	)

	pdf.Cell(
		64,
		4,
		proveedorCorreo,
	)

	// ------------------------------------------------------------
	// BANCO
	// ------------------------------------------------------------

	pdf.SetFont(
		"Arial",
		"B",
		7,
	)

	pdf.SetXY(
		111,
		y+6,
	)

	pdf.Cell(
		25,
		4,
		"Banco:",
	)

	pdf.SetFont(
		"Arial",
		"",
		7,
	)

	pdf.SetXY(
		138,
		y+6,
	)

	pdf.Cell(
		55,
		4,
		banco,
	)

	pdf.SetFont(
		"Arial",
		"B",
		7,
	)

	pdf.SetXY(
		111,
		y+14,
	)

	pdf.Cell(
		25,
		4,
		"Cuenta:",
	)

	pdf.SetFont(
		"Arial",
		"",
		7,
	)

	pdf.SetXY(
		138,
		y+14,
	)

	pdf.Cell(
		55,
		4,
		numeroCuenta,
	)

	pdf.SetFont(
		"Arial",
		"B",
		7,
	)

	pdf.SetXY(
		111,
		y+22,
	)

	pdf.Cell(
		25,
		4,
		"Tipo:",
	)

	pdf.SetFont(
		"Arial",
		"",
		7,
	)

	pdf.SetXY(
		138,
		y+22,
	)

	pdf.Cell(
		55,
		4,
		tipoCuenta,
	)

	y += 41

	// ============================================================
	// DETALLE
	// ============================================================

	sectionTitle(
		10,
		y,
		190,
		"  DETALLE DE LA COMPRA",
		false,
	)

	y += 6

	// ============================================================
	// ENCABEZADO TABLA
	// ============================================================

	pdf.SetFillColor(
		azulR,
		azulG,
		azulB,
	)

	pdf.SetTextColor(
		255,
		255,
		255,
	)

	pdf.SetFont(
		"Arial",
		"B",
		6.5,
	)

	x := 10.0

	pdf.SetXY(
		x,
		y,
	)

	pdf.CellFormat(
		9,
		6,
		"No.",
		"1",
		0,
		"C",
		true,
		0,
		"",
	)

	pdf.CellFormat(
		66,
		6,
		"Descripcion",
		"1",
		0,
		"C",
		true,
		0,
		"",
	)

	pdf.CellFormat(
		20,
		6,
		"Cantidad",
		"1",
		0,
		"C",
		true,
		0,
		"",
	)

	pdf.CellFormat(
		18,
		6,
		"Unidad",
		"1",
		0,
		"C",
		true,
		0,
		"",
	)

	pdf.CellFormat(
		24,
		6,
		"Precio",
		"1",
		0,
		"C",
		true,
		0,
		"",
	)

	pdf.CellFormat(
		23,
		6,
		"Descuento",
		"1",
		0,
		"C",
		true,
		0,
		"",
	)

	pdf.CellFormat(
		30,
		6,
		"Total",
		"1",
		1,
		"C",
		true,
		0,
		"",
	)

	y += 6

	// ============================================================
	// FILAS
	// ============================================================

	for i, d := range detalles {

		// Ancho REAL disponible para texto
		anchoTexto := 64.0

		lineas := pdf.SplitLines(
			[]byte(d.Descripcion),
			anchoTexto,
		)

		if len(lineas) < 1 {
			lineas = [][]byte{[]byte("")}
		}

		// Altura por línea
		alturaLinea := 3.8

		alturaFila :=
			float64(len(lineas)) *
				alturaLinea

		// Altura mínima
		if alturaFila < 6 {
			alturaFila = 6
		}

		// ========================================================
		// FONDO DE LA FILA
		// ========================================================

		if i%2 == 0 {

			pdf.SetFillColor(
				248,
				250,
				252,
			)

		} else {

			pdf.SetFillColor(
				255,
				255,
				255,
			)
		}

		// ========================================================
		// COLUMNAS
		// ========================================================

		xNo := 10.0
		xDesc := 19.0
		xCant := 85.0
		xUnidad := 105.0
		xPrecio := 123.0
		xDescuento := 147.0
		xTotal := 170.0

		// ========================================================
		// RECTANGULOS
		// ========================================================

		pdf.Rect(
			xNo,
			y,
			9,
			alturaFila,
			"FD",
		)

		pdf.Rect(
			xDesc,
			y,
			66,
			alturaFila,
			"FD",
		)

		pdf.Rect(
			xCant,
			y,
			20,
			alturaFila,
			"FD",
		)

		pdf.Rect(
			xUnidad,
			y,
			18,
			alturaFila,
			"FD",
		)

		pdf.Rect(
			xPrecio,
			y,
			24,
			alturaFila,
			"FD",
		)

		pdf.Rect(
			xDescuento,
			y,
			23,
			alturaFila,
			"FD",
		)

		pdf.Rect(
			xTotal,
			y,
			30,
			alturaFila,
			"FD",
		)

		// ========================================================
		// TEXTO
		// ========================================================

		pdf.SetTextColor(
			30,
			41,
			59,
		)

		pdf.SetFont(
			"Arial",
			"",
			6.3,
		)

		// Número

		pdf.SetXY(
			xNo,
			y,
		)

		pdf.CellFormat(
			9,
			alturaFila,
			fmt.Sprintf(
				"%d",
				i+1,
			),
			"",
			0,
			"C",
			false,
			0,
			"",
		)

		// --------------------------------------------------------
		// DESCRIPCION
		// --------------------------------------------------------

		pdf.SetXY(
			xDesc+1,
			y+0.5,
		)

		pdf.MultiCell(
			64,
			alturaLinea,
			d.Descripcion,
			"",
			"L",
			false,
		)

		// Cantidad

		pdf.SetXY(
			xCant,
			y,
		)

		pdf.CellFormat(
			20,
			alturaFila,
			fmt.Sprintf(
				"%.3f",
				d.Cantidad,
			),
			"",
			0,
			"R",
			false,
			0,
			"",
		)

		// Unidad

		pdf.SetXY(
			xUnidad,
			y,
		)

		pdf.CellFormat(
			18,
			alturaFila,
			d.Unidad,
			"",
			0,
			"C",
			false,
			0,
			"",
		)

		// Precio

		pdf.SetXY(
			xPrecio,
			y,
		)

		pdf.CellFormat(
			24,
			alturaFila,
			fmt.Sprintf(
				"Q %.2f",
				d.Precio,
			),
			"",
			0,
			"R",
			false,
			0,
			"",
		)

		// Descuento

		pdf.SetXY(
			xDescuento,
			y,
		)

		pdf.CellFormat(
			23,
			alturaFila,
			fmt.Sprintf(
				"Q %.2f",
				d.Descuento,
			),
			"",
			0,
			"R",
			false,
			0,
			"",
		)

		// Total

		pdf.SetXY(
			xTotal,
			y,
		)

		pdf.CellFormat(
			30,
			alturaFila,
			fmt.Sprintf(
				"Q %.2f",
				d.Total,
			),
			"",
			0,
			"R",
			false,
			0,
			"",
		)

		y += alturaFila
	}

	// ============================================================
	// ESPACIO ENTRE TABLA Y TOTALES
	// ============================================================

	y += 5

	// ============================================================
	// OBSERVACIONES
	// ============================================================

	sectionTitle(
		10,
		y,
		110,
		"  OBSERVACIONES",
		false,
	)

	// ============================================================
	// TOTALES
	// ============================================================

	sectionTitle(
		123,
		y,
		77,
		"  TOTALES",
		false,
	)

	y += 6

	// Caja observaciones

	pdf.SetFillColor(
		grisFondoR,
		grisFondoG,
		grisFondoB,
	)

	pdf.Rect(
		10,
		y,
		110,
		31,
		"F",
	)

	pdf.SetTextColor(
		30,
		41,
		59,
	)

	pdf.SetFont(
		"Arial",
		"",
		7,
	)

	pdf.SetXY(
		14,
		y+4,
	)

	if observaciones != "" {

		pdf.MultiCell(
			102,
			4,
			observaciones,
			"",
			"L",
			false,
		)

	} else {

		pdf.Cell(
			100,
			4,
			"Sin observaciones.",
		)
	}

	// ============================================================
	// TOTALES
	// ============================================================

	pdf.SetFillColor(
		grisFondoR,
		grisFondoG,
		grisFondoB,
	)

	pdf.Rect(
		123,
		y,
		77,
		31,
		"F",
	)

	// Subtotal

	pdf.SetTextColor(
		30,
		41,
		59,
	)

	pdf.SetFont(
		"Arial",
		"",
		7,
	)

	pdf.SetXY(
		128,
		y+3,
	)

	pdf.Cell(
		30,
		5,
		"Subtotal:",
	)

	pdf.SetFont(
		"Arial",
		"B",
		7,
	)

	pdf.SetXY(
		160,
		y+3,
	)

	pdf.CellFormat(
		35,
		5,
		fmt.Sprintf(
			"Q %.2f",
			subtotal,
		),
		"",
		0,
		"R",
		false,
		0,
		"",
	)

	// Descuento

	pdf.SetFont(
		"Arial",
		"",
		7,
	)

	pdf.SetXY(
		128,
		y+10,
	)

	pdf.Cell(
		30,
		5,
		"Descuento:",
	)

	pdf.SetFont(
		"Arial",
		"B",
		7,
	)

	pdf.SetXY(
		160,
		y+10,
	)

	pdf.CellFormat(
		35,
		5,
		fmt.Sprintf(
			"Q %.2f",
			descuento,
		),
		"",
		0,
		"R",
		false,
		0,
		"",
	)

	// IVA

	pdf.SetFont(
		"Arial",
		"",
		7,
	)

	pdf.SetXY(
		128,
		y+17,
	)

	pdf.Cell(
		30,
		5,
		"IVA:",
	)

	pdf.SetFont(
		"Arial",
		"B",
		7,
	)

	pdf.SetXY(
		160,
		y+17,
	)

	pdf.CellFormat(
		35,
		5,
		fmt.Sprintf(
			"Q %.2f",
			iva,
		),
		"",
		0,
		"R",
		false,
		0,
		"",
	)

	// Total

	pdf.SetFillColor(
		verdeR,
		verdeG,
		verdeB,
	)

	pdf.SetTextColor(
		255,
		255,
		255,
	)

	pdf.SetFont(
		"Arial",
		"B",
		8.5,
	)

	pdf.SetXY(
		123,
		y+23,
	)

	pdf.CellFormat(
		77,
		8,
		fmt.Sprintf(
			"TOTAL: Q %.2f",
			total,
		),
		"",
		0,
		"C",
		true,
		0,
		"",
	)

	// ============================================================
	// FIRMAS
	// ============================================================

	yFirmas := y + 42

	pdf.SetDrawColor(
		azulR,
		azulG,
		azulB,
	)

	pdf.Line(
		10,
		yFirmas,
		200,
		yFirmas,
	)

	pdf.SetTextColor(
		grisR,
		grisG,
		grisB,
	)

	pdf.SetFont(
		"Arial",
		"B",
		6.5,
	)

	// Elaborado

	pdf.SetXY(
		15,
		yFirmas+5,
	)

	pdf.CellFormat(
		50,
		4,
		"ELABORADO POR",
		"",
		0,
		"C",
		false,
		0,
		"",
	)

	pdf.Line(
		18,
		yFirmas+16,
		62,
		yFirmas+16,
	)

	pdf.SetFont(
		"Arial",
		"",
		6,
	)

	pdf.SetXY(
		15,
		yFirmas+18,
	)

	pdf.CellFormat(
		50,
		4,
		"Nombre y firma",
		"",
		0,
		"C",
		false,
		0,
		"",
	)

	// Autorizado

	pdf.SetFont(
		"Arial",
		"B",
		6.5,
	)

	pdf.SetXY(
		80,
		yFirmas+5,
	)

	pdf.CellFormat(
		50,
		4,
		"AUTORIZADO POR",
		"",
		0,
		"C",
		false,
		0,
		"",
	)

	pdf.Line(
		83,
		yFirmas+16,
		127,
		yFirmas+16,
	)

	pdf.SetFont(
		"Arial",
		"",
		6,
	)

	pdf.SetXY(
		80,
		yFirmas+18,
	)

	pdf.CellFormat(
		50,
		4,
		"Nombre y firma",
		"",
		0,
		"C",
		false,
		0,
		"",
	)

	// Recibido

	pdf.SetFont(
		"Arial",
		"B",
		6.5,
	)

	pdf.SetXY(
		145,
		yFirmas+5,
	)

	pdf.CellFormat(
		50,
		4,
		"RECIBIDO POR",
		"",
		0,
		"C",
		false,
		0,
		"",
	)

	pdf.Line(
		148,
		yFirmas+16,
		192,
		yFirmas+16,
	)

	pdf.SetFont(
		"Arial",
		"",
		6,
	)

	pdf.SetXY(
		145,
		yFirmas+18,
	)

	pdf.CellFormat(
		50,
		4,
		"Nombre y firma",
		"",
		0,
		"C",
		false,
		0,
		"",
	)

	// ============================================================
	// ENVIAR PDF
	// ============================================================

	w.Header().Set(
		"Content-Type",
		"application/pdf",
	)

	w.Header().Set(
		"Content-Disposition",
		fmt.Sprintf(
			`inline; filename="OC-%s.pdf"`,
			numeroOC,
		),
	)

	if err := pdf.Output(w); err != nil {
		return err
	}

	return nil
}

// ============================================================
// VISUALIZAR UNA ORDEN DE COMPRA EXISTENTE
// ============================================================

func VerOrdenCompra(w http.ResponseWriter, r *http.Request) {

	vars := mux.Vars(r)

	id, err := strconv.ParseInt(vars["id"], 10, 64)
	if err != nil || id <= 0 {
		http.Error(
			w,
			"ID de orden de compra inválido",
			http.StatusBadRequest,
		)
		return
	}

	// Verificar que la orden exista
	var existe int

	err = conectar.Db.QueryRow(`
		SELECT COUNT(*)
		FROM ordenes_compra
		WHERE id = ?
	`, id).Scan(&existe)

	if err != nil {
		fmt.Println("ERROR CONSULTANDO OC:", err)
		http.Error(
			w,
			"Error consultando la orden de compra",
			http.StatusInternalServerError,
		)
		return
	}

	if existe == 0 {
		http.Error(
			w,
			"Orden de compra no encontrada",
			http.StatusNotFound,
		)
		return
	}

	// Generar nuevamente el PDF desde los datos guardados
	if err := GenerarPDFOrdenCompra(w, id); err != nil {
		fmt.Println("ERROR GENERANDO PDF DE OC:", err)
		return
	}
}
