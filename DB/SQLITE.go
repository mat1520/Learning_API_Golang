package db

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

var db *sql.DB

func InitDB() {
	var err error
	db, err = sql.Open("sqlite3", "./empresa.db")
	if err != nil {
		log.Fatal(err)
	}

	createTables()
}

func createTables() {
	createOrganizacionesTable := `CREATE TABLE IF NOT EXISTS organizaciones (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		nombre TEXT NOT NULL,
		plan TEXT NOT NULL DEFAULT 'free',
		email TEXT NOT NULL UNIQUE,
		telefono TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);`

	createUsuariosTable := `CREATE TABLE IF NOT EXISTS usuarios (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		email TEXT NOT NULL UNIQUE,
		password TEXT NOT NULL,
		nombre TEXT NOT NULL,
		apellido TEXT NOT NULL,
		organizacion_id INTEGER NOT NULL,
		rol TEXT NOT NULL DEFAULT 'employee',
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY(organizacion_id) REFERENCES organizaciones(id)
	);`

	createClientesTable := `CREATE TABLE IF NOT EXISTS clientes (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		nombre TEXT NOT NULL,
		apellido TEXT NOT NULL,
		email TEXT NOT NULL UNIQUE,
		telefono TEXT NOT NULL,
		direccion TEXT NOT NULL,
		organizacion_id INTEGER NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY(organizacion_id) REFERENCES organizaciones(id)
	);`

	createProveedoresTable := `CREATE TABLE IF NOT EXISTS proveedores (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		nombre TEXT NOT NULL,
		apellido TEXT NOT NULL,
		email TEXT NOT NULL UNIQUE,
		telefono TEXT NOT NULL,
		direccion TEXT NOT NULL,
		organizacion_id INTEGER NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY(organizacion_id) REFERENCES organizaciones(id)
	);`

	createProductosTable := `CREATE TABLE IF NOT EXISTS productos (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		nombre TEXT NOT NULL,
		descripcion TEXT NOT NULL,
		precio REAL NOT NULL CHECK(precio > 0),
		cantidad INTEGER NOT NULL CHECK(cantidad >= 0),
		organizacion_id INTEGER NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY(organizacion_id) REFERENCES organizaciones(id)
	);`

	createVentasTable := `CREATE TABLE IF NOT EXISTS ventas (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		cliente_id INTEGER NOT NULL,
		producto_id INTEGER NOT NULL,
		cantidad INTEGER NOT NULL CHECK(cantidad > 0),
		total REAL NOT NULL,
		organizacion_id INTEGER NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY(cliente_id) REFERENCES clientes(id),
		FOREIGN KEY(producto_id) REFERENCES productos(id),
		FOREIGN KEY(organizacion_id) REFERENCES organizaciones(id)
	);`

	createComprasTable := `CREATE TABLE IF NOT EXISTS compras (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		proveedor_id INTEGER NOT NULL,
		producto_id INTEGER NOT NULL,
		cantidad INTEGER NOT NULL CHECK(cantidad > 0),
		total REAL NOT NULL,
		organizacion_id INTEGER NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY(proveedor_id) REFERENCES proveedores(id),
		FOREIGN KEY(producto_id) REFERENCES productos(id),
		FOREIGN KEY(organizacion_id) REFERENCES organizaciones(id)
	);`

	createEmpleadosTable := `CREATE TABLE IF NOT EXISTS empleados (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		nombre TEXT NOT NULL,
		apellido TEXT NOT NULL,
		email TEXT NOT NULL UNIQUE,
		telefono TEXT NOT NULL,
		posicion TEXT NOT NULL,
		organizacion_id INTEGER NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY(organizacion_id) REFERENCES organizaciones(id)
	);`

	statements := []string{
		createOrganizacionesTable,
		createUsuariosTable,
		createClientesTable,
		createProveedoresTable,
		createProductosTable,
		createVentasTable,
		createComprasTable,
		createEmpleadosTable,
	}

	for _, stmt := range statements {
		_, err := db.Exec(stmt)
		if err != nil {
			log.Fatalf("Error creating table: %v", err)

		}
	}

}

func GetDB() *sql.DB {
	if db == nil {
		InitDB()
	}
	return db
}

func CloseDB() {
	if db != nil {
		err := db.Close()
		if err != nil {
			fmt.Println("Error closing the database:", err)
		}
	}
}
