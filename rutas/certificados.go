package rutas

import (
	"Ecoplanet/conectar"
	"database/sql"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gopkg.in/gomail.v2"
)

// ESTO PARA CARGAR PAGINA DE CERTIFICADOS.
func VerCertificados(w http.ResponseWriter, r *http.Request) {

	data, err := datosBase(w, r)
	if err != nil {
		return
	}

	// 🔥 de momento sin base de datos
	data["Certificados"] = []interface{}{}

	tpl := template.Must(template.ParseFiles(
		"templates/principal/Certificadosadmin.html",
		menuOpciones,
		layoutBase,
	))

	_ = tpl.ExecuteTemplate(w, "layout", data)
}

func ListarCertificados(w http.ResponseWriter, r *http.Request) {

	inicio := r.URL.Query().Get("inicio")
	fin := r.URL.Query().Get("fin")

	query := `
	SELECT 
		c.idCertificado,
		p.nombre AS proveedor,
		s.nombreSucursal,
		c.nombreCertificado,
		c.fechaInicio,
		c.fechaCertificado,
		c.observaciones,
		c.archivo
	FROM certificados c
	JOIN sucursalesproveedores s ON c.idSucursalProveedor = s.idSucursal
	JOIN proveedores p ON s.idProveedor = p.id
	`

	var rows *sql.Rows
	var err error

	if inicio != "" && fin != "" {

		query += ` WHERE c.fechaInicio <= ? AND c.fechaCertificado >= ?`

		rows, err = conectar.Db.Query(
			query+" ORDER BY c.fechaInicio ASC, c.fechaCertificado ASC",
			fin,
			inicio,
		)

	} else {

		rows, err = conectar.Db.Query(
			query + " ORDER BY c.fechaInicio ASC, c.fechaCertificado ASC",
		)
	}

	if err != nil {
		http.Error(w, "Error al consultar certificados", http.StatusInternalServerError)
		return
	}

	defer rows.Close()

	type Certificado struct {
		Id        int    `json:"id"`
		Proveedor string `json:"proveedor"`
		Sucursal  string `json:"sucursal"`
		Nombre    string `json:"nombre"`
		FechaIni  string `json:"fechaInicio"`
		FechaFin  string `json:"fechaFin"`
		Obs       string `json:"obs"`
		Archivo   string `json:"archivo"`
	}

	var lista []Certificado

	for rows.Next() {

		var c Certificado

		err := rows.Scan(
			&c.Id,
			&c.Proveedor,
			&c.Sucursal,
			&c.Nombre,
			&c.FechaIni,
			&c.FechaFin,
			&c.Obs,
			&c.Archivo,
		)

		if err != nil {
			fmt.Println("ERROR:", err)
			continue
		}

		// Ruta protegida para descargar únicamente este certificado
		c.Archivo = "/Ecoplanet/Certificados/Descargar?id=" + fmt.Sprint(c.Id)

		lista = append(lista, c)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(lista)
}

func DescargarCertificadoLink(w http.ResponseWriter, r *http.Request) {

	// Evitar caché
	w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate, max-age=0")
	w.Header().Set("Pragma", "no-cache")
	w.Header().Set("Expires", "0")

	id := r.URL.Query().Get("id")

	if id == "" {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}

	var archivo string

	err := conectar.Db.QueryRow(`
		SELECT archivo
		FROM certificados
		WHERE idCertificado = ?
	`, id).Scan(&archivo)

	if err == sql.ErrNoRows {
		http.Error(w, "Certificado no encontrado", http.StatusNotFound)
		return
	}

	if err != nil {
		http.Error(w, "Error del servidor", http.StatusInternalServerError)
		return
	}

	// Obtener únicamente el nombre del archivo
	archivo = filepath.Base(archivo)

	ruta := filepath.Join("public", "certificados", archivo)

	if _, err := os.Stat(ruta); os.IsNotExist(err) {
		http.Error(w, "Archivo no encontrado", http.StatusNotFound)
		return
	}

	// Forzar descarga
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set(
		"Content-Disposition",
		"attachment; filename=\""+archivo+"\"",
	)

	http.ServeFile(w, r, ruta)
}

func ListarProveedores(w http.ResponseWriter, r *http.Request) {

	rows, err := conectar.Db.Query(`
		SELECT id, nombre 
		FROM proveedores
		WHERE estado = 'ACTIVO'
		ORDER BY nombre ASC
	`)
	if err != nil {
		fmt.Println("ERROR QUERY:", err)
		http.Error(w, "Error al consultar proveedores", 500)
		return
	}
	defer rows.Close()

	type Proveedor struct {
		Id     int    `json:"id"`
		Nombre string `json:"nombre"`
	}

	var lista []Proveedor

	for rows.Next() {
		var p Proveedor
		err := rows.Scan(&p.Id, &p.Nombre)
		if err != nil {
			fmt.Println("ERROR SCAN:", err)
			continue
		}
		lista = append(lista, p)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(lista)
}

func EliminarCertificado(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	//===============================
	// DATOS RECIBIDOS DEL FRONTEND
	//===============================

	id := r.FormValue("id")
	usuario := strings.TrimSpace(r.FormValue("usuario"))
	password := r.FormValue("password")

	if id == "" {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}

	//===============================
	// VALIDAR AUTORIZACIÓN
	//===============================

	if !ValidarAutorizacionCompra(usuario, password, 12) {

		w.Header().Set("Content-Type", "application/json")

		json.NewEncoder(w).Encode(map[string]interface{}{
			"ok":      false,
			"mensaje": "Usuario o contraseña incorrectos, o no posee permisos.",
		})

		return
	}

	//===============================
	// OBTENER ARCHIVO
	//===============================

	var archivo string

	err := conectar.Db.QueryRow(`
		SELECT archivo
		FROM certificados
		WHERE idCertificado=?
	`, id).Scan(&archivo)

	if err != nil {
		http.Error(w, "Certificado no encontrado", http.StatusNotFound)
		return
	}

	//===============================
	// ELIMINAR REGISTRO
	//===============================

	_, err = conectar.Db.Exec(`
		DELETE FROM certificados
		WHERE idCertificado=?
	`, id)

	if err != nil {
		http.Error(w, "Error eliminando certificado", http.StatusInternalServerError)
		return
	}

	//===============================
	// ELIMINAR PDF
	//===============================

	ruta := filepath.Join("public", "certificados", archivo)

	if _, err := os.Stat(ruta); err == nil {
		_ = os.Remove(ruta)
	}

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(map[string]interface{}{
		"ok":      true,
		"mensaje": "Certificado eliminado correctamente",
	})
}
func CrearCertificado(w http.ResponseWriter, r *http.Request) {

	err := r.ParseMultipartForm(10 << 20)
	if err != nil {
		http.Error(w, "Error al procesar formulario", http.StatusInternalServerError)
		return
	}

	idSucursal := r.FormValue("idSucursal")
	nombre := r.FormValue("nombre")
	fechaInicio := r.FormValue("fechaInicio")
	fechaFin := r.FormValue("fecha")
	obs := r.FormValue("observaciones")

	if idSucursal == "" || nombre == "" || fechaInicio == "" || fechaFin == "" {
		http.Error(w, "Datos incompletos", http.StatusBadRequest)
		return
	}

	file, handler, err := r.FormFile("archivo")
	if err != nil {
		http.Error(w, "Archivo requerido", http.StatusBadRequest)
		return
	}
	defer file.Close()

	ext := strings.ToLower(filepath.Ext(handler.Filename))
	if ext != ".pdf" {
		http.Error(w, "Solo se permiten archivos PDF", http.StatusBadRequest)
		return
	}

	// Nombre único
	nombreArchivo := fmt.Sprintf("cert_%d%s", time.Now().UnixNano(), ext)

	// Ruta donde se guardará
	rutaDestino := filepath.Join("public", "certificados", nombreArchivo)

	// Crear carpeta si no existe
	err = os.MkdirAll(filepath.Dir(rutaDestino), 0755)
	if err != nil {
		http.Error(w, "Error creando carpeta", http.StatusInternalServerError)
		return
	}

	destino, err := os.Create(rutaDestino)
	if err != nil {
		http.Error(w, "Error guardando archivo", http.StatusInternalServerError)
		return
	}
	defer destino.Close()

	_, err = io.Copy(destino, file)
	if err != nil {
		http.Error(w, "Error escribiendo archivo", http.StatusInternalServerError)
		return
	}

	idUsuario := ObtenerIDUsuario(r)
	if idUsuario == 0 {
		http.Error(w, "No autorizado", http.StatusUnauthorized)
		return
	}

	_, err = conectar.Db.Exec(`
		INSERT INTO certificados (
			idSucursalProveedor,
			nombreCertificado,
			fechaInicio,
			fechaCertificado,
			observaciones,
			archivo,
			idUsuarioCrea
		)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`,
		idSucursal,
		nombre,
		fechaInicio,
		fechaFin,
		obs,
		nombreArchivo,
		idUsuario,
	)

	if err != nil {

		// Eliminar el archivo si falla la BD
		_ = os.Remove(rutaDestino)

		fmt.Println("ERROR BD:", err)
		http.Error(w, "Error al guardar certificado", http.StatusInternalServerError)
		return
	}

	// ============================================
	// ENVIAR CORREO AL CONTACTO DE LA SUCURSAL
	// ============================================

	correo, contacto, sucursal, err := ObtenerDatosCorreoSucursal(idSucursal)

	if err != nil {
		fmt.Println("Error obteniendo datos del correo:", err)
	} else if correo != "" {

		go func() {

			err := EnviarCorreoNuevoCertificado(
				correo,
				contacto,
				sucursal,
				nombre,
				rutaDestino,
			)

			if err != nil {
				fmt.Println("Error enviando correo:", err)
			}

		}()

	}

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(map[string]string{
		"mensaje": "Certificado guardado correctamente",
	})
}

func ObtenerDatosCorreoSucursal(idSucursal string) (correo, contacto, sucursal string, err error) {

	err = conectar.Db.QueryRow(`
		SELECT
			correo,
			nombreContacto,
			nombreSucursal
		FROM sucursalesproveedores
		WHERE idSucursal = ?
	`, idSucursal).Scan(&correo, &contacto, &sucursal)

	return
}

func EnviarCorreoNuevoCertificado(
	correoDestino string,
	contacto string,
	sucursal string,
	certificado string,
	rutaPDF string,
) error {

	m := gomail.NewMessage()

	m.SetHeader("From", "no-reply@ecoplanetreciclaje.com")
	m.SetHeader("To", correoDestino)
	m.SetHeader("Subject", "Nuevo certificado disponible")

	cuerpo := fmt.Sprintf(`
	<html>

	<body style="font-family:Arial,sans-serif;">

	<h2 style="color:#16a34a;">
		ECOPLANET DE GUATEMALA
	</h2>

	<p>
		Buen día <b>%s</b>,
	</p>

	<p>
		Le informamos que se ha cargado un nuevo certificado en nuestro sistema.
	</p>

	<table cellpadding="6">

	<tr>
		<td><b>Sucursal:</b></td>
		<td>%s</td>
	</tr>

	<tr>
		<td><b>Certificado:</b></td>
		<td>%s</td>
	</tr>

	</table>

	<br>

	<p>
		Puede descargarlo ingresando al siguiente enlace:
	</p>

	<p>
		<a href="https://ecoplanetreciclaje.com/Ecoplanet/Empresas">
			https://ecoplanetreciclaje.com/Ecoplanet/Empresas
		</a>
	</p>

	<p>
		El certificado también se adjunta a este correo.
	</p>

	<br>

	<p>
		Saludos cordiales.
	</p>

	<b>ECOPLANET DE GUATEMALA</b>

	</body>
	</html>
	`, contacto, sucursal, certificado)

	m.SetBody("text/html", cuerpo)

	m.Attach(rutaPDF)

	d := gomail.NewDialer(
		"smtp.emolus.com",
		587,
		"operacionesecoplanet@grupo-sitsa.com",
		"b5c68AM7",
	)

	d.SSL = false

	return d.DialAndSend(m)
}
