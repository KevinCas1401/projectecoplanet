package rutas

import (
	"Ecoplanet/conectar"
	"fmt"
	"html/template"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/mux"
	"github.com/jung-kurt/gofpdf"
)

type Cotizacion struct {
	ID                  int
	Numero              string
	EmpresaEmisora      string
	NombreCliente       string
	NIT                 string
	Direccion           string
	Telefono            string
	Correo              string
	FechaEmision        string
	FechaVencimiento    string
	MetodoPago          string
	Subtotal            float64
	Descuento           float64
	IVA                 float64
	Total               float64
	Estado              string
	Observaciones       string
	FirmaEmisor         string
	FirmaCliente        string
	FechaCreacion       string
	UsuarioCreacion     int
	UsuarioModificacion int
}

type DetalleCotizacion struct {
	ID             int
	IDCotizacion   int
	Descripcion    string
	Cantidad       float64
	UnidadMedida   string
	PrecioUnitario float64
	Descuento      float64
	Subtotal       float64
}

func Cotizaciones(w http.ResponseWriter, r *http.Request) {

	data, err := datosBase(w, r)
	if err != nil {
		return
	}

	cotizaciones, err := ObtenerCotizaciones()
	if err != nil {
		fmt.Println("ERROR OBTENER COTIZACIONES:", err)
		cotizaciones = []Cotizacion{}
	}

	data["cotizaciones"] = cotizaciones

	tpl := template.Must(template.ParseFiles(
		"templates/principal/cotizaciones.html",
		menuOpciones,
		layoutBase,
	))

	err = tpl.ExecuteTemplate(w, "layout", data)
	if err != nil {
		fmt.Println("ERROR RENDER COTIZACIONES:", err)
	}
}

