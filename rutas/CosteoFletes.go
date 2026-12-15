package rutas

import (
	"Ecoplanet/conectar"
	"Ecoplanet/utilidades"
	"database/sql"
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// ============================================================
// ESTRUCTURAS
// ============================================================

type RutaCosteo struct {
	IDRuta             int     `json:"idruta"`
	FechaRuta          string  `json:"fecha_ruta"`
	SucursalProveedor  string  `json:"sucursal_proveedor"`
	PlacaUnidad        string  `json:"placaUnidad"`
	CostoEcoplanet     float64 `json:"costo_ecoplanet"`
	CostoTarimasCenter float64 `json:"costo_tarimas_center"`
	CosteoAsignado     bool    `json:"costeo_asignado"`
}

type DetalleRutaCosteo struct {
	IDRuta            int                   `json:"idruta"`
	FechaRuta         string                `json:"fecha_ruta"`
	SucursalProveedor string                `json:"sucursal_proveedor"`
	PlacaUnidad       string                `json:"placaUnidad"`
	Compras           []CompraDetalleCosteo `json:"compras"`
	Ventas            []VentaDetalleCosteo  `json:"ventas"`
	TotalCompras      float64               `json:"total_compras"`
	TotalVentas       float64               `json:"total_ventas"`
}

type CompraDetalleCosteo struct {
	Producto string  `json:"producto"`
	Unidad   string  `json:"unidad"`
	Cantidad float64 `json:"cantidad"`
	Precio   float64 `json:"precio"`
	Total    float64 `json:"total"`
}

type VentaDetalleCosteo struct {
	Sucursal string  `json:"sucursal"`
	Producto string  `json:"producto"`
	Unidad   string  `json:"unidad"`
	Cantidad float64 `json:"cantidad"`
	Precio   float64 `json:"precio"`
	Total    float64 `json:"total"`
}

type SolicitudGuardarCosteo struct {
	IDRuta             int     `json:"idruta"`
	CostoEcoplanet     float64 `json:"costo_ecoplanet"`
	CostoTarimasCenter float64 `json:"costo_tarimas_center"`
}

// ============================================================
// RESPUESTAS JSON
// ============================================================

func responderCosteoJSON(w http.ResponseWriter, codigo int, datos interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(codigo)

	if err := json.NewEncoder(w).Encode(datos); err != nil {
		fmt.Println("ERROR ENVIANDO RESPUESTA DE COSTEO:", err)
	}
}

func responderErrorCosteo(w http.ResponseWriter, codigo int, mensaje string) {
	responderCosteoJSON(w, codigo, map[string]string{
		"error": mensaje,
	})
}

// ============================================================
// PÁGINA PRINCIPAL
// ============================================================

func CosteoFletes(w http.ResponseWriter, r *http.Request) {
	data, err := datosBase(w, r)
	if err != nil {
		return
	}

	tmpl, err := template.ParseFiles(
		"templates/principal/CosteoFletes.html",
		menuOpciones,
		layoutBase,
	)
	if err != nil {
		fmt.Println("ERROR TEMPLATE COSTEO FLETES:", err)
		http.Error(
			w,
			"Error al cargar la página de Costeo de Fletes",
			http.StatusInternalServerError,
		)
		return
	}

	if err := tmpl.ExecuteTemplate(w, "layout", data); err != nil {
		fmt.Println("ERROR EJECUTANDO COSTEO FLETES:", err)
	}
}

// ============================================================
// LISTAR RUTAS POR RANGO DE FECHAS
// GET /Ecoplanet/CosteoFletes/Listar
// ============================================================

func ListarCosteoFletes(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		responderErrorCosteo(w, http.StatusMethodNotAllowed, "Método no permitido")
		return
	}

	fechaDesdeTexto := r.URL.Query().Get("fechaDesde")
	fechaHastaTexto := r.URL.Query().Get("fechaHasta")

	fechaDesde, err := time.Parse("2006-01-02", fechaDesdeTexto)
	if err != nil {
		responderErrorCosteo(w, http.StatusBadRequest, "Fecha inicial inválida")
		return
	}

	fechaHasta, err := time.Parse("2006-01-02", fechaHastaTexto)
	if err != nil {
		responderErrorCosteo(w, http.StatusBadRequest, "Fecha final inválida")
		return
	}

	if fechaHasta.Before(fechaDesde) {
		responderErrorCosteo(
			w,
			http.StatusBadRequest,
			"La fecha inicial no puede ser posterior a la fecha final",
		)
		return
	}

	query := `
		SELECT
			r.idruta,
			DATE_FORMAT(r.fecha_ruta, '%Y-%m-%d'),
			COALESCE(sp.nombreSucursal, ''),
			COALESCE(v.placa, ''),
			COALESCE(cf.costo_ecoplanet, 0),
			COALESCE(cf.costo_tarimas_center, 0),
			CASE
				WHEN cf.idcosteo IS NOT NULL THEN 1
				ELSE 0
			END
		FROM ruta r
		LEFT JOIN sucursalesproveedores sp
			ON sp.idSucursal = r.proveedorSucursal
		LEFT JOIN vehiculos v
			ON v.idvehiculo = r.placaUnidad
		LEFT JOIN costeo_fletes cf
			ON cf.idruta = r.idruta
		WHERE r.fecha_ruta >= ?
		  AND r.fecha_ruta < DATE_ADD(?, INTERVAL 1 DAY)
		ORDER BY r.fecha_ruta DESC, r.idruta DESC
	`

	rows, err := conectar.Db.Query(query, fechaDesdeTexto, fechaHastaTexto)
	if err != nil {
		fmt.Println("ERROR LISTANDO RUTAS PARA COSTEO:", err)
		responderErrorCosteo(w, http.StatusInternalServerError, "Error al consultar las rutas")
		return
	}
	defer rows.Close()

	lista := []RutaCosteo{}

	for rows.Next() {
		var item RutaCosteo
		var asignado int

		if err := rows.Scan(
			&item.IDRuta,
			&item.FechaRuta,
			&item.SucursalProveedor,
			&item.PlacaUnidad,
			&item.CostoEcoplanet,
			&item.CostoTarimasCenter,
			&asignado,
		); err != nil {
			fmt.Println("ERROR LEYENDO RUTA PARA COSTEO:", err)
			responderErrorCosteo(w, http.StatusInternalServerError, "Error al leer las rutas")
			return
		}

		item.CosteoAsignado = asignado == 1
		lista = append(lista, item)
	}

	if err := rows.Err(); err != nil {
		fmt.Println("ERROR RECORRIENDO RUTAS PARA COSTEO:", err)
		responderErrorCosteo(w, http.StatusInternalServerError, "Error al recorrer las rutas")
		return
	}

	responderCosteoJSON(w, http.StatusOK, lista)
}

