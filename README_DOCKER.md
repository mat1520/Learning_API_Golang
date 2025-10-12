# Business Manager - Guía de Instalación con Docker

## 📋 Requisitos Previos

- Docker instalado ([Descargar aquí](https://www.docker.com/products/docker-desktop))
- Docker Compose instalado (viene incluido con Docker Desktop)

## 🚀 Instalación Rápida

### 1. Clonar o descargar el proyecto

```bash
git clone <tu-repositorio>
cd Learning_API_Golang
```

### 2. Construir y ejecutar con Docker Compose

```bash
docker-compose up --build
```

Esto creará y ejecutará ambos contenedores (backend y frontend).

### 3. Acceder a la aplicación

- **Frontend**: http://localhost
- **Backend API**: http://localhost:8080

## 🛠️ Comandos Útiles

### Iniciar los contenedores
```bash
docker-compose up
```

### Iniciar en segundo plano
```bash
docker-compose up -d
```

### Detener los contenedores
```bash
docker-compose down
```

### Ver logs
```bash
docker-compose logs -f
```

### Reconstruir las imágenes
```bash
docker-compose up --build
```

### Eliminar todo (contenedores, imágenes, volúmenes)
```bash
docker-compose down -v --rmi all
```

## 📦 Estructura de Contenedores

- **backend**: Servidor API en Go (Puerto 8080)
- **frontend**: Aplicación React con Nginx (Puerto 80)
- **network**: Red interna para comunicación entre contenedores
- **volume**: Volumen persistente para la base de datos SQLite

## 🔧 Configuración

### Variables de Entorno

Puedes modificar las variables de entorno en `docker-compose.yml`:

```yaml
environment:
  - GIN_MODE=release
```

### Puertos

Para cambiar los puertos expuestos, modifica en `docker-compose.yml`:

```yaml
ports:
  - "8080:8080"  # Backend
  - "80:80"      # Frontend
```

## 📊 Base de Datos

La base de datos SQLite se almacena en el volumen `./data` y persiste entre reinicios de contenedores.

## 🐛 Solución de Problemas

### El puerto 80 está en uso
Si el puerto 80 ya está siendo usado:

```yaml
# En docker-compose.yml, cambia:
ports:
  - "3000:80"  # Ahora accede en http://localhost:3000
```

### Reconstruir completamente
Si tienes problemas, elimina todo y reconstruye:

```bash
docker-compose down -v --rmi all
docker-compose up --build
```

### Ver logs de un servicio específico
```bash
docker-compose logs -f backend
docker-compose logs -f frontend
```

## 📝 Credenciales de Prueba

Para probar la aplicación, primero regístrate en:
http://localhost/register

## 🔄 Actualizar la Aplicación

1. Descarga los cambios más recientes
2. Reconstruye las imágenes:
```bash
docker-compose up --build
```

## 💡 Notas

- La primera construcción puede tardar varios minutos
- Los datos se mantienen en el volumen `./data` incluso si eliminas los contenedores
- El frontend se sirve con Nginx optimizado para producción
- El backend corre en modo release para mejor rendimiento

## 🌐 Despliegue en Producción

Para producción, se recomienda:

1. Usar un dominio propio
2. Configurar SSL/TLS con Let's Encrypt
3. Usar variables de entorno para secretos
4. Configurar backups automáticos de la base de datos

## 📞 Soporte

Si encuentras problemas, revisa:
1. Los logs: `docker-compose logs -f`
2. Que Docker esté corriendo correctamente
3. Que los puertos no estén en uso por otras aplicaciones
