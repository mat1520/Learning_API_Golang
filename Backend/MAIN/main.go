package main

import (
	"fmt"
	"net/http"

	handlers "github.com/mat1520/Learning_API_Golang/Backend/HANDLERS"
	middleware "github.com/mat1520/Learning_API_Golang/Backend/MIDDLEWARE"
	db "github.com/mat1520/Learning_API_Golang/DB"

	"github.com/gin-gonic/gin"
)

func main() {
	db.InitDB()
	defer db.CloseDB()

	r := gin.Default()

	// CORS Middleware
	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	// Public routes
	r.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "Welcome to Business Management SaaS API",
			"version": "2.0",
		})
	})

	r.POST("/register", handlers.Register)
	r.POST("/login", handlers.Login)

	// Protected routes
	protected := r.Group("/api")
	protected.Use(middleware.AuthMiddleware())
	{
		// Dashboard
		protected.GET("/dashboard/stats", handlers.GetDashboardStats)
		protected.GET("/dashboard/recent-sales", handlers.GetRecentSales)

		// Clientes
		protected.POST("/clientes", handlers.CreateCliente)
		protected.GET("/clientes", handlers.GetClientes)
		protected.GET("/clientes/:id", handlers.GetClienteByID)
		protected.PUT("/clientes/:id", handlers.UpdateCliente)
		protected.DELETE("/clientes/:id", handlers.DeleteCliente)

		// Proveedores
		protected.POST("/proveedores", handlers.CreateProveedor)
		protected.GET("/proveedores", handlers.GetProveedores)
		protected.GET("/proveedores/:id", handlers.GetProveedorByID)
		protected.PUT("/proveedores/:id", handlers.UpdateProveedor)
		protected.DELETE("/proveedores/:id", handlers.DeleteProveedor)

		// Productos
		protected.POST("/productos", handlers.CreateProducto)
		protected.GET("/productos", handlers.GetProductos)
		protected.GET("/productos/:id", handlers.GetProductoByID)
		protected.PUT("/productos/:id", handlers.UpdateProducto)
		protected.DELETE("/productos/:id", handlers.DeleteProducto)

		// Ventas
		protected.POST("/ventas", handlers.CreateVenta)
		protected.GET("/ventas", handlers.GetVentas)

		// Empleados
		protected.POST("/empleados", handlers.CreateEmpleado)
		protected.GET("/empleados", handlers.GetEmpleados)
	}

	fmt.Println("🚀 Business Management SaaS API Server")
	fmt.Println("📡 Server running on http://localhost:8080")
	fmt.Println("📚 API Documentation: /api/docs")
	if err := r.Run(":8080"); err != nil {
		fmt.Println("Failed to run server:", err)
	}
}
