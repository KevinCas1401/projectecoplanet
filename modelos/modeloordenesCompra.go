package modelos

type OrdenCompra struct {
	IDOrdenCompra int `json:"idOrdenCompra"`

	NumeroOC string `json:"numeroOC"`

	FechaEmision   string `json:"fechaEmision"`
	FechaRequerida string `json:"fechaRequerida"`

	// Datos del proveedor
	ProveedorNombre    string `json:"proveedorNombre"`
	ProveedorNIT       string `json:"proveedorNit"`
	ProveedorDireccion string `json:"proveedorDireccion"`
	ProveedorContacto  string `json:"proveedorContacto"`
	ProveedorTelefono  string `json:"proveedorTelefono"`
	ProveedorCorreo    string `json:"proveedorCorreo"`

	// Datos bancarios
	Banco        string `json:"banco"`
	NumeroCuenta string `json:"numeroCuenta"`
	TipoCuenta   string `json:"tipoCuenta"`

	// Condiciones de compra
	CondicionPago string `json:"condicionPago"`
	Moneda        string `json:"moneda"`

	// Totales
	Subtotal  float64 `json:"subtotal"`
	Descuento float64 `json:"descuento"`
	IVA       float64 `json:"iva"`
	Total     float64 `json:"total"`

	// Observaciones
	Observaciones string `json:"observaciones"`

	// Estado
	Estado string `json:"estado"`

	// Anulación
	MotivoAnulacion  string `json:"motivoAnulacion"`
	UsuarioAnulacion int    `json:"usuarioAnulacion"`
	FechaAnulacion   string `json:"fechaAnulacion"`

	// Auditoría
	UsuarioCreacion   int    `json:"usuarioCreacion"`
	FechaCreacion     string `json:"fechaCreacion"`
	FechaModificacion string `json:"fechaModificacion"`
}
