package modelos

type DetalleOrdenCompra struct {
	IDDetalleOrdenCompra int `json:"idDetalleOrdenCompra"`

	OrdenCompraID int `json:"ordenCompraId"`

	Descripcion string `json:"descripcion"`

	Cantidad float64 `json:"cantidad"`

	UnidadMedida string `json:"unidadMedida"`

	PrecioUnitario float64 `json:"precioUnitario"`

	Descuento float64 `json:"descuento"`

	Subtotal float64 `json:"subtotal"`

	Total float64 `json:"total"`
}
