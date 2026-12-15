package rutas

import (
	"Ecoplanet/conectar"
	"Ecoplanet/utilidades"
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
)

// AREA PROVEEDORES.
func CreateProveedores(w http.ResponseWriter, r *http.Request) {

	tpl := template.Must(template.ParseFiles(
		"templates/principal/proveedoresMaterial.html",
		menuOpciones,
		layoutBase,
	))

	data, err := datosBase(w, r)
	if err != nil {
		return
	}

	rows, err := conectar.Db.Query(`
		SELECT id, nombre, estado
		FROM proveedores
		ORDER BY nombre ASC
	`)
	if err != nil {
		fmt.Println("ERROR QUERY:", err)
	}
	defer rows.Close()

	type Proveedor struct {
		Id     int
		Nombre string
		Estado string
	}

	var lista []Proveedor

	for rows.Next() {
		var p Proveedor
		err := rows.Scan(&p.Id, &p.Nombre, &p.Estado)
		if err != nil {
			fmt.Println("ERROR SCAN:", err)
			continue
		}
		lista = append(lista, p)
	}

	data["proveedores"] = lista

	css, mensaje := utilidades.RetornarMensajeFlash(w, r)
	data["flash_css"] = css
	data["flash_mensaje"] = mensaje

	err = tpl.ExecuteTemplate(w, "layout", data)
	if err != nil {
		fmt.Println("ERROR TEMPLATE:", err)
	}
}

func EditarProveedores(w http.ResponseWriter, r *http.Request) {

	if r.Method != "POST" {
		http.Redirect(w, r, "/Ecoplanet/Proveedores_Materiales", http.StatusSeeOther)
		return
	}

	id := r.FormValue("id")
	nombre := r.FormValue("nombre")
	estado := r.FormValue("estado")

	if id == "" || nombre == "" || estado == "" {
		utilidades.MensajesFlash(w, r, "danger", "Datos incompletos")
		http.Redirect(w, r, "/Ecoplanet/Proveedores_Materiales", http.StatusSeeOther)
		return
	}

	_, err := conectar.Db.Exec(`
		UPDATE proveedores
		SET nombre = ?, estado = ?
		WHERE id = ?
	`, nombre, estado, id)

	if err != nil {
		fmt.Println("ERROR UPDATE:", err)
		utilidades.MensajesFlash(w, r, "danger", "Error al actualizar proveedor")
	} else {
		utilidades.MensajesFlash(w, r, "success", "Proveedor actualizado correctamente")
	}

	http.Redirect(w, r, "/Ecoplanet/Proveedores_Materiales", http.StatusSeeOther)
}

func CrearProveedor(w http.ResponseWriter, r *http.Request) {

	if r.Method != "POST" {
		http.Redirect(w, r, "/Ecoplanet/Proveedores_Materiales", http.StatusSeeOther)
		return
	}

	nombre := r.FormValue("nombre")

	if nombre == "" {
		utilidades.MensajesFlash(w, r, "danger", "Ingrese nombre del proveedor")
		http.Redirect(w, r, "/Ecoplanet/Proveedores_Materiales", http.StatusSeeOther)
		return
	}

	_, err := conectar.Db.Exec(`
		INSERT INTO proveedores (nombre, estado)
		VALUES (?, 'activo')
	`, nombre)

	if err != nil {
		fmt.Println("ERROR INSERT:", err)
		utilidades.MensajesFlash(w, r, "danger", "Error al crear proveedor")
	} else {
		utilidades.MensajesFlash(w, r, "success", "Proveedor creado correctamente")
	}

	http.Redirect(w, r, "/Ecoplanet/Proveedores_Materiales", http.StatusSeeOther)
}

//SUCURALES PROVEEDORES