func ObtenerCotizaciones() ([]Cotizacion, error) {

	query := `
		SELECT
			idcotizacion,
			numero_cotizacion,
			empresa_emisora,
			nombre_cliente,
			COALESCE(nit_cliente, ''),
			COALESCE(direccion_cliente, ''),
			COALESCE(telefono_cliente, ''),
			COALESCE(correo_cliente, ''),
			fecha_emision,
			fecha_vencimiento,
			COALESCE(metodo_pago, ''),
			subtotal,
			descuento,
			iva,
			total,
			estado,
			COALESCE(observaciones, ''),
			COALESCE(nombre_firma_emisor, ''),
			COALESCE(nombre_firma_cliente, ''),
			fecha_creacion,
			COALESCE(usuario_creacion, 0),
			COALESCE(usuario_modificacion, 0)
		FROM cotizacion
		ORDER BY idcotizacion DESC
	`

	rows, err := conectar.Db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cotizaciones []Cotizacion

	for rows.Next() {

		var c Cotizacion
		var fechaEmision time.Time
		var fechaVencimiento time.Time
		var fechaCreacion time.Time

		err := rows.Scan(
			&c.ID,
			&c.Numero,
			&c.EmpresaEmisora,
			&c.NombreCliente,
			&c.NIT,
			&c.Direccion,
			&c.Telefono,
			&c.Correo,
			&fechaEmision,
			&fechaVencimiento,
			&c.MetodoPago,
			&c.Subtotal,
			&c.Descuento,
			&c.IVA,
			&c.Total,
			&c.Estado,
			&c.Observaciones,
			&c.FirmaEmisor,
			&c.FirmaCliente,
			&fechaCreacion,
			&c.UsuarioCreacion,
			&c.UsuarioModificacion,
		)

		if err != nil {
			return nil, err
		}

		c.FechaEmision = fechaEmision.Format("2006-01-02")
		c.FechaVencimiento = fechaVencimiento.Format("2006-01-02")
		c.FechaCreacion = fechaCreacion.Format("2006-01-02 15:04:05")

		cotizaciones = append(cotizaciones, c)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return cotizaciones, nil
}

func GuardarCotizacion(w http.ResponseWriter, r *http.Request) {

	if err := r.ParseForm(); err != nil {
		http.Error(w, "Error al procesar el formulario", http.StatusBadRequest)
		return
	}

	empresaEmisora := strings.TrimSpace(r.FormValue("empresaEmisora"))
	clienteNombre := strings.TrimSpace(r.FormValue("clienteNombre"))
	clienteNIT := strings.TrimSpace(r.FormValue("clienteNIT"))
	clienteDireccion := strings.TrimSpace(r.FormValue("clienteDireccion"))
	clienteTelefono := strings.TrimSpace(r.FormValue("clienteTelefono"))
	clienteCorreo := strings.TrimSpace(r.FormValue("clienteCorreo"))

	fechaEmision := r.FormValue("fechaEmision")
	fechaVencimiento := r.FormValue("fechaVencimiento")
	metodoPago := r.FormValue("condicionPago")

	observaciones := r.FormValue("observaciones")

	firmaEmisor := r.FormValue("nombreFirmaEmisor")
	firmaCliente := r.FormValue("nombreFirmaCliente")

	if empresaEmisora == "" || clienteNombre == "" ||
		fechaEmision == "" || fechaVencimiento == "" {

		http.Error(w, "Debe completar los campos obligatorios", http.StatusBadRequest)
		return
	}

	fechaE, err := time.Parse("2006-01-02", fechaEmision)
	if err != nil {
		http.Error(w, "Fecha de emisión inválida", http.StatusBadRequest)
		return
	}

	fechaV, err := time.Parse("2006-01-02", fechaVencimiento)
	if err != nil {
		http.Error(w, "Fecha de vencimiento inválida", http.StatusBadRequest)
		return
	}

	if fechaV.Before(fechaE) {
		http.Error(w, "La fecha de vencimiento no puede ser anterior a la emisión", http.StatusBadRequest)
		return
	}

	// DATOS DEL DETALLE

	descripciones := r.Form["descripcion[]"]
	cantidades := r.Form["cantidad[]"]
	unidades := r.Form["unidadMedida[]"]
	precios := r.Form["precioUnitario[]"]
	descuentos := r.Form["descuentoLinea[]"]

	if len(descripciones) == 0 {
		descripciones = r.Form["descripcion"]
		cantidades = r.Form["cantidad"]
		unidades = r.Form["unidadMedida"]
		precios = r.Form["precioUnitario"]
		descuentos = r.Form["descuentoLinea"]
	}

	if len(descripciones) == 0 {
		http.Error(w, "Debe agregar al menos un artículo", http.StatusBadRequest)
		return
	}

	var detalles []DetalleCotizacion

	var subtotal float64
	var descuentoTotal float64

	for i := range descripciones {

		descripcion := strings.TrimSpace(descripciones[i])

		if descripcion == "" {
			continue
		}

		cantidad, err := strconv.ParseFloat(cantidades[i], 64)
		if err != nil || cantidad <= 0 {
			http.Error(w, "Cantidad inválida", http.StatusBadRequest)
			return
		}

		precio, err := strconv.ParseFloat(precios[i], 64)
		if err != nil || precio < 0 {
			http.Error(w, "Precio inválido", http.StatusBadRequest)
			return
		}

		var descuentoLinea float64

		if i < len(descuentos) && descuentos[i] != "" {
			descuentoLinea, err = strconv.ParseFloat(descuentos[i], 64)
			if err != nil || descuentoLinea < 0 {
				http.Error(w, "Descuento inválido", http.StatusBadRequest)
				return
			}
		}

		unidad := ""
		if i < len(unidades) {
			unidad = unidades[i]
		}

		importe := cantidad * precio
		importe -= descuentoLinea

		if importe < 0 {
			importe = 0
		}

		detalle := DetalleCotizacion{
			Descripcion:    descripcion,
			Cantidad:       cantidad,
			UnidadMedida:   unidad,
			PrecioUnitario: precio,
			Descuento:      descuentoLinea,
			Subtotal:       importe,
		}

		detalles = append(detalles, detalle)

		subtotal += cantidad * precio
		descuentoTotal += descuentoLinea
	}

	if len(detalles) == 0 {
		http.Error(w, "Debe agregar artículos válidos", http.StatusBadRequest)
		return
	}

	descuentoGlobal := 0.0

	if r.FormValue("descuentoGlobal") != "" {
		descuentoGlobal, err = strconv.ParseFloat(r.FormValue("descuentoGlobal"), 64)
		if err != nil || descuentoGlobal < 0 {
			http.Error(w, "Descuento global inválido", http.StatusBadRequest)
			return
		}
	}

	baseImponible := subtotal - descuentoTotal - descuentoGlobal

	if baseImponible < 0 {
		baseImponible = 0
	}

	iva := 0.0

	if r.FormValue("aplicarIVA") == "on" ||
		r.FormValue("aplicarIVA") == "true" ||
		r.FormValue("aplicarIVA") == "1" {

		iva = baseImponible * 0.12
	}

	total := baseImponible + iva

	// OBTENER USUARIO DESDE DATOS BASE

	data, err := datosBase(w, r)
	if err != nil {
		return
	}

	usuarioID := 0

	if id, ok := data["tamila_id"]; ok {
		switch v := id.(type) {
		case int:
			usuarioID = v
		case string:
			usuarioID, _ = strconv.Atoi(v)
		}
	}

	// INICIAR TRANSACCIÓN

	tx, err := conectar.Db.Begin()
	if err != nil {
		http.Error(w, "No se pudo iniciar la transacción", http.StatusInternalServerError)
		return
	}

	defer tx.Rollback()

	// INSERTAR ENCABEZADO

	query := `
		INSERT INTO cotizacion (
			numero_cotizacion,
			empresa_emisora,
			nombre_cliente,
			nit_cliente,
			direccion_cliente,
			telefono_cliente,
			correo_cliente,
			fecha_emision,
			fecha_vencimiento,
			metodo_pago,
			subtotal,
			descuento,
			iva,
			total,
			estado,
			observaciones,
			usuario_creacion,
			usuario_modificacion,
			nombre_firma_emisor,
			nombre_firma_cliente
		)
		VALUES (
			'PENDIENTE',
			?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?
		)
	`

	resultado, err := tx.Exec(
		query,
		empresaEmisora,
		clienteNombre,
		clienteNIT,
		clienteDireccion,
		clienteTelefono,
		clienteCorreo,
		fechaE,
		fechaV,
		metodoPago,
		subtotal,
		descuentoTotal+descuentoGlobal,
		iva,
		total,
		"EMITIDA",
		observaciones,
		usuarioID,
		usuarioID,
		firmaEmisor,
		firmaCliente,
	)

	if err != nil {
		http.Error(w, "Error al guardar la cotización: "+err.Error(), http.StatusInternalServerError)
		return
	}

	idCotizacion, err := resultado.LastInsertId()
	if err != nil {
		http.Error(w, "No se pudo obtener el ID", http.StatusInternalServerError)
		return
	}

	// GENERAR CORRELATIVO

	numeroCotizacion := fmt.Sprintf("COT-%d-%06d", fechaE.Year(), idCotizacion)

	_, err = tx.Exec(
		`UPDATE cotizacion SET numero_cotizacion=? WHERE idcotizacion=?`,
		numeroCotizacion,
		idCotizacion,
	)

	if err != nil {
		http.Error(w, "Error al generar correlativo", http.StatusInternalServerError)
		return
	}

	// INSERTAR DETALLE

	for _, detalle := range detalles {

		_, err = tx.Exec(`
			INSERT INTO detalle_cotizacion (
				idcotizacion,
				descripcion,
				cantidad,
				unidad_medida,
				precio_unitario,
				descuento,
				subtotal
			)
			VALUES (?, ?, ?, ?, ?, ?, ?)
		`,
			idCotizacion,
			detalle.Descripcion,
			detalle.Cantidad,
			detalle.UnidadMedida,
			detalle.PrecioUnitario,
			detalle.Descuento,
			detalle.Subtotal,
		)

		if err != nil {
			http.Error(w, "Error al guardar detalle: "+err.Error(), http.StatusInternalServerError)
			return
		}
	}

	err = tx.Commit()
	if err != nil {
		http.Error(w, "Error al confirmar la cotización", http.StatusInternalServerError)
		return
	}

	// GENERAR PDF

	cotizacionPDF := Cotizacion{
		ID:               int(idCotizacion),
		Numero:           numeroCotizacion,
		EmpresaEmisora:   empresaEmisora,
		NombreCliente:    clienteNombre,
		NIT:              clienteNIT,
		Direccion:        clienteDireccion,
		Telefono:         clienteTelefono,
		Correo:           clienteCorreo,
		FechaEmision:     fechaEmision,
		FechaVencimiento: fechaVencimiento,
		MetodoPago:       metodoPago,
		Subtotal:         subtotal,
		Descuento:        descuentoTotal + descuentoGlobal,
		IVA:              iva,
		Total:            total,
		Estado:           "EMITIDA",
		Observaciones:    observaciones,
		FirmaEmisor:      firmaEmisor,
		FirmaCliente:     firmaCliente,
	}

	GenerarPDFCotizacion(w, cotizacionPDF, detalles)

}

func VerCotizacion(w http.ResponseWriter, r *http.Request) {

	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])

	if err != nil {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}

	cotizacion, detalles, err := ObtenerCotizacionPorID(id)

	if err != nil {
		http.Error(w, "No se pudo obtener la cotización", http.StatusInternalServerError)
		return
	}

	GenerarPDFCotizacion(w, cotizacion, detalles)
}

