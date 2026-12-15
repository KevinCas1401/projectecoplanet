package rutas

import (
	"Ecoplanet/conectar"
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

//ACA PARA CREAR USUARIOS A EMPRESAS.

type UsuarioEmpresa struct {
	Id     int    `json:"id"`
	Correo string `json:"correo"`
	Nombre string `json:"nombre"`
	Dpi    string `json:"dpi"`
	Estado string `json:"estado"`
}

func VerUsuariosEmpresas(w http.ResponseWriter, r *http.Request) {

	data, err := datosBase(w, r)
	if err != nil {
		return
	}

	data["UsuariosEmpresas"] = []UsuarioEmpresa{}

	tpl := template.Must(template.ParseFiles(
		"templates/principal/UsuarioEmpresas.html",
		menuOpciones,
		layoutBase,
	))

	_ = tpl.ExecuteTemplate(w, "layout", data)
}

func ListarUsuariosEmpresas(w http.ResponseWriter, r *http.Request) {

	rows, err := conectar.Db.Query(`
		SELECT 
			idusuarioEmpresa,
			correo,
			nombreUsuario,
			dpi,
			estado
		FROM usuarioEmpresas
		ORDER BY idusuarioEmpresa DESC
	`)
	if err != nil {
		http.Error(w, "Error al consultar usuarios", 500)
		return
	}
	defer rows.Close()

	var lista []UsuarioEmpresa

	for rows.Next() {
		var u UsuarioEmpresa

		err := rows.Scan(
			&u.Id,
			&u.Correo,
			&u.Nombre,
			&u.Dpi,
			&u.Estado,
		)
		if err != nil {
			continue
		}

		lista = append(lista, u)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(lista)
}

func CrearUsuarioEmpresa(w http.ResponseWriter, r *http.Request) {

	correo := r.FormValue("correo")
	nombre := r.FormValue("nombre")
	dpi := r.FormValue("dpi")
	password := r.FormValue("password")

	hash, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

	_, err := conectar.Db.Exec(`
		INSERT INTO usuarioEmpresas 
		(correo, password, nombreUsuario, dpi, estado)
		VALUES (?, ?, ?, ?, 'ACTIVO')
	`, correo, hash, nombre, dpi)

	if err != nil {
		http.Error(w, "Error al crear usuario", 500)
		return
	}

	http.Redirect(w, r, "/Ecoplanet/UsuariosEmpresas", http.StatusSeeOther)
}

func CambiarEstadoUsuarioEmpresa(w http.ResponseWriter, r *http.Request) {

	if r.Method != "POST" {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	err := r.ParseForm()
	if err != nil {
		http.Error(w, "Error al leer datos", 400)
		return
	}

	id := r.FormValue("id")

	if id == "" {
		http.Error(w, "ID inválido", 400)
		return
	}

	fmt.Println("ID estado:", id)

	_, err = conectar.Db.Exec(`
		UPDATE usuarioEmpresas
		SET estado = IF(estado='ACTIVO','INACTIVO','ACTIVO')
		WHERE idusuarioEmpresa = ?
	`, id)

	if err != nil {
		fmt.Println("❌ ERROR SQL:", err)
		http.Error(w, "Error al cambiar estado", 500)
		return
	}

	w.Write([]byte("OK"))
}

func CambiarPasswordUsuarioEmpresa(w http.ResponseWriter, r *http.Request) {

	id := strings.TrimPrefix(r.URL.Path, "/empresa/usuarios/password/")
	password := r.FormValue("password")

	hash, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

	_, err := conectar.Db.Exec(`
		UPDATE usuarioEmpresas
		SET password = ?
		WHERE idusuarioEmpresa = ?
	`, hash, id)

	if err != nil {
		http.Error(w, "Error al cambiar contraseña", 500)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func EditarUsuarioEmpresa(w http.ResponseWriter, r *http.Request) {

	if r.Method != "POST" {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	err := r.ParseForm()
	if err != nil {
		http.Error(w, "Error al leer datos", 400)
		return
	}

	id := r.FormValue("id")
	if id == "" {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}

	correo := r.FormValue("correo")
	nombre := r.FormValue("nombre")
	dpi := r.FormValue("dpi")

	fmt.Println("ID:", id)
	fmt.Println("Correo:", correo)
	fmt.Println("Nombre:", nombre)
	fmt.Println("DPI:", dpi)

	_, err = conectar.Db.Exec(`
		UPDATE usuarioEmpresas
		SET correo = ?, nombreUsuario = ?, dpi = ?
		WHERE idusuarioEmpresa = ?
	`, correo, nombre, dpi, id)

	if err != nil {
		fmt.Println("❌ ERROR SQL:", err)
		http.Error(w, "Error al editar usuario", 500)
		return
	}

	w.Write([]byte("OK"))
}
