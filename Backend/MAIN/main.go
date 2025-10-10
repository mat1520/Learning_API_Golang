package main

import (
	"database/sql"
	"fmt"
	"net/http"

	stucts "github.com/mat1520/Learning_API_Golang/Backend/MODELOS/STUCTS"
	db "github.com/mat1520/Learning_API_Golang/DB"

	"github.com/gin-gonic/gin"
)

func main() {
	db.InitDB()
	defer db.CloseDB()

	r := gin.Default()
	r.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "Welcome to the Company Management API",
		})
	})

	r.POST("/clientes", createCliente)
	r.GET("/clientes", getClientes)
	r.GET("/clientes/:id", getClienteByID)
	r.PUT("/clientes/:id", updateCliente)
	r.DELETE("/clientes/:id", deleteCliente)

	r.POST("/proveedores", createProveedor)
	r.GET("/proveedores", getProveedores)
	r.GET("/proveedores/:id", getProveedorByID)
	r.PUT("/proveedores/:id", updateProveedor)
	r.DELETE("/proveedores/:id", deleteProveedor)

	r.POST("/productos", createProducto)
	r.GET("/productos", getProductos)
	r.GET("/productos/:id", getProductoByID)
	r.PUT("/productos/:id", updateProducto)
	r.DELETE("/productos/:id", deleteProducto)

	r.POST("/ventas", createVenta)
	r.GET("/ventas", getVentas)
	r.GET("/ventas/:id", getVentaByID)
	r.PUT("/ventas/:id", updateVenta)
	r.DELETE("/ventas/:id", deleteVenta)

	r.POST("/compras", createCompra)
	r.GET("/compras", getCompras)
	r.GET("/compras/:id", getCompraByID)
	r.PUT("/compras/:id", updateCompra)
	r.DELETE("/compras/:id", deleteCompra)

	r.POST("/empleados", createEmpleado)
	r.GET("/empleados", getEmpleados)
	r.GET("/empleados/:id", getEmpleadoByID)
	r.PUT("/empleados/:id", updateEmpleado)
	r.DELETE("/empleados/:id", deleteEmpleado)

	r.POST("/Login", login)

	fmt.Println("Server running on http://localhost:8080")
	if err := r.Run(":8080"); err != nil {
		fmt.Println("Failed to run server:", err)
	}
}

func createCliente(c *gin.Context) {
	var input stucts.ClientesInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	database := db.GetDB()
	result, err := database.Exec(
		"INSERT INTO clientes (nombre, apellido, email, telefono, direccion) VALUES (?, ?, ?, ?, ?)",
		input.Nombre, input.Apellido, input.Email, input.Telefono, input.Direccion,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error creating cliente: " + err.Error()})
		return
	}

	id, _ := result.LastInsertId()
	c.JSON(http.StatusCreated, gin.H{"message": "Cliente created successfully", "id": id})
}

func getClientes(c *gin.Context) {
	database := db.GetDB()
	rows, err := database.Query("SELECT id, nombre, apellido, email, telefono, direccion FROM clientes")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error fetching clientes: " + err.Error()})
		return
	}
	defer rows.Close()

	var clientes []stucts.Clientes
	for rows.Next() {
		var cliente stucts.Clientes
		if err := rows.Scan(&cliente.ID, &cliente.Nombre, &cliente.Apellido, &cliente.Email, &cliente.Telefono, &cliente.Direccion); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error scanning cliente: " + err.Error()})
			return
		}
		clientes = append(clientes, cliente)
	}

	c.JSON(http.StatusOK, gin.H{"data": clientes})
}

func getClienteByID(c *gin.Context) {
	id := c.Param("id")
	database := db.GetDB()

	var cliente stucts.Clientes
	err := database.QueryRow("SELECT id, nombre, apellido, email, telefono, direccion FROM clientes WHERE id = ?", id).
		Scan(&cliente.ID, &cliente.Nombre, &cliente.Apellido, &cliente.Email, &cliente.Telefono, &cliente.Direccion)

	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "Cliente not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error fetching cliente: " + err.Error()})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": cliente})
}

