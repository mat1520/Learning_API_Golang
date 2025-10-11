package handlers

import (
	"database/sql"
	"net/http"

	"github.com/gin-gonic/gin"

	stucts "github.com/mat1520/Learning_API_Golang/Backend/MODELOS/STUCTS"
	db "github.com/mat1520/Learning_API_Golang/DB"
)

// ==================== CLIENTES HANDLERS ====================
func CreateCliente(c *gin.Context) {
	var input stucts.ClientesInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	organizacionID, _ := c.Get("organizacion_id")

	database := db.GetDB()
	result, err := database.Exec(
		"INSERT INTO clientes (nombre, apellido, email, telefono, direccion, organizacion_id) VALUES (?, ?, ?, ?, ?, ?)",
		input.Nombre, input.Apellido, input.Email, input.Telefono, input.Direccion, organizacionID,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error creating cliente: " + err.Error()})
		return
	}

	id, _ := result.LastInsertId()
	c.JSON(http.StatusCreated, gin.H{"message": "Cliente created successfully", "id": id})
}

func GetClientes(c *gin.Context) {
	organizacionID, _ := c.Get("organizacion_id")

	database := db.GetDB()
	rows, err := database.Query("SELECT id, nombre, apellido, email, telefono, direccion FROM clientes WHERE organizacion_id = ?", organizacionID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error fetching clientes: " + err.Error()})
		return
	}
	defer rows.Close()

	var clientes []stucts.Clientes
	for rows.Next() {
		var cliente stucts.Clientes
		if err := rows.Scan(&cliente.ID, &cliente.Nombre, &cliente.Apellido, &cliente.Email, &cliente.Telefono, &cliente.Direccion); err != nil {
			continue
		}
		clientes = append(clientes, cliente)
	}

	if clientes == nil {
		clientes = []stucts.Clientes{}
	}

	c.JSON(http.StatusOK, gin.H{"data": clientes})
}

