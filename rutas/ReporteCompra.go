package rutas

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"html/template"
	"net/http"
	"strconv"
	"strings"
	"time"

	"Ecoplanet/conectar"

	"github.com/jung-kurt/gofpdf"
)

type CompraProveedorReporte struct {
	Fecha    string
	RutaID   int
	Material string
	Unidad   string
	Cantidad float64
	Precio   float64
	Total    float64
}

type compraProveedorFiltros struct {
	ProveedorID int
	SucursalID  int
	FechaInicio string
	FechaFin    string
	Proveedor   string
	Sucursal    string
}

func leerFiltrosCompraProveedor(r *http.Request) (compraProveedorFiltros, error) {
	var f compraProveedorFiltros

	var err error
	f.ProveedorID, err = strconv.Atoi(strings.TrimSpace(r.URL.Query().Get("proveedorId")))
	if err != nil || f.ProveedorID <= 0 {
		return f, fmt.Errorf("Proveedor inválido")
	}

	f.SucursalID, err = strconv.Atoi(strings.TrimSpace(r.URL.Query().Get("sucursalId")))
	if err != nil || f.SucursalID <= 0 {
		return f, fmt.Errorf("Sucursal inválida")
	}

	f.FechaInicio = strings.TrimSpace(r.URL.Query().Get("fechaInicio"))
	f.FechaFin = strings.TrimSpace(r.URL.Query().Get("fechaFin"))

	inicio, err := time.Parse("2006-01-02", f.FechaInicio)
	if err != nil {
		return f, fmt.Errorf("Fecha inicial inválida")
	}
	fin, err := time.Parse("2006-01-02", f.FechaFin)
	if err != nil || fin.Before(inicio) {
		return f, fmt.Errorf("Rango de fechas inválido")
	}

	err = conectar.Db.QueryRow(`
		SELECT p.nombre, sp.nombreSucursal
		FROM sucursalesproveedores sp
		INNER JOIN proveedores p ON p.id = sp.idProveedor
		WHERE sp.idSucursal = ? AND sp.idProveedor = ?
	`, f.SucursalID, f.ProveedorID).Scan(&f.Proveedor, &f.Sucursal)
	if err != nil {
		return f, fmt.Errorf("La sucursal no pertenece al proveedor seleccionado")
	}

	return f, nil
}