func updateCliente(c *gin.Context) {
	id := c.Param("id")
	var input stucts.ClientesInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	database := db.GetDB()
	result, err := database.Exec(
		"UPDATE clientes SET nombre = ?, apellido = ?, email = ?, telefono = ?, direccion = ? WHERE id = ?",
		input.Nombre, input.Apellido, input.Email, input.Telefono, input.Direccion, id,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error updating cliente: " + err.Error()})
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Cliente not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Cliente updated successfully"})
}

func deleteCliente(c *gin.Context) {
	id := c.Param("id")
	database := db.GetDB()

	result, err := database.Exec("DELETE FROM clientes WHERE id = ?", id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error deleting cliente: " + err.Error()})
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Cliente not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Cliente deleted successfully"})
}

// ==================== PROVEEDORES HANDLERS ====================
func createProveedor(c *gin.Context) {
	var input stucts.ProveedoresInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	database := db.GetDB()
	result, err := database.Exec(
		"INSERT INTO proveedores (nombre, apellido, email, telefono, direccion) VALUES (?, ?, ?, ?, ?)",
		input.Nombre, input.Apellido, input.Email, input.Telefono, input.Direccion,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error creating proveedor: " + err.Error()})
		return
	}

	id, _ := result.LastInsertId()
	c.JSON(http.StatusCreated, gin.H{"message": "Proveedor created successfully", "id": id})
}

func getProveedores(c *gin.Context) {
	database := db.GetDB()
	rows, err := database.Query("SELECT id, nombre, apellido, email, telefono, direccion FROM proveedores")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error fetching proveedores: " + err.Error()})
		return
	}
	defer rows.Close()

	var proveedores []stucts.Proveedores
	for rows.Next() {
		var proveedor stucts.Proveedores
		if err := rows.Scan(&proveedor.ID, &proveedor.Nombre, &proveedor.Apellido, &proveedor.Email, &proveedor.Telefono, &proveedor.Direccion); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error scanning proveedor: " + err.Error()})
			return
		}
		proveedores = append(proveedores, proveedor)
	}

	c.JSON(http.StatusOK, gin.H{"data": proveedores})
}

func getProveedorByID(c *gin.Context) {
	id := c.Param("id")
	database := db.GetDB()

	var proveedor stucts.Proveedores
	err := database.QueryRow("SELECT id, nombre, apellido, email, telefono, direccion FROM proveedores WHERE id = ?", id).
		Scan(&proveedor.ID, &proveedor.Nombre, &proveedor.Apellido, &proveedor.Email, &proveedor.Telefono, &proveedor.Direccion)

	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "Proveedor not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error fetching proveedor: " + err.Error()})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": proveedor})
}

func updateProveedor(c *gin.Context) {
	id := c.Param("id")
	var input stucts.ProveedoresInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	database := db.GetDB()
	result, err := database.Exec(
		"UPDATE proveedores SET nombre = ?, apellido = ?, email = ?, telefono = ?, direccion = ? WHERE id = ?",
		input.Nombre, input.Apellido, input.Email, input.Telefono, input.Direccion, id,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error updating proveedor: " + err.Error()})
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Proveedor not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Proveedor updated successfully"})
}

func deleteProveedor(c *gin.Context) {
	id := c.Param("id")
	database := db.GetDB()

	result, err := database.Exec("DELETE FROM proveedores WHERE id = ?", id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error deleting proveedor: " + err.Error()})
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Proveedor not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Proveedor deleted successfully"})
}

// ==================== PRODUCTOS HANDLERS ====================
func createProducto(c *gin.Context) {
	var input stucts.ProductosInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	database := db.GetDB()
	result, err := database.Exec(
		"INSERT INTO productos (nombre, descripcion, precio, cantidad) VALUES (?, ?, ?, ?)",
		input.Nombre, input.Descripcion, input.Precio, input.Cantidad,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error creating producto: " + err.Error()})
		return
	}

	id, _ := result.LastInsertId()
	c.JSON(http.StatusCreated, gin.H{"message": "Producto created successfully", "id": id})
}

func getProductos(c *gin.Context) {
	database := db.GetDB()
	rows, err := database.Query("SELECT id, nombre, descripcion, precio, cantidad FROM productos")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error fetching productos: " + err.Error()})
		return
	}
	defer rows.Close()

	var productos []stucts.Productos
	for rows.Next() {
		var producto stucts.Productos
		if err := rows.Scan(&producto.ID, &producto.Nombre, &producto.Descripcion, &producto.Precio, &producto.Cantidad); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error scanning producto: " + err.Error()})
			return
		}
		productos = append(productos, producto)
	}

	c.JSON(http.StatusOK, gin.H{"data": productos})
}

