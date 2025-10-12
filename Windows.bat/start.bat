@echo off
echo  Business Manager - Inicio Rápido
echo ====================================
echo.

REM Verificar si Docker está corriendo
docker info >nul 2>&1
if errorlevel 1 (
    echo Error: Docker no está corriendo.
    echo    Por favor inicia Docker Desktop primero.
    pause
    exit /b 1
)

echo  Docker está corriendo
echo.

REM Construir y ejecutar
echo 📦 Construyendo e iniciando contenedores...
docker-compose up --build -d

if %errorlevel% equ 0 (
    echo.
    echo ¡Aplicación iniciada correctamente!
    echo.
    echo 📱 Accede a la aplicación en:
    echo    Frontend: http://localhost
    echo    Backend API: http://localhost:8080
    echo.
    echo Ver logs en tiempo real:
    echo    docker-compose logs -f
    echo.
    echo Detener la aplicación:
    echo    docker-compose down
    echo.
) else (
    echo.
    echo Error al iniciar la aplicación
    echo    Revisa los logs con: docker-compose logs
    pause
    exit /b 1
)

pause
