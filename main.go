package main

import (
	"Ecoplanet/conectar"
	"Ecoplanet/router"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
)

// ==========================================
// FILE SYSTEM SIN LISTADO DE DIRECTORIOS
// ==========================================

type NoListFileSystem struct {
	http.FileSystem
}

func (fs NoListFileSystem) Open(name string) (http.File, error) {

	f, err := fs.FileSystem.Open(name)

	if err != nil {
		return nil, err
	}

	stat, err := f.Stat()

	if err != nil {
		f.Close()
		return nil, err
	}

	// Si es una carpeta, no permitir que se liste
	if stat.IsDir() {
		f.Close()
		return nil, os.ErrNotExist
	}

	return f, nil
}

func main() {

	// ==========================================
	// CARGAR VARIABLES DE ENTORNO
	// ==========================================

	if err := godotenv.Load(); err != nil {
		log.Fatal("Error cargando .env")
	}

	// ==========================================
	// CONECTAR A LA BASE DE DATOS
	// ==========================================

	conectar.Conectar()

	// ==========================================
	// CREAR ROUTER
	// ==========================================

	mux := mux.NewRouter()

	// ==========================================
	// REDIRECCIONAR LA RAÍZ
	// ==========================================

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {

		if r.URL.Path == "/" {
			http.Redirect(w, r, "/Inicio", http.StatusMovedPermanently)
			return
		}

	})

	// ==========================================
	// REGISTRAR TODAS LAS RUTAS DEL SISTEMA
	// ==========================================

	router.Registrar(mux)

	// ==========================================
	// ARCHIVOS ESTÁTICOS
	// ==========================================

	fileSystem := NoListFileSystem{
		http.Dir("./public/"),
	}

	staticFiles := http.StripPrefix(
		"/public",
		http.FileServer(fileSystem),
	)

	mux.PathPrefix("/public/").HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		// ==========================================
		// BLOQUEAR CERTIFICADOS
		// ==========================================

		if strings.HasPrefix(r.URL.Path, "/public/certificados") {
			http.NotFound(w, r)
			return
		}

		// ==========================================
		// SERVIR CSS, JS, IMG, FONTS, ETC.
		// ==========================================

		staticFiles.ServeHTTP(w, r)
	})

	// ==========================================
	// PUERTO
	// ==========================================

	port := os.Getenv("PORT")

	if port == "" {
		port = "80"
	}

	// ==========================================
	// CONFIGURAR SERVIDOR
	// ==========================================

	server := &http.Server{
		Addr: "0.0.0.0:" + port,

		Handler: mux,

		WriteTimeout: 15 * time.Second,

		ReadTimeout: 15 * time.Second,
	}

	// ==========================================
	// MOSTRAR IPS DISPONIBLES
	// ==========================================

	addrs, _ := net.InterfaceAddrs()

	for _, a := range addrs {

		if ipnet, ok := a.(*net.IPNet); ok &&
			ipnet.IP.To4() != nil &&
			!ipnet.IP.IsLoopback() {

			log.Printf(
				"Disponible en: http://%s:%s",
				ipnet.IP.String(),
				port,
			)
		}
	}

	fmt.Println(
		"Servidor disponible en: http://localhost nuevo:" + port,
	)

	// ==========================================
	// INICIAR SERVIDOR
	// ==========================================

	log.Fatal(server.ListenAndServe())
}