func getProductoByID(c *gin.Context) {
	id := c.Param("id")
	database := db.GetDB()

	var producto stucts.Productos
	err := database.QueryRow("SELECT id, nombre, descripcion, precio, cantidad FROM productos WHERE id = ?", id).
		Scan(&producto.ID, &producto.Nombre, &producto.Descripcion, &producto.Precio, &producto.Cantidad)

	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "Producto not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error fetching producto: " + err.Error()})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": producto})
}

func updateProducto(c *gin.Context) {
	id := c.Param("id")
	var input stucts.ProductosInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	database := db.GetDB()
	result, err := database.Exec(
		"UPDATE productos SET nombre = ?, descripcion = ?, precio = ?, cantidad = ? WHERE id = ?",
		input.Nombre, input.Descripcion, input.Precio, input.Cantidad, id,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error updating producto: " + err.Error()})
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Producto not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Producto updated successfully"})
}

func deleteProducto(c *gin.Context) {
	id := c.Param("id")
	database := db.GetDB()

	result, err := database.Exec("DELETE FROM productos WHERE id = ?", id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error deleting producto: " + err.Error()})
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Producto not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Producto deleted successfully"})
}

// ==================== VENTAS HANDLERS ====================
func createVenta(c *gin.Context) {
	var input stucts.VentasInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	database := db.GetDB()

	// Obtener el precio del producto
	var precio float64
	var cantidadDisponible int
	err := database.QueryRow("SELECT precio, cantidad FROM productos WHERE id = ?", input.ProductoID).
		Scan(&precio, &cantidadDisponible)

	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "Producto not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error fetching producto: " + err.Error()})
		}
		return
	}

	// Verificar que haya suficiente cantidad
	if cantidadDisponible < input.Cantidad {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Insufficient product quantity"})
		return
	}

	total := precio * float64(input.Cantidad)

	// Insertar la venta
	result, err := database.Exec(
		"INSERT INTO ventas (cliente_id, producto_id, cantidad, total) VALUES (?, ?, ?, ?)",
		input.ClienteID, input.ProductoID, input.Cantidad, total,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error creating venta: " + err.Error()})
		return
	}

	// Actualizar la cantidad del producto
	_, err = database.Exec("UPDATE productos SET cantidad = cantidad - ? WHERE id = ?", input.Cantidad, input.ProductoID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error updating producto quantity: " + err.Error()})
		return
	}

	id, _ := result.LastInsertId()
	c.JSON(http.StatusCreated, gin.H{"message": "Venta created successfully", "id": id, "total": total})
}

