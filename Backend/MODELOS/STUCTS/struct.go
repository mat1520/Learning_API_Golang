package stucts

type Clientes struct {
	ID        int    `json:"id"`
	Nombre    string `json:"nombre"`
	Apellido  string `json:"apellido"`
	Email     string `json:"email"`
	Telefono  string `json:"telefono"`
	Direccion string `json:"direccion"`
}

type ClientesInput struct {
	Nombre    string `json:"nombre" binding:"required"`
	Apellido  string `json:"apellido" binding:"required"`
	Email     string `json:"email" binding:"required,email"`
	Telefono  string `json:"telefono" binding:"required"`
	Direccion string `json:"direccion" binding:"required"`
}

type Proveedores struct {
	ID        int    `json:"id"`
	Nombre    string `json:"nombre"`
	Apellido  string `json:"apellido"`
	Email     string `json:"email"`
	Telefono  string `json:"telefono"`
	Direccion string `json:"direccion"`
}

type ProveedoresInput struct {
	Nombre    string `json:"nombre" binding:"required"`
	Apellido  string `json:"apellido" binding:"required"`
	Email     string `json:"email" binding:"required,email"`
	Telefono  string `json:"telefono" binding:"required"`
	Direccion string `json:"direccion" binding:"required"`
}

type Productos struct {
	ID          int     `json:"id"`
	Nombre      string  `json:"nombre"`
	Descripcion string  `json:"descripcion"`
	Precio      float64 `json:"precio"`
	Cantidad    int     `json:"cantidad"`
}

type ProductosInput struct {
	Nombre      string  `json:"nombre" binding:"required"`
	Descripcion string  `json:"descripcion" binding:"required"`
	Precio      float64 `json:"precio" binding:"required,gt=0"`
	Cantidad    int     `json:"cantidad" binding:"required,gte=0"`
}

type Ventas struct {
	ID         int     `json:"id"`
	ClienteID  int     `json:"cliente_id"`
	ProductoID int     `json:"producto_id"`
	Cantidad   int     `json:"cantidad"`
	Total      float64 `json:"total"`
}

type VentasInput struct {
	ClienteID  int `json:"cliente_id" binding:"required"`
	ProductoID int `json:"producto_id" binding:"required"`
	Cantidad   int `json:"cantidad" binding:"required,gt=0"`
}

type Compras struct {
	ID          int     `json:"id"`
	ProveedorID int     `json:"proveedor_id"`
	ProductoID  int     `json:"producto_id"`
	Cantidad    int     `json:"cantidad"`
	Total       float64 `json:"total"`
}

type ComprasInput struct {
	ProveedorID int `json:"proveedor_id" binding:"required"`
	ProductoID  int `json:"producto_id" binding:"required"`
	Cantidad    int `json:"cantidad" binding:"required,gt=0"`
}

type Empleados struct {
	ID       int    `json:"id"`
	Nombre   string `json:"nombre"`
	Apellido string `json:"apellido"`
	Email    string `json:"email"`
	Telefono string `json:"telefono"`
	Posicion string `json:"posicion"`
}

type EmpleadosInput struct {
	Nombre   string `json:"nombre" binding:"required"`
	Apellido string `json:"apellido" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Telefono string `json:"telefono" binding:"required"`
	Posicion string `json:"posicion" binding:"required"`
}

type LoginInput struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type LoginResponse struct {
	Token string `json:"token"`
}

type ErrorResponse struct {
	Message string `json:"message"`
}
type SuccessResponse struct {
	Message string `json:"message"`
}
type EmpleadoResponse struct {
	Data Empleados `json:"data"`
}
