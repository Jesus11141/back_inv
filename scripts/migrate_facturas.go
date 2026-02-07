package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func main() {
	// Cargar variables de entorno
	if err := godotenv.Load(); err != nil {
		log.Println("⚠️  No se encontró archivo .env, usando variables del sistema")
	}

	// Conectar a la base de datos
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Fatal("❌ DATABASE_URL no está configurada")
	}

	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatalf("❌ Error conectando a la base de datos: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("❌ Error verificando conexión: %v", err)
	}

	log.Println("✅ Conectado a PostgreSQL")

	// Crear tabla facturas
	query := `
	CREATE TABLE IF NOT EXISTS facturas (
		id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
		company_id UUID REFERENCES companies(id) ON DELETE CASCADE,
		cliente_identificacion VARCHAR(20) NOT NULL,
		cliente_nombre VARCHAR(255) NOT NULL,
		secuencial VARCHAR(20) NOT NULL,
		clave_acceso VARCHAR(49),
		subtotal DECIMAL(10,2) NOT NULL,
		iva DECIMAL(10,2) NOT NULL,
		total DECIMAL(10,2) NOT NULL,
		estado VARCHAR(20) DEFAULT 'generada' CHECK (estado IN ('generada', 'firmada', 'autorizada', 'anulada')),
		archivo_xml TEXT,
		archivo_pdf TEXT,
		fecha_emision TIMESTAMP NOT NULL DEFAULT NOW(),
		fecha_autorizacion TIMESTAMP,
		created_at TIMESTAMP DEFAULT NOW()
	);

	CREATE INDEX IF NOT EXISTS idx_facturas_company ON facturas(company_id);
	CREATE INDEX IF NOT EXISTS idx_facturas_cliente ON facturas(cliente_identificacion);
	CREATE INDEX IF NOT EXISTS idx_facturas_fecha ON facturas(fecha_emision DESC);
	CREATE INDEX IF NOT EXISTS idx_facturas_estado ON facturas(estado);
	CREATE INDEX IF NOT EXISTS idx_facturas_clave ON facturas(clave_acceso);
	`

	_, err = db.Exec(query)
	if err != nil {
		log.Fatalf("❌ Error creando tabla: %v", err)
	}

	log.Println("✅ Tabla 'facturas' creada exitosamente")
	fmt.Println("\n🎉 Migración completada!")
}