func getVentas(c *gin.Context) {
	database := db.GetDB()
	rows, err := database.Query("SELECT id, cliente_id, producto_id, cantidad, total FROM ventas")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error fetching ventas: " + err.Error()})
		return
	}
	defer rows.Close()

	var ventas []stucts.Ventas
	for rows.Next() {
		var venta stucts.Ventas
		if err := rows.Scan(&venta.ID, &venta.ClienteID, &venta.ProductoID, &venta.Cantidad, &venta.Total); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error scanning venta: " + err.Error()})
			return
		}
		ventas = append(ventas, venta)
	}

	c.JSON(http.StatusOK, gin.H{"data": ventas})
}

func getVentaByID(c *gin.Context) {
	id := c.Param("id")
	database := db.GetDB()

	var venta stucts.Ventas
	err := database.QueryRow("SELECT id, cliente_id, producto_id, cantidad, total FROM ventas WHERE id = ?", id).
		Scan(&venta.ID, &venta.ClienteID, &venta.ProductoID, &venta.Cantidad, &venta.Total)

	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "Venta not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error fetching venta: " + err.Error()})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": venta})
}

func updateVenta(c *gin.Context) {
	id := c.Param("id")
	var input stucts.VentasInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	database := db.GetDB()

	// Obtener la venta actual
	var ventaActual stucts.Ventas
	err := database.QueryRow("SELECT id, cliente_id, producto_id, cantidad, total FROM ventas WHERE id = ?", id).
		Scan(&ventaActual.ID, &ventaActual.ClienteID, &ventaActual.ProductoID, &ventaActual.Cantidad, &ventaActual.Total)

	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "Venta not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error fetching venta: " + err.Error()})
		}
		return
	}

	// Obtener el precio del producto
	var precio float64
	err = database.QueryRow("SELECT precio FROM productos WHERE id = ?", input.ProductoID).Scan(&precio)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error fetching producto: " + err.Error()})
		return
	}

	total := precio * float64(input.Cantidad)

	// Restaurar la cantidad del producto anterior
	_, err = database.Exec("UPDATE productos SET cantidad = cantidad + ? WHERE id = ?", ventaActual.Cantidad, ventaActual.ProductoID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error restoring producto quantity: " + err.Error()})
		return
	}

	// Reducir la cantidad del nuevo producto
	_, err = database.Exec("UPDATE productos SET cantidad = cantidad - ? WHERE id = ?", input.Cantidad, input.ProductoID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error updating producto quantity: " + err.Error()})
		return
	}

	// Actualizar la venta
	result, err := database.Exec(
		"UPDATE ventas SET cliente_id = ?, producto_id = ?, cantidad = ?, total = ? WHERE id = ?",
		input.ClienteID, input.ProductoID, input.Cantidad, total, id,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error updating venta: " + err.Error()})
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Venta not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Venta updated successfully", "total": total})
}

func deleteVenta(c *gin.Context) {
	id := c.Param("id")
	database := db.GetDB()

	// Obtener la venta antes de eliminarla para restaurar el inventario
	var venta stucts.Ventas
	err := database.QueryRow("SELECT id, cliente_id, producto_id, cantidad, total FROM ventas WHERE id = ?", id).
		Scan(&venta.ID, &venta.ClienteID, &venta.ProductoID, &venta.Cantidad, &venta.Total)

	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "Venta not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error fetching venta: " + err.Error()})
		}
		return
	}

	// Restaurar la cantidad del producto
	_, err = database.Exec("UPDATE productos SET cantidad = cantidad + ? WHERE id = ?", venta.Cantidad, venta.ProductoID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error restoring producto quantity: " + err.Error()})
		return
	}

	// Eliminar la venta
	result, err := database.Exec("DELETE FROM ventas WHERE id = ?", id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error deleting venta: " + err.Error()})
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Venta not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Venta deleted successfully"})
}