func ObtenerCotizacionPorID(id int) (Cotizacion, []DetalleCotizacion, error) {

	var c Cotizacion

	var fechaEmision time.Time
	var fechaVencimiento time.Time

	err := conectar.Db.QueryRow(`
		SELECT
			idcotizacion,
			numero_cotizacion,
			empresa_emisora,
			nombre_cliente,
			COALESCE(nit_cliente, ''),
			COALESCE(direccion_cliente, ''),
			COALESCE(telefono_cliente, ''),
			COALESCE(correo_cliente, ''),
			fecha_emision,
			fecha_vencimiento,
			COALESCE(metodo_pago, ''),
			subtotal,
			descuento,
			iva,
			total,
			estado,
			COALESCE(observaciones, ''),
			COALESCE(nombre_firma_emisor, ''),
			COALESCE(nombre_firma_cliente, '')
		FROM cotizacion
		WHERE idcotizacion=?
	`, id).Scan(
		&c.ID,
		&c.Numero,
		&c.EmpresaEmisora,
		&c.NombreCliente,
		&c.NIT,
		&c.Direccion,
		&c.Telefono,
		&c.Correo,
		&fechaEmision,
		&fechaVencimiento,
		&c.MetodoPago,
		&c.Subtotal,
		&c.Descuento,
		&c.IVA,
		&c.Total,
		&c.Estado,
		&c.Observaciones,
		&c.FirmaEmisor,
		&c.FirmaCliente,
	)

	if err != nil {
		return c, nil, err
	}

	c.FechaEmision = fechaEmision.Format("2006-01-02")
	c.FechaVencimiento = fechaVencimiento.Format("2006-01-02")

	rows, err := conectar.Db.Query(`
		SELECT
			iddetalle,
			idcotizacion,
			descripcion,
			cantidad,
			COALESCE(unidad_medida, ''),
			precio_unitario,
			descuento,
			subtotal
		FROM detalle_cotizacion
		WHERE idcotizacion=?
		ORDER BY iddetalle
	`, id)

	if err != nil {
		return c, nil, err
	}

	defer rows.Close()

	var detalles []DetalleCotizacion

	for rows.Next() {

		var d DetalleCotizacion

		err := rows.Scan(
			&d.ID,
			&d.IDCotizacion,
			&d.Descripcion,
			&d.Cantidad,
			&d.UnidadMedida,
			&d.PrecioUnitario,
			&d.Descuento,
			&d.Subtotal,
		)

		if err != nil {
			return c, nil, err
		}

		detalles = append(detalles, d)
	}

	return c, detalles, rows.Err()
}

