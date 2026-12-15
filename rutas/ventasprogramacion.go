package rutas

import (
	"Ecoplanet/conectar"
	"Ecoplanet/utilidades"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

func NuevaVenta(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	if r.Method != http.MethodPost {
		http.Error(w, `{"success":false,"message":"Método no permitido"}`, http.StatusMethodNotAllowed)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, `{"success":false,"message":"Error procesando formulario"}`, http.StatusBadRequest)
		return
	}

	// Obtener usuario de la sesión
	usuarioID, _ := utilidades.RetornarLogin(r)

	// Convertir campos enteros
	obtenerID := func(campo string) (int, error) {
		return strconv.Atoi(strings.TrimSpace(r.FormValue(campo)))
	}

	idRuta, err := obtenerID("idruta")
	if err != nil || idRuta <= 0 {
		http.Error(w, `{"success":false,"message":"Ruta inválida"}`, http.StatusBadRequest)
		return
	}

	idCliente, err := obtenerID("idCliente")
	if err != nil || idCliente <= 0 {
		http.Error(w, `{"success":false,"message":"Selecciona un cliente válido"}`, http.StatusBadRequest)
		return
	}

	idSucursal, err := obtenerID("idSucursal")
	if err != nil || idSucursal <= 0 {
		http.Error(w, `{"success":false,"message":"Selecciona una sucursal válida"}`, http.StatusBadRequest)
		return
	}

	idProductoCliente, err := obtenerID("idproducto_cliente")
	if err != nil || idProductoCliente <= 0 {
		http.Error(w, `{"success":false,"message":"Selecciona un producto válido"}`, http.StatusBadRequest)
		return
	}

	// Convertir campos numéricos
	obtenerNumero := func(campo string, valorDefecto float64) (float64, error) {
		valor := strings.TrimSpace(r.FormValue(campo))
		if valor == "" {
			return valorDefecto, nil
		}
		return strconv.ParseFloat(valor, 64)
	}

	precio, err := obtenerNumero("precio", 0)
	if err != nil {
		http.Error(w, `{"success":false,"message":"Precio inválido"}`, http.StatusBadRequest)
		return
	}

	cantidad, err := obtenerNumero("CantidadUnidades", 0)
	if err != nil {
		http.Error(w, `{"success":false,"message":"Cantidad inválida"}`, http.StatusBadRequest)
		return
	}

	pesoVacio, err := obtenerNumero("PesoVacio", 0)
	if err != nil {
		http.Error(w, `{"success":false,"message":"Peso vacío inválido"}`, http.StatusBadRequest)
		return
	}

	pesoBruto, err := obtenerNumero("PesoBruto", 0)
	if err != nil {
		http.Error(w, `{"success":false,"message":"Peso bruto inválido"}`, http.StatusBadRequest)
		return
	}

	pesoNeto, err := obtenerNumero("pesoNeto", 0)
	if err != nil {
		http.Error(w, `{"success":false,"message":"Peso neto inválido"}`, http.StatusBadRequest)
		return
	}

	tipoCambio, err := obtenerNumero("TipoCambio", 1)
	if err != nil || tipoCambio <= 0 {
		http.Error(w, `{"success":false,"message":"Tipo de cambio inválido"}`, http.StatusBadRequest)
		return
	}

	// Guardar venta
	query := `
		INSERT INTO detalle_venta_ruta (
			idruta,
			idCliente,
			idSucursal,
			idproducto_cliente,
			ordenCompra,
			noIngreso,
			paseSalida,
			noMarchamo,
			noBascula,
			cantidadUnidades,
			pesoVacio,
			pesoBruto,
			pesoNeto,
			tipoCambio,
			motivoDescuento,
			precio,
			activo,
			creado_por
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 1, ?)
	`

	_, err = conectar.Db.Exec(
		query,
		idRuta,
		idCliente,
		idSucursal,
		idProductoCliente,
		r.FormValue("OrdenCompra"),
		r.FormValue("NoIngreso"),
		r.FormValue("paseSalida"),
		r.FormValue("NoMarchamo"),
		r.FormValue("NoBascula"),
		cantidad,
		pesoVacio,
		pesoBruto,
		pesoNeto,
		tipoCambio,
		r.FormValue("motivoDescuento"),
		precio,
		usuarioID,
	)

	if err != nil {
		fmt.Println("ERROR NUEVA VENTA:", err)
		http.Error(w, `{"success":false,"message":"Error al guardar la venta"}`, http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Venta registrada correctamente",
	})
}

