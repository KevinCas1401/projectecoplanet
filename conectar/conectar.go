package conectar

import (
	"database/sql"
	"log"
	"os"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

var Db *sql.DB

func Conectar() {
	var err error

	Db, err = sql.Open("mysql",
		os.Getenv("DB_USER")+":"+os.Getenv("DB_PASSWORD")+
			"@tcp("+os.Getenv("DB_SERVER")+":"+os.Getenv("DB_PORT")+")/"+os.Getenv("DB_NAME"),
	)
	if err != nil {
		log.Fatal("Error al abrir conexión:", err)
	}

	// Verificar conexión
	if err := Db.Ping(); err != nil {
		log.Fatal("Error al conectar a la BD:", err)
	}

	// 🔥 Pool de conexiones (AJUSTADO)
	Db.SetMaxOpenConns(10)
	Db.SetMaxIdleConns(5)
	Db.SetConnMaxLifetime(5 * time.Minute)

	log.Println("✅ Conectado a la base de datos")
}
