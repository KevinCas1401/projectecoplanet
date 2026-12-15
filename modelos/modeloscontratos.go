package modelos

type TipoContrato struct {
	IDTipoContrato        int    `json:"idTipoContrato"`
	Nombre                string `json:"nombre"`
	Descripcion           string `json:"descripcion"`
	Estado                int    `json:"estado"`
	FechaRegistro         string
	FechaModificacion     string
	IDUsuarioRegistro     int
	IDUsuarioModificacion int
}