func GenerarPDFCotizacion(w http.ResponseWriter, c Cotizacion, detalles []DetalleCotizacion) {
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.SetMargins(15, 15, 15)
	pdf.SetAutoPageBreak(true, 20)
	pdf.AddPage()

	azulClaroR, azulClaroG, azulClaroB := 232, 239, 245
	negro := 35

	// Logo opcional: public/img/ecoplanetlogo.png
	logo := "./public/img/ecoplanetlogo.png"
	if _, err := os.Stat(logo); err == nil {
		pdf.ImageOptions(logo, 15, 14, 38, 0, false, gofpdf.ImageOptions{ImageType: "PNG"}, 0, "")
	} else {
		pdf.SetFont("Arial", "B", 16)
		pdf.SetTextColor(23, 54, 93)
		pdf.SetXY(15, 20)
		pdf.CellFormat(65, 9, "ECOPLANET", "0", 0, "L", false, 0, "")
	}

	// Encabezado y correlativo
	pdf.SetTextColor(negro, negro, negro)
	pdf.SetFont("Arial", "B", 19)
	pdf.SetXY(110, 15)
	pdf.CellFormat(85, 10, "COTIZACION", "0", 0, "R", false, 0, "")
	pdf.SetFont("Arial", "B", 10)
	pdf.SetXY(110, 27)
	pdf.CellFormat(85, 6, c.Numero, "0", 0, "R", false, 0, "")
	pdf.SetFont("Arial", "", 9)
	pdf.SetXY(110, 35)
	pdf.CellFormat(85, 5, "Emision: "+c.FechaEmision, "0", 0, "R", false, 0, "")
	pdf.SetXY(110, 41)
	pdf.CellFormat(85, 5, "Vencimiento: "+c.FechaVencimiento, "0", 0, "R", false, 0, "")

	// Emisor y cliente
	pdf.SetXY(15, 58)
	pdf.SetFont("Arial", "B", 11)
	pdf.CellFormat(180, 7, c.EmpresaEmisora, "0", 1, "L", false, 0, "")
	pdf.SetFont("Arial", "", 9)
	pdf.SetTextColor(80, 100, 120)
	pdf.CellFormat(180, 5, "Cotizacion comercial | Valores en Quetzales (Q)", "0", 1, "L", false, 0, "")

	pdf.Ln(5)
	pdf.SetFont("Arial", "B", 10)
	pdf.SetTextColor(23, 54, 93)
	pdf.CellFormat(180, 6, "DATOS DEL CLIENTE", "0", 1, "L", false, 0, "")
	pdf.SetFont("Arial", "B", 10)
	pdf.SetTextColor(negro, negro, negro)
	pdf.CellFormat(180, 6, c.NombreCliente, "0", 1, "L", false, 0, "")
	pdf.SetFont("Arial", "", 9)
	if c.NIT != "" {
		pdf.CellFormat(180, 5, "NIT: "+c.NIT, "0", 1, "L", false, 0, "")
	}
	if c.Direccion != "" {
		pdf.CellFormat(180, 5, "Direccion: "+c.Direccion, "0", 1, "L", false, 0, "")
	}
	if c.Telefono != "" {
		pdf.CellFormat(180, 5, "Telefono: "+c.Telefono, "0", 1, "L", false, 0, "")
	}
	if c.Correo != "" {
		pdf.CellFormat(180, 5, "Correo: "+c.Correo, "0", 1, "L", false, 0, "")
	}
	if c.MetodoPago != "" {
		pdf.CellFormat(180, 5, "Metodo de pago: "+c.MetodoPago, "0", 1, "L", false, 0, "")
	}

	pdf.Ln(7)
	// Tabla: encabezado azul corporativo.
	pdf.SetFillColor(23, 54, 93)
	pdf.SetTextColor(255, 255, 255)
	pdf.SetFont("Arial", "", 9)
	pdf.CellFormat(62, 9, "Descripcion", "0", 0, "L", true, 0, "")
	pdf.CellFormat(18, 9, "Cantidad", "0", 0, "C", true, 0, "")
	pdf.CellFormat(20, 9, "Unidad", "0", 0, "C", true, 0, "")
	pdf.CellFormat(40, 9, "Precio unitario", "0", 0, "R", true, 0, "")
	pdf.CellFormat(40, 9, "Subtotal", "0", 1, "R", true, 0, "")

	pdf.SetTextColor(negro, negro, negro)
	pdf.SetFont("Arial", "", 9)
	for i, d := range detalles {
		if i%2 == 1 {
			pdf.SetFillColor(azulClaroR, azulClaroG, azulClaroB)
		} else {
			pdf.SetFillColor(255, 255, 255)
		}
		y := pdf.GetY()
		pdf.CellFormat(62, 8, d.Descripcion, "0", 0, "L", true, 0, "")
		pdf.CellFormat(18, 8, fmt.Sprintf("%.2f", d.Cantidad), "0", 0, "C", true, 0, "")
		pdf.CellFormat(20, 8, d.UnidadMedida, "0", 0, "C", true, 0, "")
		pdf.CellFormat(40, 8, fmt.Sprintf("Q %.2f", d.PrecioUnitario), "0", 0, "R", true, 0, "")
		pdf.CellFormat(40, 8, fmt.Sprintf("Q %.2f", d.Subtotal), "0", 1, "R", true, 0, "")
		if pdf.GetY() == y {
			pdf.Ln(8)
		}
	}

	// Resumen de importes
	pdf.Ln(6)
	pdf.SetX(115)
	pdf.SetFont("Arial", "B", 9)
	pdf.SetTextColor(negro, negro, negro)
	pdf.CellFormat(40, 6, "SUBTOTAL:", "0", 0, "L", false, 0, "")
	pdf.CellFormat(40, 6, fmt.Sprintf("Q %.2f", c.Subtotal), "0", 1, "R", false, 0, "")
	pdf.SetX(115)
	pdf.CellFormat(40, 6, "DESCUENTO:", "0", 0, "L", false, 0, "")
	pdf.CellFormat(40, 6, fmt.Sprintf("Q %.2f", c.Descuento), "0", 1, "R", false, 0, "")
	pdf.SetX(115)
	pdf.CellFormat(40, 6, "IVA:", "0", 0, "L", false, 0, "")
	pdf.CellFormat(40, 6, fmt.Sprintf("Q %.2f", c.IVA), "0", 1, "R", false, 0, "")
	pdf.SetX(115)
	pdf.SetFillColor(23, 54, 93)
	pdf.SetTextColor(255, 255, 255)
	pdf.SetFont("Arial", "B", 11)
	pdf.CellFormat(80, 10, fmt.Sprintf("TOTAL:  Q %.2f", c.Total), "0", 1, "L", true, 0, "")

	// Observaciones y firmas
	pdf.Ln(8)
	pdf.SetTextColor(negro, negro, negro)
	pdf.SetFont("Arial", "B", 10)
	pdf.CellFormat(180, 6, "OBSERVACIONES", "0", 1, "L", false, 0, "")
	pdf.SetFont("Arial", "", 9)
	if c.Observaciones != "" {
		pdf.MultiCell(180, 5, c.Observaciones, "0", "L", false)
	} else {
		pdf.CellFormat(180, 5, "Sin observaciones.", "0", 1, "L", false, 0, "")
	}
	pdf.Ln(14)
	firmaY := pdf.GetY()
	pdf.SetDrawColor(40, 95, 143)
	pdf.Line(25, firmaY+12, 85, firmaY+12)
	pdf.Line(125, firmaY+12, 185, firmaY+12)
	pdf.SetFont("Arial", "", 9)
	pdf.SetTextColor(negro, negro, negro)
	pdf.SetXY(25, firmaY+14)
	pdf.CellFormat(60, 5, "Firma del emisor", "0", 0, "C", false, 0, "")
	pdf.SetXY(125, firmaY+14)
	pdf.CellFormat(60, 5, "Firma del cliente", "0", 0, "C", false, 0, "")
	if c.FirmaEmisor != "" {
		pdf.SetXY(25, firmaY+5)
		pdf.CellFormat(60, 5, c.FirmaEmisor, "0", 0, "C", false, 0, "")
	}
	if c.FirmaCliente != "" {
		pdf.SetXY(125, firmaY+5)
		pdf.CellFormat(60, 5, c.FirmaCliente, "0", 0, "C", false, 0, "")
	}

	// Pie
	pdf.SetY(-15)
	pdf.SetDrawColor(190, 210, 225)
	pdf.Line(15, pdf.GetY()-2, 195, pdf.GetY()-2)
	pdf.SetTextColor(80, 100, 120)
	pdf.SetFont("Arial", "", 8)
	pdf.CellFormat(180, 5, "Recicladora Ecoplanet de Guatemala | Cotizacion comercial | Quetzales", "0", 0, "C", false, 0, "")

	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", "inline; filename="+c.Numero+".pdf")
	if err := pdf.Output(w); err != nil {
		fmt.Println("ERROR GENERANDO PDF:", err)
	}
}