func ListarSucursales(w http.ResponseWriter, r *http.Request) {

	id := r.URL.Query().Get("id")

	rows, err := conectar.Db.Query(`
	SELECT idSucursal, nombreSucursal, direccionFiscal, direccionCarga
	FROM sucursalesproveedores
	WHERE idProveedor = ?
	`, id)

	if err != nil {
		http.Error(w, "Error al consultar", http.StatusInternalServerError)
		return
	}

	type Sucursal struct {
		ID              string `json:"id"`
		Nombre          string `json:"nombre"`
		DireccionFiscal string `json:"direccionFiscal"`
		DireccionCarga  string `json:"direccionCarga"`
	}

	var lista []Sucursal

	for rows.Next() {
		var s Sucursal
		rows.Scan(&s.ID, &s.Nombre, &s.DireccionFiscal, &s.DireccionCarga)
		lista = append(lista, s)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(lista)
}

func CrearSucursal(w http.ResponseWriter, r *http.Request) {

	if r.Method != "POST" {
		http.Redirect(w, r, "/Ecoplanet/Proveedores_Materiales", http.StatusSeeOther)
		return
	}

	idProveedor := r.FormValue("idProveedor")
	sucursal := r.FormValue("sucursal")

	if idProveedor == "" || sucursal == "" {
		utilidades.MensajesFlash(w, r, "danger", "Datos incompletos en sucursal")
		http.Redirect(w, r, "/Ecoplanet/Proveedores_Materiales", http.StatusSeeOther)
		return
	}

	// DEBUG (MUY IMPORTANTE)
	fmt.Println("ID PROVEEDOR:", idProveedor)
	fmt.Println("SUCURSAL:", sucursal)

	_, err := conectar.Db.Exec(`
		INSERT INTO sucursalesproveedores 
		(idProveedor, nombreSucursal, direccionCarga, direccionFiscal, correo, telefono, nombreContacto, diasCredito, nombreBanco, numeroCuenta, nit)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`,
		idProveedor,
		sucursal,
		r.FormValue("direccionCarga"),
		r.FormValue("direccionFiscal"),
		r.FormValue("correo"),
		r.FormValue("telefono"),
		r.FormValue("contacto"),
		r.FormValue("diasCredito"),
		r.FormValue("banco"),
		r.FormValue("cuenta"),
		r.FormValue("nit"),
	)

	if err != nil {
		fmt.Println("ERROR INSERT SUCURSAL:", err)
		utilidades.MensajesFlash(w, r, "danger", "Error al crear sucursal")
	} else {
		utilidades.MensajesFlash(w, r, "success", "Sucursal creada correctamente")
	}

	w.Write([]byte("OK"))
}

func ObtenerSucursal(w http.ResponseWriter, r *http.Request) {

	if r.Method != "POST" {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	idSucursal := r.FormValue("idSucursal")
	fmt.Println("ID RECIBIDO PARA EDITAR:", idSucursal)

	if idSucursal == "" {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}

	row := conectar.Db.QueryRow(`
		SELECT idSucursal, idProveedor, nombreSucursal, direccionCarga, direccionFiscal,
		       correo, telefono, nombreContacto, diasCredito,
		       nombreBanco, numeroCuenta, nit
		FROM sucursalesproveedores
		WHERE idSucursal = ?
	`, idSucursal)

	var s struct {
		ID              string
		IDProveedor     string
		Nombre          string
		DireccionCarga  string
		DireccionFiscal string
		Correo          string
		Telefono        string
		Contacto        string
		DiasCredito     string
		Banco           string
		Cuenta          string
		Nit             string
	}

	err := row.Scan(
		&s.ID,
		&s.IDProveedor,
		&s.Nombre,
		&s.DireccionCarga,
		&s.DireccionFiscal,
		&s.Correo,
		&s.Telefono,
		&s.Contacto,
		&s.DiasCredito,
		&s.Banco,
		&s.Cuenta,
		&s.Nit,
	)

	if err != nil {
		fmt.Println("ERROR QUERY:", err)
		http.Error(w, "No se encontró la sucursal", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(s)
}

func EditarSucursal(w http.ResponseWriter, r *http.Request) {

	if r.Method != "POST" {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	id := r.FormValue("idSucursal")

	if id == "" {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}

	_, err := conectar.Db.Exec(`
		UPDATE sucursalesproveedores SET
			nombreSucursal = ?,
			direccionCarga = ?,
			direccionFiscal = ?,
			correo = ?,
			telefono = ?,
			nombreContacto = ?,
			diasCredito = ?,
			nombreBanco = ?,
			numeroCuenta = ?,
			nit = ?
		WHERE idSucursal = ?
	`,
		r.FormValue("sucursal"),
		r.FormValue("direccionCarga"),
		r.FormValue("direccionFiscal"),
		r.FormValue("correo"),
		r.FormValue("telefono"),
		r.FormValue("contacto"),
		r.FormValue("diasCredito"),
		r.FormValue("banco"),
		r.FormValue("cuenta"),
		r.FormValue("nit"),
		id,
	)

	if err != nil {
		fmt.Println("ERROR UPDATE:", err)
		http.Error(w, "Error al actualizar sucursal", http.StatusInternalServerError)
		return
	}

	w.Write([]byte("OK"))
}
