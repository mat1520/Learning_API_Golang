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

// Authentication & Users
type Usuario struct {
	ID             int    `json:"id"`
	Email          string `json:"email"`
	Password       string `json:"-"` // Never send password in JSON
	Nombre         string `json:"nombre"`
	Apellido       string `json:"apellido"`
	OrganizacionID int    `json:"organizacion_id"`
	Rol            string `json:"rol"` // admin, manager, employee
	CreatedAt      string `json:"created_at"`
}

type UsuarioInput struct {
	Email          string `json:"email" binding:"required,email"`
	Password       string `json:"password" binding:"required,min=6"`
	Nombre         string `json:"nombre" binding:"required"`
	Apellido       string `json:"apellido" binding:"required"`
	OrganizacionID int    `json:"organizacion_id"`
	Rol            string `json:"rol"`
}

type Organizacion struct {
	ID        int    `json:"id"`
	Nombre    string `json:"nombre"`
	Plan      string `json:"plan"` // free, pro, enterprise
	Email     string `json:"email"`
	Telefono  string `json:"telefono"`
	CreatedAt string `json:"created_at"`
}

type OrganizacionInput struct {
	Nombre   string `json:"nombre" binding:"required"`
	Plan     string `json:"plan"`
	Email    string `json:"email" binding:"required,email"`
	Telefono string `json:"telefono" binding:"required"`
}

type LoginInput struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type LoginResponse struct {
	Token        string  `json:"token"`
	Usuario      Usuario `json:"usuario"`
	Organizacion string  `json:"organizacion"`
}

type RegisterInput struct {
	Email              string `json:"email" binding:"required,email"`
	Password           string `json:"password" binding:"required,min=6"`
	Nombre             string `json:"nombre" binding:"required"`
	Apellido           string `json:"apellido" binding:"required"`
	NombreOrganizacion string `json:"nombre_organizacion" binding:"required"`
}

// Dashboard & Analytics
type DashboardStats struct {
	TotalClientes  int     `json:"total_clientes"`
	TotalProductos int     `json:"total_productos"`
	TotalVentas    int     `json:"total_ventas"`
	TotalEmpleados int     `json:"total_empleados"`
	VentasTotales  float64 `json:"ventas_totales"`
	ComprasTotales float64 `json:"compras_totales"`
	Ganancia       float64 `json:"ganancia"`
	VentasMes      float64 `json:"ventas_mes"`
}

type VentaConDetalles struct {
	ID             int     `json:"id"`
	ClienteID      int     `json:"cliente_id"`
	ClienteNombre  string  `json:"cliente_nombre"`
	ProductoID     int     `json:"producto_id"`
	ProductoNombre string  `json:"producto_nombre"`
	Cantidad       int     `json:"cantidad"`
	Total          float64 `json:"total"`
	Fecha          string  `json:"fecha"`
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
