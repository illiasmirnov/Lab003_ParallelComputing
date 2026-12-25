@echo off
cd /d "%~dp0"
chcp 65001 >nul
where go >nul 2>&1 || (echo Install Go from https://go.dev/dl/ & pause & exit /b 1)
go run .
pause