func VentaDetalle(w http.ResponseWriter, r *http.Request) {
	plan := r.URL.Query().Get("plan")

	if plan == "" {
		http.Error(w, "Plan requerido", http.StatusBadRequest)
		return
	}

	query := `
		SELECT
			dvr.id,
			IFNULL(pc.codigoCliente, '') AS codigo,
			CASE
				WHEN pc.aliasArticulo IS NOT NULL
					AND pc.aliasArticulo <> ''
				THEN pc.aliasArticulo
				ELSE mg.nombre
			END AS articulo,
			IFNULL(c.nombre, '') AS cliente,
			IFNULL(sc.nombreSucursal, '') AS sucursal,
			dvr.ordenCompra,
			dvr.paseSalida,
			dvr.noMarchamo,
			dvr.noBascula,
			dvr.pesoNeto,
			dvr.precio,
			(dvr.pesoNeto * dvr.precio) AS total
		FROM detalle_venta_ruta dvr
		INNER JOIN productos_clientes pc
			ON dvr.idproducto_cliente = pc.id
		INNER JOIN materiales_generales mg
			ON pc.idproducto = mg.id
		LEFT JOIN clientes c
			ON dvr.idCliente = c.id
		LEFT JOIN sucursalesclientes sc
			ON dvr.idSucursal = sc.idSucursal
		WHERE dvr.idruta = ?
			AND dvr.activo = 1
		ORDER BY dvr.id DESC
	`

	rows, err := conectar.Db.Query(query, plan)
	if err != nil {
		fmt.Println("ERROR CONSULTA DETALLE VENTA:", err)
		http.Error(w, "Error obteniendo detalle de venta", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	type Detalle struct {
		ID       int     `json:"id"`
		Codigo   string  `json:"codigo"`
		Articulo string  `json:"articulo"`
		Cliente  string  `json:"cliente"`
		Sucursal string  `json:"sucursal"`
		Orden    string  `json:"orden"`
		Pase     string  `json:"pase"`
		Marchamo string  `json:"marchamo"`
		Bascula  string  `json:"bascula"`
		PesoNeto float64 `json:"cantidad"`
		Precio   float64 `json:"precio"`
		Total    float64 `json:"total"`
	}

	items := []Detalle{}

	for rows.Next() {
		var d Detalle

		err := rows.Scan(
			&d.ID,
			&d.Codigo,
			&d.Articulo,
			&d.Cliente,
			&d.Sucursal,
			&d.Orden,
			&d.Pase,
			&d.Marchamo,
			&d.Bascula,
			&d.PesoNeto,
			&d.Precio,
			&d.Total,
		)
		if err != nil {
			fmt.Println("ERROR SCAN DETALLE VENTA:", err)
			http.Error(w, "Error leyendo detalle de venta", http.StatusInternalServerError)
			return
		}

		items = append(items, d)
	}

	if err := rows.Err(); err != nil {
		fmt.Println("ERROR RECORRIENDO DETALLE VENTA:", err)
		http.Error(w, "Error obteniendo registros de venta", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	if err := json.NewEncoder(w).Encode(map[string]interface{}{
		"items": items,
	}); err != nil {
		fmt.Println("ERROR RESPUESTA DETALLE VENTA:", err)
	}
}

func VentaDetalleById(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	id, err := strconv.Atoi(r.URL.Query().Get("id"))
	if err != nil || id <= 0 {
		http.Error(w, `{"success":false,"message":"ID de venta inválido"}`, http.StatusBadRequest)
		return
	}

	query := `
		SELECT
			dvr.id,
			dvr.idruta,
			dvr.idCliente,
			dvr.idSucursal,
			dvr.idproducto_cliente,
			COALESCE(NULLIF(pc.aliasArticulo, ''), mg.nombre),
			IFNULL(dvr.ordenCompra, ''),
			IFNULL(dvr.noIngreso, ''),
			IFNULL(dvr.paseSalida, ''),
			IFNULL(dvr.noMarchamo, ''),
			IFNULL(dvr.noBascula, ''),
			IFNULL(dvr.cantidadUnidades, 0),
			IFNULL(dvr.pesoVacio, 0),
			IFNULL(dvr.pesoBruto, 0),
			IFNULL(dvr.pesoNeto, 0),
			IFNULL(dvr.tipoCambio, 1),
			IFNULL(dvr.motivoDescuento, ''),
			IFNULL(dvr.precio, 0)
		FROM detalle_venta_ruta dvr
		INNER JOIN productos_clientes pc
			ON pc.id = dvr.idproducto_cliente
		INNER JOIN materiales_generales mg
			ON mg.id = pc.idproducto
		WHERE dvr.id = ?
		  AND dvr.activo = 1
		LIMIT 1
	`

	var item struct {
		ID              int     `json:"id"`
		IDRuta          int     `json:"idruta"`
		ClienteID       int     `json:"cliente_id"`
		SucursalID      int     `json:"sucursal_id"`
		ProductoID      int     `json:"producto_id"`
		Articulo        string  `json:"articulo"`
		Orden           string  `json:"orden"`
		Ingreso         string  `json:"ingreso"`
		Pase            string  `json:"pase"`
		Marchamo        string  `json:"marchamo"`
		Bascula         string  `json:"bascula"`
		Cantidad        float64 `json:"cantidad"`
		PesoVacio       float64 `json:"peso_vacio"`
		PesoBruto       float64 `json:"peso_bruto"`
		PesoNeto        float64 `json:"peso_neto"`
		TipoCambio      float64 `json:"tipo_cambio"`
		MotivoDescuento string  `json:"motivo_descuento"`
		Precio          float64 `json:"precio"`
	}

	err = conectar.Db.QueryRow(query, id).Scan(
		&item.ID,
		&item.IDRuta,
		&item.ClienteID,
		&item.SucursalID,
		&item.ProductoID,
		&item.Articulo,
		&item.Orden,
		&item.Ingreso,
		&item.Pase,
		&item.Marchamo,
		&item.Bascula,
		&item.Cantidad,
		&item.PesoVacio,
		&item.PesoBruto,
		&item.PesoNeto,
		&item.TipoCambio,
		&item.MotivoDescuento,
		&item.Precio,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, `{"success":false,"message":"No se encontró la venta"}`, http.StatusNotFound)
			return
		}

		fmt.Println("ERROR CONSULTANDO VENTA:", err)
		http.Error(w, `{"success":false,"message":"Error al consultar la venta"}`, http.StatusInternalServerError)
		return
	}

	_ = json.NewEncoder(w).Encode(item)
}

func ActualizarVentaDetalle(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	responder := func(status int, success bool, mensaje string) {
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"success": success,
			"message": mensaje,
		})
	}

	if r.Method != http.MethodPost {
		responder(http.StatusMethodNotAllowed, false, "Método no permitido")
		return
	}

	if err := r.ParseForm(); err != nil {
		responder(http.StatusBadRequest, false, "Error procesando formulario")
		return
	}

	obtenerID := func(campo string) (int, error) {
		return strconv.Atoi(strings.TrimSpace(r.FormValue(campo)))
	}

	id, err := obtenerID("id")
	if err != nil || id <= 0 {
		responder(http.StatusBadRequest, false, "ID de venta inválido")
		return
	}

	idRuta, err := obtenerID("idruta")
	if err != nil || idRuta <= 0 {
		responder(http.StatusBadRequest, false, "Ruta inválida")
		return
	}

	idCliente, err := obtenerID("idCliente")
	if err != nil || idCliente <= 0 {
		responder(http.StatusBadRequest, false, "Selecciona un cliente")
		return
	}

	idSucursal, err := obtenerID("idSucursal")
	if err != nil || idSucursal <= 0 {
		responder(http.StatusBadRequest, false, "Selecciona una sucursal")
		return
	}

	idProducto, err := obtenerID("idproducto_cliente")
	if err != nil || idProducto <= 0 {
		responder(http.StatusBadRequest, false, "Selecciona un artículo")
		return
	}

	obtenerNumero := func(campo string, defecto float64) (float64, error) {
		valor := strings.TrimSpace(r.FormValue(campo))
		if valor == "" {
			return defecto, nil
		}
		return strconv.ParseFloat(valor, 64)
	}

	precio, err := obtenerNumero("precio", 0)
	if err != nil || precio < 0 {
		responder(http.StatusBadRequest, false, "Precio inválido")
		return
	}

	cantidad, err := obtenerNumero("CantidadUnidades", 0)
	if err != nil || cantidad < 0 {
		responder(http.StatusBadRequest, false, "Cantidad inválida")
		return
	}

	pesoVacio, err := obtenerNumero("PesoVacio", 0)
	if err != nil || pesoVacio < 0 {
		responder(http.StatusBadRequest, false, "Peso vacío inválido")
		return
	}

	pesoBruto, err := obtenerNumero("PesoBruto", 0)
	if err != nil || pesoBruto < 0 {
		responder(http.StatusBadRequest, false, "Peso bruto inválido")
		return
	}

	pesoNeto, err := obtenerNumero("pesoNeto", 0)
	if err != nil || pesoNeto < 0 {
		responder(http.StatusBadRequest, false, "Peso neto inválido")
		return
	}

	tipoCambio, err := obtenerNumero("TipoCambio", 1)
	if err != nil || tipoCambio <= 0 {
		responder(http.StatusBadRequest, false, "Tipo de cambio inválido")
		return
	}

	usuarioID, _ := utilidades.RetornarLogin(r)

	query := `
		UPDATE detalle_venta_ruta
		SET
			idCliente = ?,
			idSucursal = ?,
			idproducto_cliente = ?,
			ordenCompra = ?,
			noIngreso = ?,
			paseSalida = ?,
			noMarchamo = ?,
			noBascula = ?,
			cantidadUnidades = ?,
			pesoVacio = ?,
			pesoBruto = ?,
			pesoNeto = ?,
			tipoCambio = ?,
			motivoDescuento = ?,
			precio = ?,
			modificado_por = ?,
			fecha_modificacion = NOW()
		WHERE id = ?
		  AND idruta = ?
		  AND activo = 1
	`

	resultado, err := conectar.Db.Exec(
		query,
		idCliente,
		idSucursal,
		idProducto,
		strings.TrimSpace(r.FormValue("OrdenCompra")),
		strings.TrimSpace(r.FormValue("NoIngreso")),
		strings.TrimSpace(r.FormValue("paseSalida")),
		strings.TrimSpace(r.FormValue("NoMarchamo")),
		strings.TrimSpace(r.FormValue("NoBascula")),
		cantidad,
		pesoVacio,
		pesoBruto,
		pesoNeto,
		tipoCambio,
		strings.TrimSpace(r.FormValue("motivoDescuento")),
		precio,
		usuarioID,
		id,
		idRuta,
	)

	if err != nil {
		fmt.Println("ERROR ACTUALIZANDO VENTA:", err)
		responder(http.StatusInternalServerError, false, "Error al actualizar la venta")
		return
	}

	filas, err := resultado.RowsAffected()
	if err != nil {
		fmt.Println("ERROR VERIFICANDO ACTUALIZACIÓN:", err)
		responder(http.StatusInternalServerError, false, "No se pudo verificar la actualización")
		return
	}

	if filas == 0 {
		var existe int
		err = conectar.Db.QueryRow(`
			SELECT COUNT(*)
			FROM detalle_venta_ruta
			WHERE id = ? AND idruta = ? AND activo = 1
		`, id, idRuta).Scan(&existe)

		if err != nil || existe == 0 {
			responder(http.StatusNotFound, false, "La venta no existe o no pertenece a esta ruta")
			return
		}
	}

	responder(http.StatusOK, true, "Artículo actualizado con éxito")
}

