package main

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

var students = []student{}

// Estructura para representar un estudiante

type student struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Age  int    `json:"age"`
}

func main() {
	// Crea un router Gin con middleware por defecto (logger y recovery)
	router := gin.Default()

	router.POST("/students", func(c *gin.Context) {
		var newStudent student

		// Vincula el JSON recibido a la estructura newStudent
		if err := c.BindJSON(&newStudent); err != nil {
			// Si hay un error en el enlace, responde con un error 400
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		// Responde con el estudiante creado y un estado 201
		students = append(students, newStudent)
		c.JSON(http.StatusCreated, newStudent)
	})

	router.GET("/students", func(c *gin.Context) {
		// Responde con una lista de estudiantes
		c.JSON(http.StatusOK, gin.H{"students": students})
	})

	// Accede mediante
	fmt.Println("Accede mediante: curl -X POST http://localhost:8080/students -H 'Content-Type: application/json' -d '{\"id\":\"1\",\"name\":\"John Doe\",\"age\":21}'")
	// Inicia el servidor en el puerto 8080 (por defecto)
	// El servidor escuchará en 0.0.0.0:8080 (localhost:8080 en Windows)
	router.Run()
}