func GetClienteByID(c *gin.Context) {
	id := c.Param("id")
	organizacionID, _ := c.Get("organizacion_id")

	database := db.GetDB()

	var cliente stucts.Clientes
	err := database.QueryRow("SELECT id, nombre, apellido, email, telefono, direccion FROM clientes WHERE id = ? AND organizacion_id = ?", id, organizacionID).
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

func UpdateCliente(c *gin.Context) {
	id := c.Param("id")
	organizacionID, _ := c.Get("organizacion_id")

	var input stucts.ClientesInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	database := db.GetDB()
	result, err := database.Exec(
		"UPDATE clientes SET nombre = ?, apellido = ?, email = ?, telefono = ?, direccion = ? WHERE id = ? AND organizacion_id = ?",
		input.Nombre, input.Apellido, input.Email, input.Telefono, input.Direccion, id, organizacionID,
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

func DeleteCliente(c *gin.Context) {
	id := c.Param("id")
	organizacionID, _ := c.Get("organizacion_id")

	database := db.GetDB()

	result, err := database.Exec("DELETE FROM clientes WHERE id = ? AND organizacion_id = ?", id, organizacionID)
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

// ==================== PRODUCTOS HANDLERS ====================
func CreateProducto(c *gin.Context) {
	var input stucts.ProductosInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	organizacionID, _ := c.Get("organizacion_id")

	database := db.GetDB()
	result, err := database.Exec(
		"INSERT INTO productos (nombre, descripcion, precio, cantidad, organizacion_id) VALUES (?, ?, ?, ?, ?)",
		input.Nombre, input.Descripcion, input.Precio, input.Cantidad, organizacionID,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error creating producto: " + err.Error()})
		return
	}

	id, _ := result.LastInsertId()
	c.JSON(http.StatusCreated, gin.H{"message": "Producto created successfully", "id": id})
}

func GetProductos(c *gin.Context) {
	organizacionID, _ := c.Get("organizacion_id")

	database := db.GetDB()
	rows, err := database.Query("SELECT id, nombre, descripcion, precio, cantidad FROM productos WHERE organizacion_id = ?", organizacionID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error fetching productos: " + err.Error()})
		return
	}
	defer rows.Close()

	var productos []stucts.Productos
	for rows.Next() {
		var producto stucts.Productos
		if err := rows.Scan(&producto.ID, &producto.Nombre, &producto.Descripcion, &producto.Precio, &producto.Cantidad); err != nil {
			continue
		}
		productos = append(productos, producto)
	}

	if productos == nil {
		productos = []stucts.Productos{}
	}

	c.JSON(http.StatusOK, gin.H{"data": productos})
}

func GetProductoByID(c *gin.Context) {
	id := c.Param("id")
	organizacionID, _ := c.Get("organizacion_id")

	database := db.GetDB()

	var producto stucts.Productos
	err := database.QueryRow("SELECT id, nombre, descripcion, precio, cantidad FROM productos WHERE id = ? AND organizacion_id = ?", id, organizacionID).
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

func UpdateProducto(c *gin.Context) {
	id := c.Param("id")
	organizacionID, _ := c.Get("organizacion_id")

	var input stucts.ProductosInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	database := db.GetDB()
	result, err := database.Exec(
		"UPDATE productos SET nombre = ?, descripcion = ?, precio = ?, cantidad = ? WHERE id = ? AND organizacion_id = ?",
		input.Nombre, input.Descripcion, input.Precio, input.Cantidad, id, organizacionID,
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

func DeleteProducto(c *gin.Context) {
	id := c.Param("id")
	organizacionID, _ := c.Get("organizacion_id")

	database := db.GetDB()

	result, err := database.Exec("DELETE FROM productos WHERE id = ? AND organizacion_id = ?", id, organizacionID)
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
func CreateVenta(c *gin.Context) {
	var input stucts.VentasInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	organizacionID, _ := c.Get("organizacion_id")

	database := db.GetDB()

	var precio float64
	var cantidadDisponible int
	err := database.QueryRow("SELECT precio, cantidad FROM productos WHERE id = ? AND organizacion_id = ?", input.ProductoID, organizacionID).
		Scan(&precio, &cantidadDisponible)

	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "Producto not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error fetching producto: " + err.Error()})
		}
		return
	}

	if cantidadDisponible < input.Cantidad {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Insufficient product quantity"})
		return
	}

	total := precio * float64(input.Cantidad)

	result, err := database.Exec(
		"INSERT INTO ventas (cliente_id, producto_id, cantidad, total, organizacion_id) VALUES (?, ?, ?, ?, ?)",
		input.ClienteID, input.ProductoID, input.Cantidad, total, organizacionID,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error creating venta: " + err.Error()})
		return
	}

	_, err = database.Exec("UPDATE productos SET cantidad = cantidad - ? WHERE id = ?", input.Cantidad, input.ProductoID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error updating producto quantity: " + err.Error()})
		return
	}

	id, _ := result.LastInsertId()
	c.JSON(http.StatusCreated, gin.H{"message": "Venta created successfully", "id": id, "total": total})
}

func GetVentas(c *gin.Context) {
	organizacionID, _ := c.Get("organizacion_id")

	database := db.GetDB()
	rows, err := database.Query("SELECT id, cliente_id, producto_id, cantidad, total FROM ventas WHERE organizacion_id = ?", organizacionID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error fetching ventas: " + err.Error()})
		return
	}
	defer rows.Close()

	var ventas []stucts.Ventas
	for rows.Next() {
		var venta stucts.Ventas
		if err := rows.Scan(&venta.ID, &venta.ClienteID, &venta.ProductoID, &venta.Cantidad, &venta.Total); err != nil {
			continue
		}
		ventas = append(ventas, venta)
	}

	if ventas == nil {
		ventas = []stucts.Ventas{}
	}

	c.JSON(http.StatusOK, gin.H{"data": ventas})
}

// ==================== EMPLEADOS HANDLERS ====================
func CreateEmpleado(c *gin.Context) {
	var input stucts.EmpleadosInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	organizacionID, _ := c.Get("organizacion_id")

	database := db.GetDB()
	result, err := database.Exec(
		"INSERT INTO empleados (nombre, apellido, email, telefono, posicion, organizacion_id) VALUES (?, ?, ?, ?, ?, ?)",
		input.Nombre, input.Apellido, input.Email, input.Telefono, input.Posicion, organizacionID,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error creating empleado: " + err.Error()})
		return
	}

	id, _ := result.LastInsertId()
	c.JSON(http.StatusCreated, gin.H{"message": "Empleado created successfully", "id": id})
}

func GetEmpleados(c *gin.Context) {
	organizacionID, _ := c.Get("organizacion_id")

	database := db.GetDB()
	rows, err := database.Query("SELECT id, nombre, apellido, email, telefono, posicion FROM empleados WHERE organizacion_id = ?", organizacionID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error fetching empleados: " + err.Error()})
		return
	}
	defer rows.Close()

	var empleados []stucts.Empleados
	for rows.Next() {
		var empleado stucts.Empleados
		if err := rows.Scan(&empleado.ID, &empleado.Nombre, &empleado.Apellido, &empleado.Email, &empleado.Telefono, &empleado.Posicion); err != nil {
			continue
		}
		empleados = append(empleados, empleado)
	}

	if empleados == nil {
		empleados = []stucts.Empleados{}
	}

	c.JSON(http.StatusOK, gin.H{"data": empleados})
}

// ==================== PROVEEDORES HANDLERS ====================
func CreateProveedor(c *gin.Context) {
	var input stucts.ProveedoresInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	organizacionID, _ := c.Get("organizacion_id")

	database := db.GetDB()
	result, err := database.Exec(
		"INSERT INTO proveedores (nombre, apellido, email, telefono, direccion, organizacion_id) VALUES (?, ?, ?, ?, ?, ?)",
		input.Nombre, input.Apellido, input.Email, input.Telefono, input.Direccion, organizacionID,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error creating proveedor: " + err.Error()})
		return
	}

	id, _ := result.LastInsertId()
	c.JSON(http.StatusCreated, gin.H{"message": "Proveedor created successfully", "id": id})
}

func GetProveedores(c *gin.Context) {
	organizacionID, _ := c.Get("organizacion_id")

	database := db.GetDB()
	rows, err := database.Query("SELECT id, nombre, apellido, email, telefono, direccion FROM proveedores WHERE organizacion_id = ?", organizacionID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error fetching proveedores: " + err.Error()})
		return
	}
	defer rows.Close()

	var proveedores []stucts.Proveedores
	for rows.Next() {
		var proveedor stucts.Proveedores
		if err := rows.Scan(&proveedor.ID, &proveedor.Nombre, &proveedor.Apellido, &proveedor.Email, &proveedor.Telefono, &proveedor.Direccion); err != nil {
			continue
		}
		proveedores = append(proveedores, proveedor)
	}

	if proveedores == nil {
		proveedores = []stucts.Proveedores{}
	}

	c.JSON(http.StatusOK, gin.H{"data": proveedores})
}

func GetProveedorByID(c *gin.Context) {
	id := c.Param("id")
	organizacionID, _ := c.Get("organizacion_id")

	database := db.GetDB()

	var proveedor stucts.Proveedores
	err := database.QueryRow("SELECT id, nombre, apellido, email, telefono, direccion FROM proveedores WHERE id = ? AND organizacion_id = ?", id, organizacionID).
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

func UpdateProveedor(c *gin.Context) {
	id := c.Param("id")
	organizacionID, _ := c.Get("organizacion_id")

	var input stucts.ProveedoresInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	database := db.GetDB()
	result, err := database.Exec(
		"UPDATE proveedores SET nombre = ?, apellido = ?, email = ?, telefono = ?, direccion = ? WHERE id = ? AND organizacion_id = ?",
		input.Nombre, input.Apellido, input.Email, input.Telefono, input.Direccion, id, organizacionID,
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

func DeleteProveedor(c *gin.Context) {
	id := c.Param("id")
	organizacionID, _ := c.Get("organizacion_id")

	database := db.GetDB()

	result, err := database.Exec("DELETE FROM proveedores WHERE id = ? AND organizacion_id = ?", id, organizacionID)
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

// Placeholder for missing handlers
func GetVentaByID(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Get venta by ID"})
}

func UpdateVenta(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Update venta"})
}

func DeleteVenta(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Delete venta"})
}

func CreateCompra(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Create compra"})
}

func GetCompras(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Get compras"})
}

func GetCompraByID(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Get compra by ID"})
}

func UpdateCompra(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Update compra"})
}

func DeleteCompra(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Delete compra"})
}

func GetEmpleadoByID(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Get empleado by ID"})
}

func UpdateEmpleado(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Update empleado"})
}

func DeleteEmpleado(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Delete empleado"})
}
