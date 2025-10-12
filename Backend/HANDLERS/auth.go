package handlers

import (
	"database/sql"
	"net/http"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"

	middleware "github.com/mat1520/Learning_API_Golang/Backend/MIDDLEWARE"
	stucts "github.com/mat1520/Learning_API_Golang/Backend/MODELOS/STUCTS"
	db "github.com/mat1520/Learning_API_Golang/DB"
)

func Register(c *gin.Context) {
	var input stucts.RegisterInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	database := db.GetDB()

	// Check if user already exists
	var exists bool
	err := database.QueryRow("SELECT EXISTS(SELECT 1 FROM usuarios WHERE email = ?)", input.Email).Scan(&exists)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}
	if exists {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Este correo electrónico ya está registrado"})
		return
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error hashing password"})
		return
	}

	// Start transaction
	tx, err := database.Begin()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}
	defer tx.Rollback()

	// Create organization
	result, err := tx.Exec(
		"INSERT INTO organizaciones (nombre, plan, email, telefono) VALUES (?, ?, ?, ?)",
		input.NombreOrganizacion, "free", input.Email, "N/A",
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error creating organization: " + err.Error()})
		return
	}

	organizacionID, _ := result.LastInsertId()

	// Create user
	result, err = tx.Exec(
		"INSERT INTO usuarios (email, password, nombre, apellido, organizacion_id, rol) VALUES (?, ?, ?, ?, ?, ?)",
		input.Email, string(hashedPassword), input.Nombre, input.Apellido, organizacionID, "admin",
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error creating user: " + err.Error()})
		return
	}

	userID, _ := result.LastInsertId()

	// Commit transaction
	if err := tx.Commit(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error completing registration"})
		return
	}

	// Generate token
	token, err := middleware.GenerateToken(int(userID), input.Email, int(organizacionID), "admin")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error generating token"})
		return
	}

	usuario := stucts.Usuario{
		ID:             int(userID),
		Email:          input.Email,
		Nombre:         input.Nombre,
		Apellido:       input.Apellido,
		OrganizacionID: int(organizacionID),
		Rol:            "admin",
	}

	c.JSON(http.StatusCreated, stucts.LoginResponse{
		Token:        token,
		Usuario:      usuario,
		Organizacion: input.NombreOrganizacion,
	})
}

func Login(c *gin.Context) {
	var input stucts.LoginInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	database := db.GetDB()

	var usuario stucts.Usuario
	var password string
	var organizacionNombre string

	err := database.QueryRow(`
		SELECT u.id, u.email, u.password, u.nombre, u.apellido, u.organizacion_id, u.rol, o.nombre
		FROM usuarios u
		JOIN organizaciones o ON u.organizacion_id = o.id
		WHERE u.email = ?
	`, input.Email).Scan(
		&usuario.ID, &usuario.Email, &password, &usuario.Nombre, &usuario.Apellido,
		&usuario.OrganizacionID, &usuario.Rol, &organizacionNombre,
	)

	if err == sql.ErrNoRows {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "No existe una cuenta con este correo electrónico"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error en la base de datos"})
		return
	}

	// Verify password
	err = bcrypt.CompareHashAndPassword([]byte(password), []byte(input.Password))
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Contraseña incorrecta"})
		return
	}

	// Generate token
	token, err := middleware.GenerateToken(usuario.ID, usuario.Email, usuario.OrganizacionID, usuario.Rol)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error generating token"})
		return
	}

	c.JSON(http.StatusOK, stucts.LoginResponse{
		Token:        token,
		Usuario:      usuario,
		Organizacion: organizacionNombre,
	})
}

func GetDashboardStats(c *gin.Context) {
	organizacionID, _ := c.Get("organizacion_id")

	database := db.GetDB()
	var stats stucts.DashboardStats

	// Get counts
	database.QueryRow("SELECT COUNT(*) FROM clientes WHERE organizacion_id = ?", organizacionID).Scan(&stats.TotalClientes)
	database.QueryRow("SELECT COUNT(*) FROM productos WHERE organizacion_id = ?", organizacionID).Scan(&stats.TotalProductos)
	database.QueryRow("SELECT COUNT(*) FROM ventas WHERE organizacion_id = ?", organizacionID).Scan(&stats.TotalVentas)
	database.QueryRow("SELECT COUNT(*) FROM empleados WHERE organizacion_id = ?", organizacionID).Scan(&stats.TotalEmpleados)

	// Get totals
	database.QueryRow("SELECT COALESCE(SUM(total), 0) FROM ventas WHERE organizacion_id = ?", organizacionID).Scan(&stats.VentasTotales)
	database.QueryRow("SELECT COALESCE(SUM(total), 0) FROM compras WHERE organizacion_id = ?", organizacionID).Scan(&stats.ComprasTotales)

	stats.Ganancia = stats.VentasTotales - stats.ComprasTotales

	// Get current month sales
	database.QueryRow(`
		SELECT COALESCE(SUM(total), 0) 
		FROM ventas 
		WHERE organizacion_id = ? 
		AND strftime('%Y-%m', created_at) = strftime('%Y-%m', 'now')
	`, organizacionID).Scan(&stats.VentasMes)

	c.JSON(http.StatusOK, stats)
}

func GetRecentSales(c *gin.Context) {
	organizacionID, _ := c.Get("organizacion_id")

	database := db.GetDB()
	rows, err := database.Query(`
		SELECT v.id, v.cliente_id, c.nombre || ' ' || c.apellido, 
		       v.producto_id, p.nombre, v.cantidad, v.total, v.created_at
		FROM ventas v
		JOIN clientes c ON v.cliente_id = c.id
		JOIN productos p ON v.producto_id = p.id
		WHERE v.organizacion_id = ?
		ORDER BY v.created_at DESC
		LIMIT 10
	`, organizacionID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error fetching sales: " + err.Error()})
		return
	}
	defer rows.Close()

	var ventas []stucts.VentaConDetalles
	for rows.Next() {
		var venta stucts.VentaConDetalles
		if err := rows.Scan(&venta.ID, &venta.ClienteID, &venta.ClienteNombre,
			&venta.ProductoID, &venta.ProductoNombre, &venta.Cantidad, &venta.Total, &venta.Fecha); err != nil {
			continue
		}
		ventas = append(ventas, venta)
	}

	c.JSON(http.StatusOK, ventas)
}
