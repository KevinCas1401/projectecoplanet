package modelos

import "time"

// -----------------------PRINCIPAL-------------------
type Usuario struct {
	Id            int    `json:"id"`
	Nombre        string `json:"nombre"`
	Usuario       string `json:"usuario"`
	Dpi           string `json:"dpi"`
	Idtipousuario int    `json:"idtipousuario"`
	Estado        int    `json:"estado"`
	Password      string `json:"password"`
}

type CambiosReq struct {
	Usuario string `json:"usuario"`
	Pass    string `json:"password"`
}

type Link struct {
	ID     int
	Nombre string
	Enlace string
}

type AccesoAgrupado struct {
	Tipo  string
	Links []Link
}

//-------------------------------------------

type Links struct {
	ID     int
	Nombre string
	Enlace string
}

type Usuarios []Usuario

type UsuariosHttp struct {
	Css     string
	Mensaje string
	Datos   Usuarios
}

type Mensaje struct {
	ID       int
	Nombre   string
	Telefono string
	Correo   string
	Mensaje  string
	Estado   string
	Usuario  string
	Fecha    string
}

type ClasificacionInterna struct {
	Id               int
	Nombre           string
	DisposicionFinal string
	FechaCreacion    string
	Activo           int
	Usuario          string
}

type Material struct {
	Id              int
	Nombre          string
	ClasificacionId int
	Clasificacion   string
	Disposicion     string
	Activo          int
}

type Vehiculo struct {
	Id            string
	Placa         string
	Tonelaje      string // <-- sigue como string
	Marca         string
	Tarjeta       string
	Color         string
	Estado        string
	Modelo        string
	Observaciones string
	Tipo          string
}

type Piloto struct {
	Id       string
	Nombre   string
	Dpi      string
	Fechanac string
	Licencia string
	Tipo     string
	Fechaven string
	Telefono string
	Estado   string
}

type Proveedor struct {
	Codigo string
	Nombre string
	Estado string
}

type SucursalP struct {
	Codigo    string
	Nombre    string
	Direccion string
}
type Ruta struct {
	PlanNumero          int    `json:"PlanNumero"`
	ProveedorMaterial   string `json:"ProveedorMaterial"`
	SucursalMaterial    string `json:"SucursalMaterial"`
	DireccionCarga      string `json:"DireccionCarga"`
	DireccionDescarga   string `json:"DireccionDescarga"`
	Observaciones       string `json:"Observaciones"`
	Fecha               string `json:"Fecha"`
	PilotoDPI           string `json:"PilotoDPI"`
	Placa               string `json:"Placa"`
	ProveedorServicio   string `json:"ProveedorServicio"`
	Estado              string `json:"Estado"`
	EstadoCompra        string `json:"EstadoCompra"`
	EstadoVenta         string `json:"EstadoVenta"`
	IdProveedorSucursal int    `json:"IdProveedorSucursal"` // 👈 importante
}

type ActualizacionProducto struct {
	ID     string  `json:"id"`
	Codigo string  `json:"codigo"`
	Alias  string  `json:"alias"`
	Unidad string  `json:"unidad"`
	Precio float64 `json:"precio"`
}

type Capacitacion struct {
	IDCapacitacion      int
	Titulo              string
	Descripcion         string
	UsuarioCreacion     int
	UsuarioModificacion int
	FechaCreacion       time.Time
	FechaModificacion   *time.Time
	Estado              int

	Fotos []FotoCapacitacion
}

type FotoCapacitacion struct {
	IDFoto              int
	CapacitacionID      int
	RutaImagen          string
	UsuarioCreacion     int
	UsuarioModificacion *int
	FechaCreacion       time.Time
	FechaModificacion   *time.Time
}
