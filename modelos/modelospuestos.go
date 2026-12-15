package modelos

type Puesto struct {
	IDPuesto              int
	Nombre                string
	Descripcion           string
	Estado                int
	FechaRegistro         string
	FechaModificacion     string
	IDUsuarioRegistro     int
	IDUsuarioModificacion int
}