// ==================== COMPRAS HANDLERS ====================
func createCompra(c *gin.Context) {
	var input stucts.ComprasInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	database := db.GetDB()

	// Obtener el precio del producto
	var precio float64
	err := database.QueryRow("SELECT precio FROM productos WHERE id = ?", input.ProductoID).Scan(&precio)

	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "Producto not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error fetching producto: " + err.Error()})
		}
		return
	}

	total := precio * float64(input.Cantidad)

	// Insertar la compra
	result, err := database.Exec(
		"INSERT INTO compras (proveedor_id, producto_id, cantidad, total) VALUES (?, ?, ?, ?)",
		input.ProveedorID, input.ProductoID, input.Cantidad, total,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error creating compra: " + err.Error()})
		return
	}

	// Actualizar la cantidad del producto (aumentar el inventario)
	_, err = database.Exec("UPDATE productos SET cantidad = cantidad + ? WHERE id = ?", input.Cantidad, input.ProductoID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error updating producto quantity: " + err.Error()})
		return
	}

	id, _ := result.LastInsertId()
	c.JSON(http.StatusCreated, gin.H{"message": "Compra created successfully", "id": id, "total": total})
}

func getCompras(c *gin.Context) {
	database := db.GetDB()
	rows, err := database.Query("SELECT id, proveedor_id, producto_id, cantidad, total FROM compras")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error fetching compras: " + err.Error()})
		return
	}
	defer rows.Close()

	var compras []stucts.Compras
	for rows.Next() {
		var compra stucts.Compras
		if err := rows.Scan(&compra.ID, &compra.ProveedorID, &compra.ProductoID, &compra.Cantidad, &compra.Total); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error scanning compra: " + err.Error()})
			return
		}
		compras = append(compras, compra)
	}

	c.JSON(http.StatusOK, gin.H{"data": compras})
}

func getCompraByID(c *gin.Context) {
	id := c.Param("id")
	database := db.GetDB()

	var compra stucts.Compras
	err := database.QueryRow("SELECT id, proveedor_id, producto_id, cantidad, total FROM compras WHERE id = ?", id).
		Scan(&compra.ID, &compra.ProveedorID, &compra.ProductoID, &compra.Cantidad, &compra.Total)

	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "Compra not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error fetching compra: " + err.Error()})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": compra})
}

func updateCompra(c *gin.Context) {
	id := c.Param("id")
	var input stucts.ComprasInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	database := db.GetDB()

	// Obtener la compra actual
	var compraActual stucts.Compras
	err := database.QueryRow("SELECT id, proveedor_id, producto_id, cantidad, total FROM compras WHERE id = ?", id).
		Scan(&compraActual.ID, &compraActual.ProveedorID, &compraActual.ProductoID, &compraActual.Cantidad, &compraActual.Total)

	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "Compra not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error fetching compra: " + err.Error()})
		}
		return
	}

	// Obtener el precio del producto
	var precio float64
	err = database.QueryRow("SELECT precio FROM productos WHERE id = ?", input.ProductoID).Scan(&precio)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error fetching producto: " + err.Error()})
		return
	}

	total := precio * float64(input.Cantidad)

	// Restaurar la cantidad del producto anterior
	_, err = database.Exec("UPDATE productos SET cantidad = cantidad - ? WHERE id = ?", compraActual.Cantidad, compraActual.ProductoID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error restoring producto quantity: " + err.Error()})
		return
	}

	// Aumentar la cantidad del nuevo producto
	_, err = database.Exec("UPDATE productos SET cantidad = cantidad + ? WHERE id = ?", input.Cantidad, input.ProductoID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error updating producto quantity: " + err.Error()})
		return
	}

	// Actualizar la compra
	result, err := database.Exec(
		"UPDATE compras SET proveedor_id = ?, producto_id = ?, cantidad = ?, total = ? WHERE id = ?",
		input.ProveedorID, input.ProductoID, input.Cantidad, total, id,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error updating compra: " + err.Error()})
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Compra not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Compra updated successfully", "total": total})
}

