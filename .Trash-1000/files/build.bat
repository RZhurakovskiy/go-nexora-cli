@echo off
REM Скрипт для сборки приложения под Windows

echo Сборка SysAdmin CLI для разных платформ...
echo.

REM Создаем директорию bin если её нет
if not exist bin mkdir bin

REM Linux amd64
echo Сборка для Linux amd64...
set GOOS=linux
set GOARCH=amd64
go build -o bin\sysadmin-linux-amd64
if %errorlevel% equ 0 (
    echo [OK] Linux amd64 собран успешно
) else (
    echo [ERROR] Ошибка сборки Linux amd64
)
echo.

REM Windows amd64 (x64)
echo Сборка для Windows amd64 (x64)...
set GOOS=windows
set GOARCH=amd64
go build -o bin\sysadmin-windows-amd64.exe
if %errorlevel% equ 0 (
    echo [OK] Windows amd64 собран успешно
) else (
    echo [ERROR] Ошибка сборки Windows amd64
)
echo.

REM Windows 386 (x86 - 32 бита)
echo Сборка для Windows 386 (x86 - 32 бита)...
set GOOS=windows
set GOARCH=386
go build -o bin\sysadmin-windows-386.exe
if %errorlevel% equ 0 (
    echo [OK] Windows 386 собран успешно
) else (
    echo [ERROR] Ошибка сборки Windows 386
)
echo.

REM macOS amd64
echo Сборка для macOS amd64...
set GOOS=darwin
set GOARCH=amd64
go build -o bin\sysadmin-darwin-amd64
if %errorlevel% equ 0 (
    echo [OK] macOS amd64 собран успешно
) else (
    echo [ERROR] Ошибка сборки macOS amd64
)
echo.

REM macOS arm64 (Apple Silicon)
echo Сборка для macOS arm64 (Apple Silicon)...
set GOOS=darwin
set GOARCH=arm64
go build -o bin\sysadmin-darwin-arm64
if %errorlevel% equ 0 (
    echo [OK] macOS arm64 собран успешно
) else (
    echo [ERROR] Ошибка сборки macOS arm64
)
echo.

echo Сборка завершена!
echo Файлы находятся в директории bin\

pause

