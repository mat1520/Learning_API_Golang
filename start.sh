#!/bin/bash

echo "Iniciando Business Management SaaS..."
echo ""

echo "Iniciando Backend (Golang)..."
cd Backend/MAIN
go run main.go &
BACKEND_PID=$!

sleep 2

echo ""
echo "Iniciando Frontend (React)..."
cd ../../frontend
npm run dev &
FRONTEND_PID=$!

echo ""
echo "Aplicación iniciada!"
echo "Backend: http://localhost:8080"
echo "Frontend: http://localhost:5173"
echo ""
echo "Presiona Ctrl+C para detener ambos servicios"

trap "kill $BACKEND_PID $FRONTEND_PID 2>/dev/null" EXIT

wait
