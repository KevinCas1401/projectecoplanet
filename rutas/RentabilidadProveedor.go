package rutas

import (
	"Ecoplanet/conectar"
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jung-kurt/gofpdf"
)

type RentabilidadProveedorDetalle struct {
	Cliente  string
	Sucursal string
	Producto string
	Unidad   string
	Cantidad float64
	Precio   float64
	Total    float64
}

type RentabilidadProveedorResumen struct {
	Producto string
	Unidad   string
	Cantidad float64
	Precio   float64
	Total    float64
}

type ColumnaPDF struct {
	Titulo string
	Ancho  float64
}

type RentabilidadFletePlaca struct {
	Placa              string
	CostoEcoplanet     float64
	CostoTarimasCenter float64
}

const (
	margenPDF         = 12.0
	altoFilaPDF       = 6.0
	altoEncabezadoPDF = 8.0
)

// ============================================================
// PÁGINA PRINCIPAL
// ============================================================

func RentabilidadProveedor(w http.ResponseWriter, r *http.Request) {
	tpl, err := template.ParseFiles(
		"templates/principal/rentabilidadproveedor.html",
		menuOpciones,
		layoutBase,
	)
	if err != nil {
		fmt.Println("ERROR TEMPLATE RENTABILIDAD:", err)
		http.Error(w, "Error al cargar la página", http.StatusInternalServerError)
		return
	}

	data, err := datosBase(w, r)
	if err != nil {
		return
	}

	if err := tpl.ExecuteTemplate(w, "layout", data); err != nil {
		fmt.Println("ERROR EJECUTANDO TEMPLATE:", err)
	}
}

// ============================================================
// LISTAR PROVEEDORES
// ============================================================