func deleteCompra(c *gin.Context) {
	id := c.Param("id")
	database := db.GetDB()

	// Obtener la compra antes de eliminarla para restaurar el inventario
	var compra stucts.Compras
	err := database.QueryRow("SELECT id, proveedor_id, producto_id, cantidad, total FROM compras WHERE id = ?", id).
		Scan(&compra.ID, &compra.ProveedorID, &compra.ProductoID, &compra.Cantidad, &compra.Total)

	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "Compra not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error fetching compra: " + err.Error()})
		}
		return
	}

	// Reducir la cantidad del producto
	_, err = database.Exec("UPDATE productos SET cantidad = cantidad - ? WHERE id = ?", compra.Cantidad, compra.ProductoID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error restoring producto quantity: " + err.Error()})
		return
	}

	// Eliminar la compra
	result, err := database.Exec("DELETE FROM compras WHERE id = ?", id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error deleting compra: " + err.Error()})
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Compra not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Compra deleted successfully"})
}

func createEmpleado(c *gin.Context) {
	var input stucts.EmpleadosInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	database := db.GetDB()
	result, err := database.Exec(
		"INSERT INTO empleados (nombre, apellido, email, telefono, posicion) VALUES (?, ?, ?, ?, ?)",
		input.Nombre, input.Apellido, input.Email, input.Telefono, input.Posicion,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error creating empleado: " + err.Error()})
		return
	}

	id, _ := result.LastInsertId()
	c.JSON(http.StatusCreated, gin.H{"message": "Empleado created successfully", "id": id})
}

func getEmpleados(c *gin.Context) {
	database := db.GetDB()
	rows, err := database.Query("SELECT id, nombre, apellido, email, telefono, posicion FROM empleados")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error fetching empleados: " + err.Error()})
		return
	}
	defer rows.Close()

	var empleados []stucts.Empleados
	for rows.Next() {
		var empleado stucts.Empleados
		if err := rows.Scan(&empleado.ID, &empleado.Nombre, &empleado.Apellido, &empleado.Email, &empleado.Telefono, &empleado.Posicion); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error scanning empleado: " + err.Error()})
			return
		}
		empleados = append(empleados, empleado)
	}

	c.JSON(http.StatusOK, gin.H{"data": empleados})
}

func getEmpleadoByID(c *gin.Context) {
	id := c.Param("id")
	database := db.GetDB()

	var empleado stucts.Empleados
	err := database.QueryRow("SELECT id, nombre, apellido, email, telefono, posicion FROM empleados WHERE id = ?", id).
		Scan(&empleado.ID, &empleado.Nombre, &empleado.Apellido, &empleado.Email, &empleado.Telefono, &empleado.Posicion)

	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "Empleado not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error fetching empleado: " + err.Error()})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": empleado})
}

func updateEmpleado(c *gin.Context) {
	id := c.Param("id")
	var input stucts.EmpleadosInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	database := db.GetDB()
	result, err := database.Exec(
		"UPDATE empleados SET nombre = ?, apellido = ?, email = ?, telefono = ?, posicion = ? WHERE id = ?",
		input.Nombre, input.Apellido, input.Email, input.Telefono, input.Posicion, id,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error updating empleado: " + err.Error()})
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Empleado not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Empleado updated successfully"})
}

func deleteEmpleado(c *gin.Context) {
	id := c.Param("id")
	database := db.GetDB()

	result, err := database.Exec("DELETE FROM empleados WHERE id = ?", id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error deleting empleado: " + err.Error()})
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Empleado not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Empleado deleted successfully"})
}

func login(c *gin.Context) {
	var input stucts.LoginInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	database := db.GetDB()
	var empleado stucts.Empleados
	err := database.QueryRow("SELECT id, nombre, apellido, email, telefono, posicion FROM empleados WHERE email = ? AND password = ?", input.Email, input.Password).
		Scan(&empleado.ID, &empleado.Nombre, &empleado.Apellido, &empleado.Email, &empleado.Telefono, &empleado.Posicion)

	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid email or password"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error fetching empleado: " + err.Error()})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Login successful", "data": empleado})
}
