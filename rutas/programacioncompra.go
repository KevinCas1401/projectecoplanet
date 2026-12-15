package rutas

import (
	"Ecoplanet/conectar"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

func ValidarAutorizacionCompra(
	usuario string,
	password string,
	idLink int,
) bool {

	var idUsuario int
	var passwordDB string
	var estado int

	err := conectar.Db.QueryRow(`
        SELECT
            idusuario,
            password,
            estado
        FROM usuario
        WHERE usuario = ?
        LIMIT 1
    `,
		usuario,
	).Scan(
		&idUsuario,
		&passwordDB,
		&estado,
	)

	if err != nil {

		fmt.Println("Usuario no encontrado")

		return false
	}

	// ====================================
	// VALIDAR ESTADO
	// ====================================

	if estado != 1 {

		fmt.Println("Usuario inactivo")

		return false
	}

	// ====================================
	// VALIDAR PASSWORD
	// ====================================

	err = bcrypt.CompareHashAndPassword(
		[]byte(passwordDB),
		[]byte(password),
	)

	if err != nil {

		fmt.Println("Password incorrecto")

		return false
	}

	// ====================================
	// VALIDAR SI ES ADMIN EN ESE LINK
	// ====================================

	var total int

	err = conectar.Db.QueryRow(`
        SELECT COUNT(*)
        FROM linkUsuarioAccesos
        WHERE idUsuario = ?
        AND idLink = ?
        AND idTipoAcceso = 1
    `,
		idUsuario,
		idLink,
	).Scan(&total)

	if err != nil {

		fmt.Println("Error validando permisos", err)

		return false
	}

	if total == 0 {

		fmt.Println("No tiene permisos admin")

		return false
	}

	return true
}

func ValidarCambiosCompra(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"ok":      false,
			"mensaje": "Método no permitido",
		})
		return
	}

	var req struct {
		Usuario  string `json:"usuario"`
		Password string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"ok":      false,
			"mensaje": "Error leyendo las credenciales",
		})
		return
	}

	req.Usuario = strings.TrimSpace(req.Usuario)

	if req.Usuario == "" || req.Password == "" {
		json.NewEncoder(w).Encode(map[string]interface{}{
			"ok":      false,
			"mensaje": "Ingresa usuario y contraseña",
		})
		return
	}

	// Validar credenciales y autorización para la ruta.
	autorizado := ValidarAutorizacion(
		req.Usuario,
		req.Password,
		"/Ecoplanet/programacionCarga",
	)

	if !autorizado {
		json.NewEncoder(w).Encode(map[string]interface{}{
			"ok":      false,
			"mensaje": "Credenciales incorrectas o sin autorización de administrador",
		})
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"ok": true,
	})
}

func ProductosProgramacionCarga(
	w http.ResponseWriter,
	r *http.Request,
) {

	type Producto struct {
		ID       int     `json:"id"`
		Codigo   string  `json:"codigo"`
		Articulo string  `json:"articulo"`
		Unidad   string  `json:"unidad"`
		Precio   float64 `json:"precio"`
	}

	idSucursal := r.URL.Query().Get("idSucursal")

	rows, err := conectar.Db.Query(`
        SELECT
            ps.idProductoSucursal,
            ps.codigoProductoSucursal,
            p.nombreproducto,
            um.nombreunidad,
            ps.precio
        FROM productosucursal ps
        INNER JOIN producto p
            ON p.idproducto = ps.idproducto
        INNER JOIN unidadmedida um
            ON um.idunidadmedida = p.idunidadmedida
        WHERE ps.idsucursal = ?
        AND ps.estado = 1
        ORDER BY p.nombreproducto ASC
    `,
		idSucursal,
	)

	if err != nil {

		http.Error(
			w,
			"Error obteniendo productos",
			http.StatusInternalServerError,
		)

		return
	}

	defer rows.Close()

	var lista []Producto

	for rows.Next() {

		var p Producto

		err := rows.Scan(
			&p.ID,
			&p.Codigo,
			&p.Articulo,
			&p.Unidad,
			&p.Precio,
		)

		if err != nil {
			continue
		}

		lista = append(lista, p)
	}

	w.Header().Set(
		"Content-Type",
		"application/json",
	)

	json.NewEncoder(w).Encode(lista)
}