// EliminarVenta realiza una eliminación lógica del detalle de venta.
// El registro se conserva en la base de datos para mantener el historial.
func EliminarVenta(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	responder := func(status int, success bool, mensaje string) {
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"success": success,
			"message": mensaje,
		})
	}

	if r.Method != http.MethodPost {
		responder(http.StatusMethodNotAllowed, false, "Método no permitido")
		return
	}

	var datos struct {
		ID       int    `json:"id"`
		Usuario  string `json:"usuario"`
		Password string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&datos); err != nil {
		responder(http.StatusBadRequest, false, "Solicitud inválida")
		return
	}

	if datos.ID <= 0 {
		responder(http.StatusBadRequest, false, "ID de venta inválido")
		return
	}

	if strings.TrimSpace(datos.Usuario) == "" || datos.Password == "" {
		responder(http.StatusUnauthorized, false, "Debe ingresar usuario y contraseña")
		return
	}

	// La ruta se define en el backend; el HTML no necesita enviarla.
	const rutaModulo = "/Ecoplanet/programacionCarga"
	if !ValidarAutorizacion(strings.TrimSpace(datos.Usuario), datos.Password, rutaModulo) {
		responder(http.StatusForbidden, false, "Credenciales inválidas o usuario sin permisos para este módulo")
		return
	}

	usuarioID, _ := utilidades.RetornarLogin(r)

	query := `
		UPDATE detalle_venta_ruta
		SET
			activo = 0,
			modificado_por = ?,
			fecha_modificacion = NOW()
		WHERE id = ?
		  AND activo = 1
	`

	resultado, err := conectar.Db.Exec(query, usuarioID, datos.ID)
	if err != nil {
		fmt.Println("ERROR ELIMINANDO VENTA:", err)
		responder(http.StatusInternalServerError, false, "Error al eliminar la venta")
		return
	}

	filas, err := resultado.RowsAffected()
	if err != nil {
		fmt.Println("ERROR VERIFICANDO ELIMINACIÓN DE VENTA:", err)
		responder(http.StatusInternalServerError, false, "No se pudo verificar la eliminación")
		return
	}

	if filas == 0 {
		responder(http.StatusNotFound, false, "La venta no existe o ya fue eliminada")
		return
	}

	responder(http.StatusOK, true, "Venta eliminada correctamente")
}

