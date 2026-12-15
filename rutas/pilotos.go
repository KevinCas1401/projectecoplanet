package rutas

import (
	"Ecoplanet/conectar"
	"Ecoplanet/modelos"
	"Ecoplanet/utilidades"
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"strings"
)

// ACA PARA PILOTOS
func Pilotos(w http.ResponseWriter, r *http.Request) {

	// 🔥 obtener datos base (usuario, empresa, etc.)
	data, err := datosBase(w, r)
	if err != nil {
		return
	}

	// 🔥 obtener pilotos desde DB
	pilotos, err := ObtenerPilotos()
	if err != nil {
		http.Error(w, "Error al obtener pilotos", http.StatusInternalServerError)
		return
	}

	// 🔥 enviar al template
	data["pilotos"] = pilotos

	// 🔥 render template
	tpl := template.Must(template.ParseFiles(
		"templates/principal/pilotos.html",
		menuOpciones,
		layoutBase,
	))

	err = tpl.ExecuteTemplate(w, "layout", data)
	if err != nil {
		fmt.Println("❌ ERROR RENDER PILOTOS:", err)
	}
}

func ObtenerPilotos() ([]modelos.Piloto, error) {

	rows, err := conectar.Db.Query(`
		SELECT id, nombre, dpi, fecha_nacimiento, numero_licencia, tipo_licencia, fecha_vencimiento, telefono, estado 
		FROM pilotos ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var pilotos []modelos.Piloto

	for rows.Next() {
		var p modelos.Piloto

		err := rows.Scan(
			&p.Id,
			&p.Nombre,
			&p.Dpi,
			&p.Fechanac,
			&p.Licencia,
			&p.Tipo,
			&p.Fechaven,
			&p.Telefono,
			&p.Estado,
		)
		if err != nil {
			return nil, err
		}

		pilotos = append(pilotos, p)
	}

	return pilotos, nil
}

func RegistroPiloto(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/Ecoplanet/Pilotos", http.StatusSeeOther)
		return
	}

	nombre := strings.TrimSpace(r.FormValue("nombre"))
	dpi := strings.TrimSpace(r.FormValue("dpi"))
	fechanac := strings.TrimSpace(r.FormValue("fechaNacimiento"))
	licencia := strings.TrimSpace(r.FormValue("noLicencia"))
	tipoLicencia := strings.TrimSpace(r.FormValue("tipoLicencia"))
	fechavenc := strings.TrimSpace(r.FormValue("fechaVencimiento"))
	telefono := strings.TrimSpace(r.FormValue("telefono"))
	estado := strings.TrimSpace(r.FormValue("estado"))

	if nombre == "" || dpi == "" {
		utilidades.MensajesFlash(w, r, "danger", "Nombre y DPI son obligatorios")
		http.Redirect(w, r, "/Ecoplanet/Pilotos", http.StatusSeeOther)
		return
	}

	_, err := conectar.Db.Exec(`
		INSERT INTO pilotos 
		(nombre, dpi, fecha_nacimiento, numero_licencia, tipo_licencia, fecha_vencimiento, telefono, estado) 
		VALUES (?,?,?,?,?,?,?,?)`,
		nombre, dpi, fechanac, licencia, tipoLicencia, fechavenc, telefono, estado,
	)

	if err != nil {
		fmt.Println("❌ ERROR REGISTRAR PILOTO:", err)
		utilidades.MensajesFlash(w, r, "danger", "Error al registrar piloto")
		http.Redirect(w, r, "/Ecoplanet/Pilotos", http.StatusSeeOther)
		return
	}

	utilidades.MensajesFlash(w, r, "success", "Piloto creado correctamente")
	http.Redirect(w, r, "/Ecoplanet/Pilotos", http.StatusSeeOther)
}

func EditarPiloto(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	type Respuesta struct {
		Ok      bool   `json:"ok"`
		Mensaje string `json:"mensaje"`
	}

	w.Header().Set("Content-Type", "application/json")

	id := strings.TrimSpace(r.FormValue("idPiloto"))

	nombre := strings.TrimSpace(r.FormValue("nombre"))
	dpi := strings.TrimSpace(r.FormValue("dpi"))
	fechanac := strings.TrimSpace(r.FormValue("fechaNacimiento"))
	licencia := strings.TrimSpace(r.FormValue("noLicencia"))
	tipoLicencia := strings.TrimSpace(r.FormValue("tipoLicencia"))
	fechavenc := strings.TrimSpace(r.FormValue("fechaVencimiento"))
	telefono := strings.TrimSpace(r.FormValue("telefono"))
	estado := strings.TrimSpace(r.FormValue("estado"))

	usuario := strings.TrimSpace(r.FormValue("usuario"))
	password := r.FormValue("password")

	if id == "" {
		json.NewEncoder(w).Encode(Respuesta{
			Ok:      false,
			Mensaje: "ID del piloto inválido.",
		})
		return
	}

	if nombre == "" || dpi == "" {
		json.NewEncoder(w).Encode(Respuesta{
			Ok:      false,
			Mensaje: "Nombre y DPI son obligatorios.",
		})
		return
	}

	//=========================================
	// VALIDAR AUTORIZACIÓN
	//=========================================
	if !ValidarAutorizacionCompra(usuario, password, 17) {

		json.NewEncoder(w).Encode(Respuesta{
			Ok:      false,
			Mensaje: "Usuario o contraseña incorrectos.",
		})
		return
	}

	_, err := conectar.Db.Exec(`
		UPDATE pilotos SET
			nombre = ?,
			dpi = ?,
			fecha_nacimiento = ?,
			numero_licencia = ?,
			tipo_licencia = ?,
			fecha_vencimiento = ?,
			telefono = ?,
			estado = ?
		WHERE id = ?`,
		nombre,
		dpi,
		fechanac,
		licencia,
		tipoLicencia,
		fechavenc,
		telefono,
		estado,
		id,
	)

	if err != nil {
		fmt.Println("❌ ERROR EDITAR PILOTO:", err)

		json.NewEncoder(w).Encode(Respuesta{
			Ok:      false,
			Mensaje: "Error al actualizar el piloto.",
		})
		return
	}

	json.NewEncoder(w).Encode(Respuesta{
		Ok:      true,
		Mensaje: "Piloto actualizado correctamente.",
	})
}
