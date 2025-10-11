# Business Manager SaaS

Sistema de gestión empresarial con Golang y React.

## Instalación

### Backend
```bash
cd Backend/MAIN
go mod download
go run main.go
```

### Frontend
```bash
cd frontend
npm install
npm run dev
```

## Inicio rápido

```bash
./start.sh
```

- Backend: http://localhost:8080
- Frontend: http://localhost:5173

## Tecnologías

- Backend: Golang, Gin, SQLite, JWT
- Frontend: React, Vite, Tailwind CSS, Axios

## Funcionalidades

- Autenticación con JWT
- Multi-tenancy (organizaciones)
- CRUD: Clientes, Productos, Ventas, Proveedores, Empleados
- Dashboard con métricas
- Diseño responsive

## Estructura

```
Backend/
  MAIN/main.go
  HANDLERS/auth.go, crud.go
  MIDDLEWARE/auth.go
  MODELOS/STUCTS/struct.go
DB/SQLITE.go
frontend/src/
  pages/
  components/
  api/
  context/
```