// ValidarAutorizacion valida las credenciales del usuario y comprueba
// que tenga acceso administrativo al módulo identificado por su ruta.
// La ruta se busca en links.enlace y el permiso se valida en
// linkusuarioaccesos.
func ValidarAutorizacion(usuario, password, ruta string) bool {
	usuario = strings.TrimSpace(usuario)
	ruta = strings.TrimSpace(ruta)

	if usuario == "" || password == "" || ruta == "" {
		return false
	}

	var (
		idUsuario  int
		passwordDB string
		estado     int
	)

	err := conectar.Db.QueryRow(`
		SELECT idusuario, password, estado
		FROM usuario
		WHERE usuario = ?
		LIMIT 1
	`, usuario).Scan(&idUsuario, &passwordDB, &estado)

	if err != nil {
		fmt.Println("ERROR VALIDANDO USUARIO:", err)
		return false
	}

	if estado != 1 {
		return false
	}

	if err := bcrypt.CompareHashAndPassword(
		[]byte(passwordDB),
		[]byte(password),
	); err != nil {
		return false
	}

	// Buscar el enlace mediante la ruta guardada en links.enlace.
	var idLink int

	err = conectar.Db.QueryRow(`
		SELECT idLinks
		FROM Links
		WHERE LOWER(TRIM(enlace)) = LOWER(TRIM(?))
		LIMIT 1
	`, ruta).Scan(&idLink)

	if err != nil {
		fmt.Println("ERROR BUSCANDO ENLACE POR RUTA:", err)
		return false
	}

	// Confirmar que el usuario tenga acceso administrativo al enlace.
	var tienePermiso int

	err = conectar.Db.QueryRow(`
		SELECT EXISTS (
			SELECT 1
			FROM linkUsuarioAccesos lua
			WHERE lua.idUsuario = ?
			  AND lua.idLink = ?
			  AND lua.idTipoAcceso = 1
		)
	`, idUsuario, idLink).Scan(&tienePermiso)

	if err != nil {
		fmt.Println("ERROR VALIDANDO PERMISO:", err)
		return false
	}

	return tienePermiso == 1
}

