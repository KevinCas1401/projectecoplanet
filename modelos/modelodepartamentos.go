package modelos

type Departamento struct {
	IDDepartamento        int    `json:"idDepartamento"`
	Nombre                string `json:"nombre"`
	Descripcion           string `json:"descripcion"`
	Estado                int    `json:"estado"`
	FechaRegistro         string
	FechaModificacion     string
	IDUsuarioRegistro     int
	IDUsuarioModificacion int
}
