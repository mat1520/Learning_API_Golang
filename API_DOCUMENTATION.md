# API REST - Sistema de Gestión Empresarial

## Descripción
API REST completa para la gestión de una empresa, incluyendo clientes, proveedores, productos, ventas, compras y empleados.

## URL Base
```
http://localhost:8080
```

## Endpoints Disponibles

### 🏠 Inicio
- **GET** `/` - Mensaje de bienvenida

---

## 👥 CLIENTES

### Crear Cliente
- **POST** `/clientes`
- **Body (JSON)**:
```json
{
  "nombre": "Juan",
  "apellido": "Pérez",
  "email": "juan@example.com",
  "telefono": "555-1234",
  "direccion": "Calle Principal 123"
}
```

### Obtener Todos los Clientes
- **GET** `/clientes`

### Obtener Cliente por ID
- **GET** `/clientes/:id`

### Actualizar Cliente
- **PUT** `/clientes/:id`
- **Body (JSON)**: Mismo formato que crear

### Eliminar Cliente
- **DELETE** `/clientes/:id`

---

## 🏢 PROVEEDORES

### Crear Proveedor
- **POST** `/proveedores`
- **Body (JSON)**:
```json
{
  "nombre": "María",
  "apellido": "García",
  "email": "maria@proveedor.com",
  "telefono": "555-5678",
  "direccion": "Av. Industrial 456"
}
```

### Obtener Todos los Proveedores
- **GET** `/proveedores`

### Obtener Proveedor por ID
- **GET** `/proveedores/:id`

### Actualizar Proveedor
- **PUT** `/proveedores/:id`
- **Body (JSON)**: Mismo formato que crear

### Eliminar Proveedor
- **DELETE** `/proveedores/:id`

---

## 📦 PRODUCTOS

### Crear Producto
- **POST** `/productos`
- **Body (JSON)**:
```json
{
  "nombre": "Laptop Dell",
  "descripcion": "Laptop para oficina",
  "precio": 15000.50,
  "cantidad": 10
}
```

### Obtener Todos los Productos
- **GET** `/productos`

### Obtener Producto por ID
- **GET** `/productos/:id`

### Actualizar Producto
- **PUT** `/productos/:id`
- **Body (JSON)**: Mismo formato que crear

### Eliminar Producto
- **DELETE** `/productos/:id`

---

## 💰 VENTAS

### Crear Venta
- **POST** `/ventas`
- **Body (JSON)**:
```json
{
  "cliente_id": 1,
  "producto_id": 1,
  "cantidad": 2
}
```
**Nota**: El total se calcula automáticamente y se actualiza el inventario del producto.

### Obtener Todas las Ventas
- **GET** `/ventas`

### Obtener Venta por ID
- **GET** `/ventas/:id`

### Actualizar Venta
- **PUT** `/ventas/:id`
- **Body (JSON)**: Mismo formato que crear
**Nota**: Se ajusta automáticamente el inventario.

### Eliminar Venta
- **DELETE** `/ventas/:id`
**Nota**: Se restaura el inventario del producto.

---

## 🛒 COMPRAS

### Crear Compra
- **POST** `/compras`
- **Body (JSON)**:
```json
{
  "proveedor_id": 1,
  "producto_id": 1,
  "cantidad": 50
}
```
**Nota**: El total se calcula automáticamente y se incrementa el inventario del producto.

### Obtener Todas las Compras
- **GET** `/compras`

### Obtener Compra por ID
- **GET** `/compras/:id`

### Actualizar Compra
- **PUT** `/compras/:id`
- **Body (JSON)**: Mismo formato que crear
**Nota**: Se ajusta automáticamente el inventario.

### Eliminar Compra
- **DELETE** `/compras/:id`
**Nota**: Se reduce el inventario del producto.

---

## 👨‍💼 EMPLEADOS

### Crear Empleado
- **POST** `/empleados`
- **Body (JSON)**:
```json
{
  "nombre": "Carlos",
  "apellido": "Rodríguez",
  "email": "carlos@empresa.com",
  "telefono": "555-9876",
  "posicion": "Gerente de Ventas"
}
```

### Obtener Todos los Empleados
- **GET** `/empleados`

### Obtener Empleado por ID
- **GET** `/empleados/:id`

### Actualizar Empleado
- **PUT** `/empleados/:id`
- **Body (JSON)**: Mismo formato que crear

### Eliminar Empleado
- **DELETE** `/empleados/:id`

---

## 📊 Códigos de Estado HTTP

- **200 OK**: Operación exitosa
- **201 Created**: Recurso creado exitosamente
- **400 Bad Request**: Datos inválidos en la petición
- **404 Not Found**: Recurso no encontrado
- **500 Internal Server Error**: Error del servidor

---

## 🔧 Ejemplos de Uso con cURL

### Crear un Cliente
```bash
curl -X POST http://localhost:8080/clientes \
  -H "Content-Type: application/json" \
  -d '{
    "nombre": "Juan",
    "apellido": "Pérez",
    "email": "juan@example.com",
    "telefono": "555-1234",
    "direccion": "Calle Principal 123"
  }'
```

### Obtener Todos los Clientes
```bash
curl http://localhost:8080/clientes
```

### Crear un Producto
```bash
curl -X POST http://localhost:8080/productos \
  -H "Content-Type: application/json" \
  -d '{
    "nombre": "Laptop Dell",
    "descripcion": "Laptop para oficina",
    "precio": 15000.50,
    "cantidad": 10
  }'
```

### Crear una Venta
```bash
curl -X POST http://localhost:8080/ventas \
  -H "Content-Type: application/json" \
  -d '{
    "cliente_id": 1,
    "producto_id": 1,
    "cantidad": 2
  }'
```

### Crear una Compra
```bash
curl -X POST http://localhost:8080/compras \
  -H "Content-Type: application/json" \
  -d '{
    "proveedor_id": 1,
    "producto_id": 1,
    "cantidad": 50
  }'
```

---

## 🗄️ Base de Datos

El sistema utiliza SQLite con las siguientes tablas:

- **clientes**: id, nombre, apellido, email, telefono, direccion
- **proveedores**: id, nombre, apellido, email, telefono, direccion
- **productos**: id, nombre, descripcion, precio, cantidad
- **ventas**: id, cliente_id, producto_id, cantidad, total
- **compras**: id, proveedor_id, producto_id, cantidad, total
- **empleados**: id, nombre, apellido, email, telefono, posicion

---

## 🚀 Cómo Ejecutar

1. Compilar el proyecto:
```bash
go build -o api_server
```

2. Ejecutar el servidor:
```bash
./api_server
```

El servidor estará disponible en `http://localhost:8080`

---

## ⚙️ Características Especiales

### Gestión Automática de Inventario
- **Ventas**: Al crear una venta, se reduce automáticamente la cantidad del producto en el inventario.
- **Compras**: Al crear una compra, se incrementa automáticamente la cantidad del producto en el inventario.
- **Actualizaciones**: Al actualizar ventas o compras, se ajusta el inventario según los cambios.
- **Eliminaciones**: Al eliminar ventas o compras, se restaura el inventario correspondiente.

### Validaciones
- Emails válidos
- Precios mayores a 0
- Cantidades no negativas
- Verificación de existencia de productos antes de crear ventas/compras
- Verificación de inventario suficiente para ventas

---

## 📝 Notas

- La base de datos se crea automáticamente en el archivo `empresa.db`
- Todos los endpoints devuelven respuestas en formato JSON
- Los errores incluyen mensajes descriptivos
- El sistema valida automáticamente los datos de entrada usando las etiquetas `binding` de Gin