func ListarProveedoresRentabilidad(w http.ResponseWriter, r *http.Request) {
	rows, err := conectar.Db.Query(`
		SELECT id, nombre
		FROM proveedores
		WHERE estado = 'activo'
		ORDER BY nombre ASC
	`)
	if err != nil {
		fmt.Println("ERROR PROVEEDORES RENTABILIDAD:", err)
		http.Error(w, "Error al consultar proveedores", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	type Proveedor struct {
		ID     int    `json:"id"`
		Nombre string `json:"nombre"`
	}

	lista := []Proveedor{}

	for rows.Next() {
		var p Proveedor
		if err := rows.Scan(&p.ID, &p.Nombre); err != nil {
			http.Error(w, "Error al leer proveedores", http.StatusInternalServerError)
			return
		}
		lista = append(lista, p)
	}

	if err := rows.Err(); err != nil {
		http.Error(w, "Error al recorrer proveedores", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(lista)
}

// ============================================================
// LISTAR SUCURSALES DEL PROVEEDOR
// ============================================================

func ListarSucursalesRentabilidad(w http.ResponseWriter, r *http.Request) {
	idProveedor, err := strconv.Atoi(r.URL.Query().Get("id"))
	if err != nil || idProveedor <= 0 {
		http.Error(w, "Proveedor inválido", http.StatusBadRequest)
		return
	}

	rows, err := conectar.Db.Query(`
		SELECT idSucursal, nombreSucursal
		FROM sucursalesproveedores
		WHERE idProveedor = ?
		ORDER BY nombreSucursal ASC
	`, idProveedor)
	if err != nil {
		fmt.Println("ERROR SUCURSALES RENTABILIDAD:", err)
		http.Error(w, "Error al consultar sucursales", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	type Sucursal struct {
		ID     int    `json:"id"`
		Nombre string `json:"nombre"`
	}

	lista := []Sucursal{}

	for rows.Next() {
		var s Sucursal
		if err := rows.Scan(&s.ID, &s.Nombre); err != nil {
			http.Error(w, "Error al leer sucursales", http.StatusInternalServerError)
			return
		}
		lista = append(lista, s)
	}

	if err := rows.Err(); err != nil {
		http.Error(w, "Error al recorrer sucursales", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(lista)
}

// ============================================================
// GENERAR REPORTE PDF
// ============================================================

func GenerarReporteRentabilidadProveedor(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	proveedorID, err := strconv.Atoi(r.URL.Query().Get("proveedorId"))
	if err != nil || proveedorID <= 0 {
		http.Error(w, "Proveedor inválido", http.StatusBadRequest)
		return
	}

	sucursalID, err := strconv.Atoi(r.URL.Query().Get("sucursalId"))
	if err != nil || sucursalID <= 0 {
		http.Error(w, "Sucursal inválida", http.StatusBadRequest)
		return
	}

	fechaInicioTexto := r.URL.Query().Get("fechaInicio")
	fechaFinTexto := r.URL.Query().Get("fechaFin")

	fechaInicio, err := time.Parse("2006-01-02", fechaInicioTexto)
	if err != nil {
		http.Error(w, "Fecha inicial inválida", http.StatusBadRequest)
		return
	}

	fechaFin, err := time.Parse("2006-01-02", fechaFinTexto)
	if err != nil || fechaFin.Before(fechaInicio) {
		http.Error(w, "Rango de fechas inválido", http.StatusBadRequest)
		return
	}

	// Importes manuales opcionales enviados desde el formulario.
	// Si no se envían, se consideran Q0.00.
	gastosAdicionales, err := rentabilidadLeerImporteOpcional(r.URL.Query().Get("gastosAdicionales"), "gastos adicionales")
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	ingresosAdicionales, err := rentabilidadLeerImporteOpcional(r.URL.Query().Get("ingresosAdicionales"), "ingresos adicionales")
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Descripciones opcionales asociadas a los importes manuales.
	descripcionGastosAdicionales := strings.TrimSpace(r.URL.Query().Get("descripcionGastosAdicionales"))
	descripcionIngresosAdicionales := strings.TrimSpace(r.URL.Query().Get("descripcionIngresosAdicionales"))
	if len([]rune(descripcionGastosAdicionales)) > 200 {
		descripcionGastosAdicionales = string([]rune(descripcionGastosAdicionales)[:200])
	}
	if len([]rune(descripcionIngresosAdicionales)) > 200 {
		descripcionIngresosAdicionales = string([]rune(descripcionIngresosAdicionales)[:200])
	}

	var proveedorNombre, sucursalNombre string

	err = conectar.Db.QueryRow(`
		SELECT p.nombre, sp.nombreSucursal
		FROM sucursalesproveedores sp
		INNER JOIN proveedores p ON p.id = sp.idProveedor
		WHERE sp.idSucursal = ?
		  AND sp.idProveedor = ?
	`, sucursalID, proveedorID).Scan(&proveedorNombre, &sucursalNombre)

	if err != nil {
		fmt.Println("ERROR VALIDANDO PROVEEDOR/SUCURSAL:", err)
		http.Error(w, "La sucursal no pertenece al proveedor seleccionado", http.StatusBadRequest)
		return
	}

	compras, totalCompras, err := consultarComprasRentabilidad(
		sucursalID,
		fechaInicioTexto,
		fechaFinTexto,
	)
	if err != nil {
		fmt.Println("ERROR CONSULTANDO COMPRAS:", err)
		http.Error(w, "Error al consultar las compras", http.StatusInternalServerError)
		return
	}

	ventas, totalVentas, err := consultarVentasRentabilidad(
		sucursalID,
		fechaInicioTexto,
		fechaFinTexto,
	)
	if err != nil {
		fmt.Println("ERROR CONSULTANDO VENTAS:", err)
		http.Error(w, "Error al consultar las ventas", http.StatusInternalServerError)
		return
	}

	fletes, totalEcoplanet, totalTarimasCenter, err := consultarFletesRentabilidad(
		sucursalID,
		fechaInicioTexto,
		fechaFinTexto,
	)
	if err != nil {
		fmt.Println("ERROR CONSULTANDO FLETES:", err)
		http.Error(w, "Error al consultar los costos de transporte", http.StatusInternalServerError)
		return
	}

	// Para la utilidad solo se considera el costo de Ecoplanet.
	// La gestión operativa se toma temporalmente de diasCredito.
	var gestionOperativa float64
	err = conectar.Db.QueryRow(`
		SELECT COALESCE(diasCredito, 0)
		FROM sucursalesproveedores
		WHERE idSucursal = ? AND idProveedor = ?
	`, sucursalID, proveedorID).Scan(&gestionOperativa)
	if err != nil {
		fmt.Println("ERROR CONSULTANDO GESTIÓN OPERATIVA:", err)
		http.Error(w, "Error al consultar la gestión operativa", http.StatusInternalServerError)
		return
	}

	totalGastosUtilidad := totalCompras + totalEcoplanet + gastosAdicionales
	totalIngresos := totalVentas + gestionOperativa + ingresosAdicionales
	utilidad := totalIngresos - totalGastosUtilidad

	pdf := gofpdf.New("L", "mm", "A4", "")
	pdf.SetMargins(margenPDF, margenPDF, margenPDF)
	pdf.SetAutoPageBreak(true, 15)
	pdf.SetTitle("Rentabilidad por proveedor", false)
	pdf.SetAuthor("Ecoplanet", false)
	pdf.AddPage()

	// ENCABEZADO
	pdf.SetFont("Arial", "B", 17)
	pdf.CellFormat(0, 10, "RENTABILIDAD POR PROVEEDOR", "", 1, "C", false, 0, "")
	pdf.Ln(2)

	pdf.SetFont("Arial", "", 10)
	pdf.CellFormat(0, 6, "Proveedor: "+rentabilidadTextoPDF(proveedorNombre), "", 1, "L", false, 0, "")
	pdf.CellFormat(0, 6, "Sucursal: "+rentabilidadTextoPDF(sucursalNombre), "", 1, "L", false, 0, "")
	pdf.CellFormat(0, 6, "Periodo: "+fechaInicioTexto+" al "+fechaFinTexto, "", 1, "L", false, 0, "")
	pdf.Ln(5)

	// TABLA DE COMPRAS
	columnasCompras := []ColumnaPDF{
		{Titulo: "Producto", Ancho: 94},
		{Titulo: "Unidad", Ancho: 36},
		{Titulo: "Cantidad", Ancho: 42},
		{Titulo: "Precio", Ancho: 42},
		{Titulo: "Total", Ancho: 42},
	}

	pdf.SetFont("Arial", "B", 12)
	pdf.CellFormat(0, 8, "1. RESUMEN DE COMPRAS", "", 1, "L", false, 0, "")
	rentabilidadDibujarEncabezadoTablaPDF(pdf, columnasCompras)
	pdf.SetFont("Arial", "", 9)

	for _, c := range compras {
		valores := []string{
			rentabilidadTextoPDF(c.Producto),
			rentabilidadTextoPDF(c.Unidad),
			rentabilidadFormatoNumero(c.Cantidad),
			rentabilidadFormatoMoneda(c.Precio),
			rentabilidadFormatoMoneda(c.Total),
		}

		rentabilidadDibujarFilaTablaPDF(pdf, columnasCompras, valores, func() {
			rentabilidadDibujarEncabezadoTablaPDF(pdf, columnasCompras)
			pdf.SetFont("Arial", "", 9)
		})
	}

	rentabilidadDibujarTotalPDF(pdf, "TOTAL COMPRAS", totalCompras)
	pdf.Ln(6)

	// TABLA DE VENTAS: sucursal del cliente, sin nombre del cliente.
	columnasVentas := []ColumnaPDF{
		{Titulo: "Sucursal del cliente", Ancho: 60},
		{Titulo: "Producto", Ancho: 75},
		{Titulo: "Unidad", Ancho: 28},
		{Titulo: "Cantidad", Ancho: 35},
		{Titulo: "Precio venta", Ancho: 35},
		{Titulo: "Total", Ancho: 40},
	}

	pdf.SetFont("Arial", "B", 12)
	pdf.CellFormat(0, 8, "2. RESUMEN DE VENTAS", "", 1, "L", false, 0, "")
	rentabilidadDibujarEncabezadoTablaPDF(pdf, columnasVentas)
	pdf.SetFont("Arial", "", 8)

	for _, v := range ventas {
		valores := []string{
			rentabilidadTextoPDF(v.Sucursal),
			rentabilidadTextoPDF(v.Producto),
			rentabilidadTextoPDF(v.Unidad),
			rentabilidadFormatoNumero(v.Cantidad),
			rentabilidadFormatoMoneda(v.Precio),
			rentabilidadFormatoMoneda(v.Total),
		}

		rentabilidadDibujarFilaTablaPDF(pdf, columnasVentas, valores, func() {
			rentabilidadDibujarEncabezadoTablaPDF(pdf, columnasVentas)
			pdf.SetFont("Arial", "", 8)
		})
	}

	rentabilidadDibujarTotalPDF(pdf, "TOTAL VENTAS", totalVentas)

	// TABLA DE COSTOS DE TRANSPORTE AGRUPADOS POR PLACA.
	pdf.Ln(6)
	columnasFletes := []ColumnaPDF{
		{Titulo: "Placa", Ancho: 70},
		{Titulo: "Costo Ecoplanet", Ancho: 90},
		{Titulo: "Costo Tarimas Center", Ancho: 90},
	}
	pdf.SetFont("Arial", "B", 12)
	pdf.CellFormat(0, 8, "3. COSTOS DE TRANSPORTE POR PLACA", "", 1, "L", false, 0, "")
	rentabilidadDibujarEncabezadoTablaPDF(pdf, columnasFletes)
	pdf.SetFont("Arial", "", 9)
	for _, f := range fletes {
		valores := []string{rentabilidadTextoPDF(f.Placa), rentabilidadFormatoMoneda(f.CostoEcoplanet), rentabilidadFormatoMoneda(f.CostoTarimasCenter)}
		rentabilidadDibujarFilaTablaPDF(pdf, columnasFletes, valores, func() {
			rentabilidadDibujarEncabezadoTablaPDF(pdf, columnasFletes)
			pdf.SetFont("Arial", "", 9)
		})
	}
	rentabilidadDibujarTotalPDF(pdf, "TOTAL ECOPLANET", totalEcoplanet)
	rentabilidadDibujarTotalPDF(pdf, "TOTAL TARIMAS CENTER", totalTarimasCenter)

	// RESUMEN FINAL Y GRÁFICA
	pdf.AddPage()

	pdf.SetFont("Arial", "B", 15)
	pdf.CellFormat(0, 10, "3. RESUMEN DE RENTABILIDAD", "", 1, "L", false, 0, "")
	pdf.Ln(3)

	pdf.SetFont("Arial", "", 11)
	pdf.CellFormat(180, 9, "Compras de materiales", "1", 0, "L", false, 0, "")
	pdf.CellFormat(70, 9, rentabilidadFormatoMoneda(totalCompras), "1", 1, "R", false, 0, "")

	pdf.CellFormat(180, 9, "Transporte Ecoplanet (incluido en utilidad)", "1", 0, "L", false, 0, "")
	pdf.CellFormat(70, 9, rentabilidadFormatoMoneda(totalEcoplanet), "1", 1, "R", false, 0, "")

	etiquetaGastosAdicionales := "Gastos adicionales"
	if descripcionGastosAdicionales != "" {
		etiquetaGastosAdicionales += ": " + rentabilidadTextoPDF(descripcionGastosAdicionales)
	}
	pdf.CellFormat(180, 9, etiquetaGastosAdicionales, "1", 0, "L", false, 0, "")
	pdf.CellFormat(70, 9, rentabilidadFormatoMoneda(gastosAdicionales), "1", 1, "R", false, 0, "")

	pdf.CellFormat(180, 9, "Transporte Tarimas Center (no incluido en utilidad)", "1", 0, "L", false, 0, "")
	pdf.CellFormat(70, 9, rentabilidadFormatoMoneda(totalTarimasCenter), "1", 1, "R", false, 0, "")

	pdf.SetFont("Arial", "B", 11)
	pdf.CellFormat(180, 10, "GASTOS CONSIDERADOS EN UTILIDAD", "1", 0, "L", false, 0, "")
	pdf.CellFormat(70, 10, rentabilidadFormatoMoneda(totalGastosUtilidad), "1", 1, "R", false, 0, "")

	pdf.SetFont("Arial", "", 11)
	pdf.CellFormat(180, 9, "Ingresos por venta de materiales", "1", 0, "L", false, 0, "")
	pdf.CellFormat(70, 9, rentabilidadFormatoMoneda(totalVentas), "1", 1, "R", false, 0, "")

	pdf.CellFormat(180, 9, "Gestión operativa cobrada al proveedor", "1", 0, "L", false, 0, "")
	pdf.CellFormat(70, 9, rentabilidadFormatoMoneda(gestionOperativa), "1", 1, "R", false, 0, "")

	etiquetaIngresosAdicionales := "Ingresos adicionales"
	if descripcionIngresosAdicionales != "" {
		etiquetaIngresosAdicionales += ": " + rentabilidadTextoPDF(descripcionIngresosAdicionales)
	}
	pdf.CellFormat(180, 9, etiquetaIngresosAdicionales, "1", 0, "L", false, 0, "")
	pdf.CellFormat(70, 9, rentabilidadFormatoMoneda(ingresosAdicionales), "1", 1, "R", false, 0, "")

	pdf.SetFont("Arial", "B", 11)
	pdf.CellFormat(180, 10, "TOTAL INGRESOS", "1", 0, "L", false, 0, "")
	pdf.CellFormat(70, 10, rentabilidadFormatoMoneda(totalIngresos), "1", 1, "R", false, 0, "")

	pdf.SetFont("Arial", "B", 12)
	pdf.CellFormat(180, 12, "UTILIDAD (INGRESOS - GASTOS)", "1", 0, "L", false, 0, "")
	pdf.CellFormat(70, 12, rentabilidadFormatoMoneda(utilidad), "1", 1, "R", false, 0, "")
	pdf.Ln(8)

	pdf.SetFont("Arial", "B", 13)
	pdf.CellFormat(0, 9, "5. GRAFICA COMPARATIVA", "", 1, "L", false, 0, "")
	rentabilidadDibujarGraficaRentabilidad(pdf, totalGastosUtilidad, totalIngresos, utilidad)

	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", `inline; filename="rentabilidad_proveedor.pdf"`)

	if err := pdf.Output(w); err != nil {
		fmt.Println("ERROR GENERANDO PDF:", err)
	}
}

// ============================================================
// CONSULTAR COSTOS DE TRANSPORTE AGRUPADOS POR PLACA
// El costeo está relacionado directamente con la ruta mediante idruta.
// Se suman ambos componentes guardados en costeo_fletes.
// ============================================================

func consultarFletesRentabilidad(
	sucursalID int,
	fechaInicio string,
	fechaFin string,
) ([]RentabilidadFletePlaca, float64, float64, error) {
	rows, err := conectar.Db.Query(`
		SELECT
			COALESCE(v.placa, 'Sin placa') AS placa,
			COALESCE(SUM(COALESCE(cf.costo_ecoplanet, 0)), 0) AS total_ecoplanet,
			COALESCE(SUM(COALESCE(cf.costo_tarimas_center, 0)), 0) AS total_tarimas_center
		FROM ruta r
		LEFT JOIN vehiculos v ON v.idvehiculo = r.placaUnidad
		INNER JOIN costeo_fletes cf ON cf.idruta = r.idruta
		WHERE r.proveedorSucursal = ?
		  AND r.tipo = 'COMPRA'
		  AND r.fecha_ruta >= ?
		  AND r.fecha_ruta < DATE_ADD(?, INTERVAL 1 DAY)
		GROUP BY v.placa
		ORDER BY v.placa ASC
	`, sucursalID, fechaInicio, fechaFin)
	if err != nil {
		return nil, 0, 0, err
	}
	defer rows.Close()

	lista := []RentabilidadFletePlaca{}
	var totalEcoplanet, totalTarimasCenter float64
	for rows.Next() {
		var item RentabilidadFletePlaca
		if err := rows.Scan(&item.Placa, &item.CostoEcoplanet, &item.CostoTarimasCenter); err != nil {
			return nil, 0, 0, err
		}
		lista = append(lista, item)
		totalEcoplanet += item.CostoEcoplanet
		totalTarimasCenter += item.CostoTarimasCenter
	}
	if err := rows.Err(); err != nil {
		return nil, 0, 0, err
	}
	return lista, totalEcoplanet, totalTarimasCenter, nil
}

// ============================================================
// CONSULTAR COMPRAS
// ============================================================

func consultarComprasRentabilidad(
	sucursalID int,
	fechaInicio string,
	fechaFin string,
) ([]RentabilidadProveedorResumen, float64, error) {

	rows, err := conectar.Db.Query(`
		SELECT
			mg.nombre,
			ps.unidadMedida,
			COALESCE(SUM(dc.pesoNeto), 0),
			COALESCE(dc.precio, 0),
			COALESCE(SUM(dc.pesoNeto * dc.precio), 0)
		FROM ruta r
		INNER JOIN detalle_compra_ruta dc
			ON dc.idruta = r.idruta
		INNER JOIN productos_sucursal ps
			ON ps.id = dc.idproducto_sucursal
		INNER JOIN materiales_generales mg
			ON mg.id = ps.idproducto
		WHERE r.proveedorSucursal = ?
		  AND r.tipo = 'COMPRA'
		  AND r.fecha_ruta BETWEEN ? AND ?
		  AND dc.activo = 1
		GROUP BY mg.id, mg.nombre, ps.unidadMedida, dc.precio
		ORDER BY mg.nombre ASC
	`, sucursalID, fechaInicio, fechaFin)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	lista := []RentabilidadProveedorResumen{}
	var totalGeneral float64

	for rows.Next() {
		var item RentabilidadProveedorResumen
		if err := rows.Scan(
			&item.Producto,
			&item.Unidad,
			&item.Cantidad,
			&item.Precio,
			&item.Total,
		); err != nil {
			return nil, 0, err
		}

		lista = append(lista, item)
		totalGeneral += item.Total
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return lista, totalGeneral, nil
}

// ============================================================
// CONSULTAR VENTAS AGRUPADAS POR SUCURSAL Y MATERIAL
// ============================================================

func consultarVentasRentabilidad(
	sucursalID int,
	fechaInicio string,
	fechaFin string,
) ([]RentabilidadProveedorDetalle, float64, error) {

	rows, err := conectar.Db.Query(`
		SELECT
			COALESCE(sc.nombreSucursal, 'Sucursal') AS sucursal,
			mg.nombre AS producto,
			pc.unidadMedida AS unidad,
			COALESCE(SUM(dv.pesoNeto), 0) AS cantidad,
			COALESCE(dv.precio, 0) AS precio_venta,
			COALESCE(SUM(dv.pesoNeto * dv.precio), 0) AS total
		FROM ruta r
		INNER JOIN detalle_venta_ruta dv
			ON dv.idruta = r.idruta
		INNER JOIN productos_clientes pc
			ON pc.id = dv.idproducto_cliente
		INNER JOIN materiales_generales mg
			ON mg.id = pc.idproducto
		LEFT JOIN sucursalesclientes sc
			ON sc.idSucursal = dv.idSucursal
			AND sc.idCliente = dv.idCliente
		WHERE r.proveedorSucursal = ?
		  AND r.tipo = 'COMPRA'
		  AND r.fecha_ruta BETWEEN ? AND ?
		  AND dv.activo = 1
		GROUP BY
			dv.idSucursal,
			mg.id,
			mg.nombre,
			pc.unidadMedida,
			sc.nombreSucursal,
			dv.precio
		ORDER BY sc.nombreSucursal, mg.nombre, dv.precio
	`, sucursalID, fechaInicio, fechaFin)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	lista := []RentabilidadProveedorDetalle{}
	var totalGeneral float64

	for rows.Next() {
		var item RentabilidadProveedorDetalle
		if err := rows.Scan(
			&item.Sucursal,
			&item.Producto,
			&item.Unidad,
			&item.Cantidad,
			&item.Precio,
			&item.Total,
		); err != nil {
			return nil, 0, err
		}

		lista = append(lista, item)
		totalGeneral += item.Total
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return lista, totalGeneral, nil
}

// ============================================================
// DIBUJAR ENCABEZADO DE TABLA
// ============================================================

func rentabilidadDibujarEncabezadoTablaPDF(pdf *gofpdf.Fpdf, columnas []ColumnaPDF) {
	pdf.SetFont("Arial", "B", 8)
	pdf.SetFillColor(225, 235, 230)
	pdf.SetDrawColor(160, 170, 165)

	for _, c := range columnas {
		pdf.CellFormat(
			c.Ancho,
			altoEncabezadoPDF,
			rentabilidadTextoPDF(c.Titulo),
			"1",
			0,
			"C",
			true,
			0,
			"",
		)
	}
	pdf.Ln(-1)
}

// ============================================================
// DIBUJAR FILA CON AJUSTE DE TEXTO Y SALTO DE PÁGINA
// ============================================================

func rentabilidadDibujarFilaTablaPDF(
	pdf *gofpdf.Fpdf,
	columnas []ColumnaPDF,
	valores []string,
	redibujarEncabezado func(),
) {
	lineas := make([][]string, len(columnas))
	maxLineas := 1

	for i, c := range columnas {
		lineas[i] = pdf.SplitText(valores[i], c.Ancho-2)
		if len(lineas[i]) > maxLineas {
			maxLineas = len(lineas[i])
		}
	}

	alto := float64(maxLineas)*altoFilaPDF + 1

	if pdf.GetY()+alto > 195 {
		pdf.AddPage()
		redibujarEncabezado()
	}

	xInicial := pdf.GetX()
	yInicial := pdf.GetY()
	x := xInicial

	pdf.SetDrawColor(190, 195, 192)
	pdf.SetFont("Arial", "", 8)

	for i, c := range columnas {
		pdf.Rect(x, yInicial, c.Ancho, alto, "D")

		alineacion := "L"
		if i >= len(columnas)-3 {
			alineacion = "R"
		}

		pdf.SetXY(x+1, yInicial+0.5)
		pdf.MultiCell(
			c.Ancho-2,
			altoFilaPDF,
			strings.Join(lineas[i], "\n"),
			"",
			alineacion,
			false,
		)

		x += c.Ancho
	}

	pdf.SetXY(xInicial, yInicial+alto)
}

// ============================================================
// DIBUJAR TOTAL
// ============================================================

func rentabilidadDibujarTotalPDF(pdf *gofpdf.Fpdf, etiqueta string, total float64) {
	pdf.SetFont("Arial", "B", 10)
	pdf.SetFillColor(235, 242, 238)

	anchoUtil := 297.0 - (2 * margenPDF)

	pdf.CellFormat(
		anchoUtil-48,
		9,
		etiqueta,
		"1",
		0,
		"R",
		true,
		0,
		"",
	)

	pdf.CellFormat(
		48,
		9,
		rentabilidadFormatoMoneda(total),
		"1",
		1,
		"R",
		true,
		0,
		"",
	)
}

// ============================================================
// GRÁFICA: COMPRAS Y VENTAS SOBRE MOVIMIENTO TOTAL;
// UTILIDAD COMO MARGEN SOBRE VENTAS.
// ============================================================

func rentabilidadDibujarGraficaRentabilidad(
	pdf *gofpdf.Fpdf,
	compras float64,
	ventas float64,
	utilidad float64,
) {
	type Barra struct {
		Nombre string
		Monto  float64
		Color  [3]int
	}

	// Orden solicitado: utilidad, gastos e ingresos.
	// Los porcentajes y el ancho de las barras usan los ingresos como base.
	barras := []Barra{
		{"Utilidad Neta (Margen)", utilidad, [3]int{22, 190, 75}},
		{"Gastos Totales (Cost Ratio)", compras, [3]int{35, 65, 235}},
		{"Total Ingresos (Base)", ventas, [3]int{180, 180, 180}},
	}

	porcentaje := func(b Barra) float64 {
		if ventas == 0 {
			return 0
		}
		if b.Nombre == "Total Ingresos (Base)" {
			return 100
		}
		return b.Monto / ventas * 100
	}

	xEtiqueta := 12.0
	xBarra := 49.0
	anchoBarraMaximo := 105.0
	y := pdf.GetY()

	pdf.SetFont("Arial", "", 9)
	pdf.CellFormat(
		0, 6,
		"Todos los porcentajes calculados sobre los ingresos totales.",
		"", 1, "L", false, 0, "",
	)
	y = pdf.GetY() + 2

	for _, b := range barras {
		pctTexto := fmt.Sprintf("%.2f%%", porcentaje(b))
		if b.Nombre == "Utilidad Neta (Margen)" && b.Monto < 0 {
			pctTexto += " (pérdida)"
		}

		pdf.SetXY(xEtiqueta, y)
		pdf.SetFont("Arial", "B", 10)
		pdf.CellFormat(35, 7, rentabilidadTextoPDF(b.Nombre), "", 0, "L", false, 0, "")

		ancho := 0.0
		if ventas > 0 && b.Monto > 0 {
			ancho = b.Monto / ventas * anchoBarraMaximo
			if ancho > anchoBarraMaximo {
				ancho = anchoBarraMaximo
			}
		}

		pdf.SetFillColor(b.Color[0], b.Color[1], b.Color[2])
		if ancho > 0 {
			pdf.Rect(xBarra, y+1, ancho, 5, "F")
		}

		pdf.SetXY(xBarra+anchoBarraMaximo+4, y)
		pdf.SetFont("Arial", "", 9)
		pdf.CellFormat(
			35, 7,
			rentabilidadFormatoMoneda(b.Monto),
			"", 0, "R", false, 0, "",
		)

		pdf.SetXY(xBarra+anchoBarraMaximo+42, y)
		pdf.CellFormat(40, 7, pctTexto, "", 0, "L", false, 0, "")

		y += 12
	}

	pdf.SetY(y + 3)
}

// Lee un importe opcional del formulario. Los campos vacíos equivalen a cero.
func rentabilidadLeerImporteOpcional(valor, nombre string) (float64, error) {
	valor = strings.TrimSpace(valor)
	if valor == "" {
		return 0, nil
	}
	monto, err := strconv.ParseFloat(valor, 64)
	if err != nil || monto < 0 {
		return 0, fmt.Errorf("El importe de %s debe ser un número mayor o igual a cero", nombre)
	}
	return monto, nil
}

// ============================================================
// FORMATO DE DATOS
// ============================================================

func rentabilidadFormatoMoneda(valor float64) string {
	return fmt.Sprintf("Q %.2f", valor)
}

func rentabilidadFormatoNumero(valor float64) string {
	return fmt.Sprintf("%.2f", valor)
}

func rentabilidadTextoPDF(texto string) string {
	if !utf8.ValidString(texto) {
		return strings.ToValidUTF8(texto, "")
	}

	if !strings.Contains(texto, "Ã") && !strings.Contains(texto, "Â") {
		return texto
	}

	var resultado strings.Builder
	for _, r := range texto {
		if r <= 255 {
			resultado.WriteByte(byte(r))
		} else {
			resultado.WriteRune(r)
		}
	}

	corregido := resultado.String()
	if utf8.ValidString(corregido) {
		return corregido
	}

	return texto
}