// ============================================================
// DETALLE DE UNA RUTA
// GET /Ecoplanet/CosteoFletes/Detalle?idruta=123
// ============================================================

func DetalleCosteoFletes(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		responderErrorCosteo(w, http.StatusMethodNotAllowed, "Método no permitido")
		return
	}

	idRuta, err := strconv.Atoi(r.URL.Query().Get("idruta"))
	if err != nil || idRuta <= 0 {
		responderErrorCosteo(w, http.StatusBadRequest, "Identificador de ruta inválido")
		return
	}

	var detalle DetalleRutaCosteo

	err = conectar.Db.QueryRow(`
		SELECT
			r.idruta,
			DATE_FORMAT(r.fecha_ruta, '%Y-%m-%d'),
			COALESCE(sp.nombreSucursal, ''),
			COALESCE(v.placa, '')
		FROM ruta r
		LEFT JOIN sucursalesproveedores sp
			ON sp.idSucursal = r.proveedorSucursal
		LEFT JOIN vehiculos v
			ON v.idvehiculo = r.placaUnidad
		WHERE r.idruta = ?
	`, idRuta).Scan(
		&detalle.IDRuta,
		&detalle.FechaRuta,
		&detalle.SucursalProveedor,
		&detalle.PlacaUnidad,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			responderErrorCosteo(w, http.StatusNotFound, "No se encontró la ruta solicitada")
			return
		}

		fmt.Println("ERROR ENCABEZADO DETALLE COSTEO:", err)
		responderErrorCosteo(w, http.StatusInternalServerError, "Error al consultar la ruta")
		return
	}

	detalle.Compras = []CompraDetalleCosteo{}
	detalle.Ventas = []VentaDetalleCosteo{}

	// --------------------------------------------------------
	// COMPRAS DE LA RUTA
	// --------------------------------------------------------

	rowsCompras, err := conectar.Db.Query(`
		SELECT
			mg.nombre,
			ps.unidadMedida,
			COALESCE(SUM(dc.pesoNeto), 0),
			COALESCE(dc.precio, 0),
			COALESCE(SUM(dc.pesoNeto * dc.precio), 0)
		FROM detalle_compra_ruta dc
		INNER JOIN productos_sucursal ps
			ON ps.id = dc.idproducto_sucursal
		INNER JOIN materiales_generales mg
			ON mg.id = ps.idproducto
		WHERE dc.idruta = ?
		  AND dc.activo = 1
		GROUP BY
			mg.id,
			mg.nombre,
			ps.unidadMedida,
			dc.precio
		ORDER BY mg.nombre ASC
	`, idRuta)

	if err != nil {
		fmt.Println("ERROR CONSULTANDO COMPRAS DE RUTA:", err)
		responderErrorCosteo(
			w,
			http.StatusInternalServerError,
			"Error al consultar las compras de la ruta",
		)
		return
	}

	for rowsCompras.Next() {
		var item CompraDetalleCosteo

		if err := rowsCompras.Scan(
			&item.Producto,
			&item.Unidad,
			&item.Cantidad,
			&item.Precio,
			&item.Total,
		); err != nil {
			rowsCompras.Close()
			fmt.Println("ERROR LEYENDO COMPRAS DE RUTA:", err)
			responderErrorCosteo(w, http.StatusInternalServerError, "Error al leer las compras")
			return
		}

		detalle.Compras = append(detalle.Compras, item)
		detalle.TotalCompras += item.Total
	}

	err = rowsCompras.Err()
	rowsCompras.Close()

	if err != nil {
		fmt.Println("ERROR RECORRIENDO COMPRAS DE RUTA:", err)
		responderErrorCosteo(w, http.StatusInternalServerError, "Error al recorrer las compras")
		return
	}

	// --------------------------------------------------------
	// VENTAS DE LA RUTA
	// --------------------------------------------------------

	rowsVentas, err := conectar.Db.Query(`
		SELECT
			COALESCE(sc.nombreSucursal, 'Sucursal'),
			mg.nombre,
			pc.unidadMedida,
			COALESCE(SUM(dv.pesoNeto), 0),
			CASE
				WHEN COALESCE(SUM(dv.pesoNeto), 0) <> 0
				THEN SUM(dv.pesoNeto * dv.precio) / SUM(dv.pesoNeto)
				ELSE 0
			END,
			COALESCE(SUM(dv.pesoNeto * dv.precio), 0)
		FROM detalle_venta_ruta dv
		INNER JOIN productos_clientes pc
			ON pc.id = dv.idproducto_cliente
		INNER JOIN materiales_generales mg
			ON mg.id = pc.idproducto
		LEFT JOIN sucursalesclientes sc
			ON sc.idSucursal = dv.idSucursal
			AND sc.idCliente = dv.idCliente
		WHERE dv.idruta = ?
		  AND dv.activo = 1
		GROUP BY
			dv.idSucursal,
			dv.idCliente,
			mg.id,
			mg.nombre,
			pc.unidadMedida,
			sc.nombreSucursal
		ORDER BY sc.nombreSucursal, mg.nombre
	`, idRuta)

	if err != nil {
		fmt.Println("ERROR CONSULTANDO VENTAS DE RUTA:", err)
		responderErrorCosteo(
			w,
			http.StatusInternalServerError,
			"Error al consultar las ventas de la ruta",
		)
		return
	}

	for rowsVentas.Next() {
		var item VentaDetalleCosteo

		if err := rowsVentas.Scan(
			&item.Sucursal,
			&item.Producto,
			&item.Unidad,
			&item.Cantidad,
			&item.Precio,
			&item.Total,
		); err != nil {
			rowsVentas.Close()
			fmt.Println("ERROR LEYENDO VENTAS DE RUTA:", err)
			responderErrorCosteo(w, http.StatusInternalServerError, "Error al leer las ventas")
			return
		}

		detalle.Ventas = append(detalle.Ventas, item)
		detalle.TotalVentas += item.Total
	}

	err = rowsVentas.Err()
	rowsVentas.Close()

	if err != nil {
		fmt.Println("ERROR RECORRIENDO VENTAS DE RUTA:", err)
		responderErrorCosteo(w, http.StatusInternalServerError, "Error al recorrer las ventas")
		return
	}

	responderCosteoJSON(w, http.StatusOK, detalle)
}

