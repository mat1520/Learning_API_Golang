@echo off
echo  Business Manager - Detener Aplicación
echo =========================================
echo.

docker-compose down

echo.
echo  Aplicación detenida correctamente
echo.
echo  Los datos se mantienen guardados
echo.
echo  Para reiniciar: start.bat
echo   Para eliminar todo: docker-compose down -v --rmi all
pause