// Alias para mantener compatibilidad con controladores existentes.
func ValidarAutorizacionPorRuta(usuario, password, ruta string) bool {
	return ValidarAutorizacion(usuario, password, ruta)
}

func CerrarVenta(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"message": "Método no permitido",
		})
		return
	}

	var req struct {
		IDRuta int `json:"idruta"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"message": "Error leyendo datos",
		})
		return
	}

	if req.IDRuta <= 0 {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"message": "Ruta inválida",
		})
		return
	}

	// Validar que exista al menos un detalle de venta.
	var total int

	err := conectar.Db.QueryRow(`
		SELECT COUNT(*)
		FROM detalle_venta_ruta
		WHERE idruta = ?
	`, req.IDRuta).Scan(&total)

	if err != nil {
		http.Error(w, "Error validando detalle de venta",
			http.StatusInternalServerError)
		return
	}

	if total == 0 {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"message": "La venta no tiene artículos",
		})
		return
	}

	// Deshabilitar únicamente la venta.
	resultado, err := conectar.Db.Exec(`
		UPDATE ruta
		SET estado_venta = 'DESHABILITADO',
		    fecha_update = NOW()
		WHERE idruta = ?
	`, req.IDRuta)

	if err != nil {
		http.Error(w, "Error cerrando venta",
			http.StatusInternalServerError)
		return
	}

	filas, err := resultado.RowsAffected()
	if err != nil || filas == 0 {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"message": "No se encontró la ruta",
		})
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Venta guardada correctamente",
	})
}