// ============================================================
// GUARDAR O ACTUALIZAR COSTEO DE FLETES
// POST /Ecoplanet/CosteoFletes/Guardar
// ============================================================

func GuardarCosteoFletes(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		responderErrorCosteo(w, http.StatusMethodNotAllowed, "Método no permitido")
		return
	}

	var solicitud SolicitudGuardarCosteo

	contentType := strings.ToLower(r.Header.Get("Content-Type"))

	// Aceptar solicitudes JSON o formularios.
	if strings.Contains(contentType, "application/json") {
		decoder := json.NewDecoder(r.Body)

		if err := decoder.Decode(&solicitud); err != nil {
			responderErrorCosteo(
				w,
				http.StatusBadRequest,
				"No se pudieron leer los datos enviados",
			)
			return
		}
	} else {
		if err := r.ParseForm(); err != nil {
			responderErrorCosteo(
				w,
				http.StatusBadRequest,
				"No se pudieron leer los datos enviados",
			)
			return
		}

		idRuta, err := strconv.Atoi(r.FormValue("idruta"))
		if err != nil {
			responderErrorCosteo(w, http.StatusBadRequest, "Ruta inválida")
			return
		}

		costoEcoplanet, err := strconv.ParseFloat(
			r.FormValue("costo_ecoplanet"), 64,
		)
		if err != nil {
			responderErrorCosteo(
				w,
				http.StatusBadRequest,
				"El costo de Ecoplanet es inválido",
			)
			return
		}

		costoTarimasCenter, err := strconv.ParseFloat(
			r.FormValue("costo_tarimas_center"), 64,
		)
		if err != nil {
			responderErrorCosteo(
				w,
				http.StatusBadRequest,
				"El costo de Tarimas Center es inválido",
			)
			return
		}

		solicitud.IDRuta = idRuta
		solicitud.CostoEcoplanet = costoEcoplanet
		solicitud.CostoTarimasCenter = costoTarimasCenter
	}

	// Validar los valores.
	if solicitud.IDRuta <= 0 {
		responderErrorCosteo(w, http.StatusBadRequest, "Ruta inválida")
		return
	}

	if solicitud.CostoEcoplanet < 0 {
		responderErrorCosteo(
			w,
			http.StatusBadRequest,
			"El costo de Ecoplanet no puede ser negativo",
		)
		return
	}

	if solicitud.CostoTarimasCenter < 0 {
		responderErrorCosteo(
			w,
			http.StatusBadRequest,
			"El costo de Tarimas Center no puede ser negativo",
		)
		return
	}

	// Obtener el ID y nombre del usuario de la sesión.
	usuarioTexto, usuarioNombre := utilidades.RetornarLogin(r)

	// Validar que exista un usuario autenticado.
	if strings.TrimSpace(usuarioTexto) == "" {
		fmt.Println("ERROR: No se encontró el ID del usuario en la sesión")
		responderErrorCosteo(
			w,
			http.StatusUnauthorized,
			"No se pudo identificar al usuario de la sesión",
		)
		return
	}

	// Convertir el ID del usuario a entero para MySQL.
	usuarioID, errConv := strconv.Atoi(strings.TrimSpace(usuarioTexto))
	if errConv != nil || usuarioID <= 0 {
		fmt.Println("ERROR: ID de usuario inválido:", usuarioTexto)
		responderErrorCosteo(
			w,
			http.StatusUnauthorized,
			"El identificador del usuario no es válido",
		)
		return
	}

	fmt.Println("Usuario que registra el costeo:", usuarioID, usuarioNombre)

	// Verificar que exista la ruta.
	var existeRuta int

	errSQL := conectar.Db.QueryRow(
		"SELECT COUNT(*) FROM ruta WHERE idruta = ?",
		solicitud.IDRuta,
	).Scan(&existeRuta)

	if errSQL != nil {
		fmt.Println("ERROR VALIDANDO RUTA PARA COSTEO:", errSQL)
		responderErrorCosteo(
			w,
			http.StatusInternalServerError,
			"Error al validar la ruta",
		)
		return
	}

	if existeRuta == 0 {
		responderErrorCosteo(
			w,
			http.StatusNotFound,
			"La ruta indicada no existe",
		)
		return
	}

	// Insertar el costeo o actualizar el existente.
	_, errSQL = conectar.Db.Exec(`
		INSERT INTO costeo_fletes (
			idruta,
			costo_ecoplanet,
			costo_tarimas_center,
			usuario_creacion,
			fecha_creacion
		)
		VALUES (?, ?, ?, ?, CURRENT_TIMESTAMP)
		ON DUPLICATE KEY UPDATE
			costo_ecoplanet = VALUES(costo_ecoplanet),
			costo_tarimas_center = VALUES(costo_tarimas_center),
			usuario_modificacion = ?,
			fecha_modificacion = CURRENT_TIMESTAMP
	`,
		solicitud.IDRuta,
		solicitud.CostoEcoplanet,
		solicitud.CostoTarimasCenter,
		usuarioID,
		usuarioID,
	)

	if errSQL != nil {
		fmt.Println("ERROR GUARDANDO COSTEO DE FLETES:", errSQL)
		responderErrorCosteo(
			w,
			http.StatusInternalServerError,
			"No se pudo guardar el costeo",
		)
		return
	}

	responderCosteoJSON(w, http.StatusOK, map[string]interface{}{
		"mensaje":              "Costeo guardado correctamente",
		"idruta":               solicitud.IDRuta,
		"costo_ecoplanet":      solicitud.CostoEcoplanet,
		"costo_tarimas_center": solicitud.CostoTarimasCenter,
	})
}