func consultarDetalleCompraProveedor(f compraProveedorFiltros) ([]CompraProveedorReporte, error) {
	rows, err := conectar.Db.Query(`
		SELECT
			DATE_FORMAT(r.fecha_ruta, '%d/%m/%Y') AS fecha,
			r.idruta,
			COALESCE(mg.nombre, 'Material no identificado') AS material,
			COALESCE(ps.unidadMedida, '') AS unidad,
			COALESCE(dc.pesoNeto, 0) AS cantidad,
			COALESCE(dc.precio, 0) AS precio,
			COALESCE(dc.pesoNeto * dc.precio, 0) AS total
		FROM ruta r
		INNER JOIN detalle_compra_ruta dc
			ON dc.idruta = r.idruta
		INNER JOIN productos_sucursal ps
			ON ps.id = dc.idproducto_sucursal
		INNER JOIN materiales_generales mg
			ON mg.id = ps.idproducto
		WHERE r.proveedorSucursal = ?
		  AND r.tipo = 'COMPRA'
		  AND r.fecha_ruta >= ?
		  AND r.fecha_ruta < DATE_ADD(?, INTERVAL 1 DAY)
		  AND dc.activo = 1
		ORDER BY r.fecha_ruta ASC, r.idruta ASC, mg.nombre ASC
	`, f.SucursalID, f.FechaInicio, f.FechaFin)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	lista := make([]CompraProveedorReporte, 0)
	for rows.Next() {
		var item CompraProveedorReporte
		if err := rows.Scan(
			&item.Fecha,
			&item.RutaID,
			&item.Material,
			&item.Unidad,
			&item.Cantidad,
			&item.Precio,
			&item.Total,
		); err != nil {
			return nil, err
		}
		lista = append(lista, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return lista, nil
}

// GET /Ecoplanet/Reportes/ReporteCompraProveedor/ReportePDF
func GenerarReporteCompraProveedorPDF(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	f, err := leerFiltrosCompraProveedor(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	lista, err := consultarDetalleCompraProveedor(f)
	if err != nil {
		fmt.Println("ERROR CONSULTANDO REPORTE COMPRA PDF:", err)
		http.Error(w, "Error al consultar el detalle de compras", http.StatusInternalServerError)
		return
	}
	if len(lista) == 0 {
		http.Error(w, "No existen compras para los filtros seleccionados", http.StatusNotFound)
		return
	}

	pdf := gofpdf.New("L", "mm", "A4", "")
	pdf.SetMargins(10, 10, 10)
	pdf.SetAutoPageBreak(true, 15)
	pdf.SetTitle("Reporte de compra por proveedor", false)
	pdf.SetAuthor("Ecoplanet", false)
	pdf.AddPage()

	pdf.SetFont("Arial", "B", 16)
	pdf.CellFormat(0, 9, "REPORTE DE COMPRA POR PROVEEDOR", "", 1, "C", false, 0, "")
	pdf.Ln(2)
	pdf.SetFont("Arial", "", 10)
	pdf.CellFormat(0, 6, "Proveedor: "+textoCompraPDF(f.Proveedor), "", 1, "L", false, 0, "")
	pdf.CellFormat(0, 6, "Sucursal: "+textoCompraPDF(f.Sucursal), "", 1, "L", false, 0, "")
	pdf.CellFormat(0, 6, "Periodo: "+f.FechaInicio+" al "+f.FechaFin, "", 1, "L", false, 0, "")
	pdf.Ln(4)

	headers := []string{"Fecha", "Ruta", "Material", "Unidad", "Cantidad", "Precio", "Total"}
	widths := []float64{24, 18, 98, 22, 35, 35, 35}
	dibujarEncabezadoCompraPDF(pdf, headers, widths)

	var totalGeneral float64
	for _, item := range lista {
		valores := []string{
			item.Fecha,
			strconv.Itoa(item.RutaID),
			textoCompraPDF(item.Material),
			textoCompraPDF(item.Unidad),
			fmt.Sprintf("%.2f", item.Cantidad),
			fmt.Sprintf("Q %.2f", item.Precio),
			fmt.Sprintf("Q %.2f", item.Total),
		}
		alto := 7.0
		if pdf.GetY()+alto > 195 {
			pdf.AddPage()
			dibujarEncabezadoCompraPDF(pdf, headers, widths)
		}
		pdf.SetFont("Arial", "", 8)
		pdf.SetDrawColor(190, 195, 192)
		for i, valor := range valores {
			align := "L"
			if i >= 4 {
				align = "R"
			}
			pdf.CellFormat(widths[i], alto, valor, "1", 0, align, false, 0, "")
		}
		pdf.Ln(-1)
		totalGeneral += item.Total
	}

	pdf.Ln(3)
	pdf.SetFont("Arial", "B", 10)
	pdf.CellFormat(232, 8, "TOTAL DE COMPRAS", "1", 0, "R", true, 0, "")
	pdf.CellFormat(35, 8, fmt.Sprintf("Q %.2f", totalGeneral), "1", 1, "R", true, 0, "")

	nombre := fmt.Sprintf("Compras_%d_%s_%s.pdf", f.ProveedorID, f.FechaInicio, f.FechaFin)
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, nombre))
	if err := pdf.Output(w); err != nil {
		fmt.Println("ERROR GENERANDO PDF COMPRA PROVEEDOR:", err)
	}
}

func dibujarEncabezadoCompraPDF(pdf *gofpdf.Fpdf, headers []string, widths []float64) {
	pdf.SetFont("Arial", "B", 8)
	pdf.SetFillColor(225, 235, 230)
	pdf.SetDrawColor(160, 170, 165)
	for i, h := range headers {
		pdf.CellFormat(widths[i], 8, h, "1", 0, "C", true, 0, "")
	}
	pdf.Ln(-1)
}

func textoCompraPDF(s string) string {
	// gofpdf usa fuentes base con codificación compatible con Windows-1252.
	return strings.NewReplacer("á", "á", "é", "é", "í", "í", "ó", "ó", "ú", "ú", "ñ", "ñ").Replace(s)
}

// GET /Ecoplanet/Reportes/ReporteCompraProveedor/ReporteExcel
// Se genera un archivo XLSX usando únicamente la biblioteca estándar de Go.
func GenerarReporteCompraProveedorExcel(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	f, err := leerFiltrosCompraProveedor(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	lista, err := consultarDetalleCompraProveedor(f)
	if err != nil {
		fmt.Println("ERROR CONSULTANDO REPORTE COMPRA EXCEL:", err)
		http.Error(w, "Error al consultar el detalle de compras", http.StatusInternalServerError)
		return
	}
	if len(lista) == 0 {
		http.Error(w, "No existen compras para los filtros seleccionados", http.StatusNotFound)
		return
	}

	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)

	files := map[string]string{
		"[Content_Types].xml": `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">
<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>
<Default Extension="xml" ContentType="application/xml"/>
<Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/>
<Override PartName="/xl/worksheets/sheet1.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/>
</Types>`,
		"_rels/.rels": `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/>
</Relationships>`,
		"xl/workbook.xml": `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships">
<sheets><sheet name="Compras" sheetId="1" r:id="rId1"/></sheets></workbook>`,
		"xl/_rels/workbook.xml.rels": `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet1.xml"/>
</Relationships>`,
	}

	for name, content := range files {
		if err := escribirZIP(zw, name, content); err != nil {
			http.Error(w, "Error creando archivo Excel", http.StatusInternalServerError)
			return
		}
	}

	sheet, err := zw.Create("xl/worksheets/sheet1.xml")
	if err != nil {
		http.Error(w, "Error creando hoja Excel", http.StatusInternalServerError)
		return
	}

	_, _ = sheet.Write([]byte(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData>`))

	escribirFilaExcel(sheet, 1, []string{"REPORTE DE COMPRA POR PROVEEDOR"})
	escribirFilaExcel(sheet, 2, []string{"Proveedor", f.Proveedor})
	escribirFilaExcel(sheet, 3, []string{"Sucursal", f.Sucursal})
	escribirFilaExcel(sheet, 4, []string{"Periodo", f.FechaInicio + " al " + f.FechaFin})
	escribirFilaExcel(sheet, 6, []string{"Fecha", "Ruta", "Material", "Unidad", "Cantidad", "Precio", "Total"})

	var totalGeneral float64
	for i, item := range lista {
		fila := 7 + i
		escribirFilaExcel(sheet, fila, []string{
			item.Fecha,
			strconv.Itoa(item.RutaID),
			item.Material,
			item.Unidad,
			fmt.Sprintf("%.2f", item.Cantidad),
			fmt.Sprintf("%.2f", item.Precio),
			fmt.Sprintf("%.2f", item.Total),
		})
		totalGeneral += item.Total
	}
	escribirFilaExcel(sheet, 7+len(lista), []string{"", "", "", "", "", "TOTAL DE COMPRAS", fmt.Sprintf("%.2f", totalGeneral)})
	_, _ = sheet.Write([]byte(`</sheetData></worksheet>`))

	if err := zw.Close(); err != nil {
		http.Error(w, "Error finalizando archivo Excel", http.StatusInternalServerError)
		return
	}

	nombre := fmt.Sprintf("Compras_%d_%s_%s.xlsx", f.ProveedorID, f.FechaInicio, f.FechaFin)
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, nombre))
	w.Header().Set("Content-Length", strconv.Itoa(buf.Len()))
	_, _ = w.Write(buf.Bytes())
}

func escribirZIP(zw *zip.Writer, nombre, contenido string) error {
	f, err := zw.Create(nombre)
	if err != nil {
		return err
	}
	_, err = f.Write([]byte(contenido))
	return err
}

func escribirFilaExcel(w interface{ Write([]byte) (int, error) }, numero int, valores []string) {
	var b strings.Builder
	fmt.Fprintf(&b, `<row r="%d">`, numero)
	for i, valor := range valores {
		col := columnaExcel(i + 1)
		if valor == "" {
			continue
		}
		// Todos los valores se guardan como texto para conservar fechas, IDs y formatos.
		var escaped bytes.Buffer
		_ = xml.EscapeText(&escaped, []byte(valor))
		fmt.Fprintf(&b, `<c r="%s%d" t="inlineStr"><is><t xml:space="preserve">%s</t></is></c>`, col, numero, escaped.String())
	}
	b.WriteString(`</row>`)
	_, _ = w.Write([]byte(b.String()))
}

func columnaExcel(n int) string {
	var resultado string
	for n > 0 {
		n--
		resultado = string(rune('A'+n%26)) + resultado
		n /= 26
	}
	return resultado
}

// ============================================================
// CARGAR PAGINA PRINCIPAL DEL REPORTE
// ============================================================

func ReporteCompraProveedor(w http.ResponseWriter, r *http.Request) {
	tpl, err := template.ParseFiles(
		"templates/principal/reportecompraproveedor.html",
		menuOpciones,
		layoutBase,
	)
	if err != nil {
		fmt.Println("ERROR TEMPLATE REPORTE COMPRA PROVEEDOR:", err)
		http.Error(w, "Error al cargar la página", http.StatusInternalServerError)
		return
	}

	data, err := datosBase(w, r)
	if err != nil {
		return
	}

	if err := tpl.ExecuteTemplate(w, "layout", data); err != nil {
		fmt.Println("ERROR EJECUTANDO TEMPLATE REPORTE COMPRA PROVEEDOR:", err)
	}
}
