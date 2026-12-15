package router

import "github.com/gorilla/mux"

func Registrar(router *mux.Router) {

	RegistrarRutasVehiculos(router)
	RegistrarRutasPilotos(router)
	RegistrarRutasProveedores(router)
	RegistrarRutasClientes(router)
	RegistrarRutasCertificados(router)
	RegistrarRutasDespachos(router)
	RegistrarRutasRecepciones(router)
	RegistrarRutasInventario(router)
	RegistrarRutasProgramacion(router)
	RegistrarRutasUsuarios(router)
	RegistrarRutasAccesos(router)
	RegistrarRutasEmpresas(router)
	RegistrarRutasRRHH(router)
	RegistrarRutasWeb(router)
	RegistrarRutasAuth(router)
	RegistrarRutasOrdenCompra(router)
	RegistrarRutasProgramacionVenta(router)
	RegistrarRutasRentabilidadProveedor(router)
	RegistrarRutasReporteCompraProveedor(router)
	RegistrarRutasCosteoFletes(router)
	RegistrarRutasCotizaciones(router)

}
