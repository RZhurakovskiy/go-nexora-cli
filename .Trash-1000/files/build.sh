#!/bin/bash

# Скрипт для сборки приложения под разные платформы

echo "Сборка SysAdmin CLI для разных платформ..."
echo ""

# Linux amd64
echo "Сборка для Linux amd64..."
GOOS=linux GOARCH=amd64 go build -o bin/sysadmin-linux-amd64
if [ $? -eq 0 ]; then
    echo "✓ Linux amd64 собран успешно"
else
    echo "✗ Ошибка сборки Linux amd64"
fi
echo ""

# Windows amd64 (x64)
echo "Сборка для Windows amd64 (x64)..."
GOOS=windows GOARCH=amd64 go build -o bin/sysadmin-windows-amd64.exe
if [ $? -eq 0 ]; then
    echo "✓ Windows amd64 собран успешно"
else
    echo "✗ Ошибка сборки Windows amd64"
fi
echo ""

# Windows 386 (x86 - 32 бита)
echo "Сборка для Windows 386 (x86 - 32 бита)..."
GOOS=windows GOARCH=386 go build -o bin/sysadmin-windows-386.exe
if [ $? -eq 0 ]; then
    echo "✓ Windows 386 собран успешно"
else
    echo "✗ Ошибка сборки Windows 386"
fi
echo ""

# macOS amd64
echo "Сборка для macOS amd64..."
GOOS=darwin GOARCH=amd64 go build -o bin/sysadmin-darwin-amd64
if [ $? -eq 0 ]; then
    echo "✓ macOS amd64 собран успешно"
else
    echo "✗ Ошибка сборки macOS amd64"
fi
echo ""

# macOS arm64 (Apple Silicon)
echo "Сборка для macOS arm64 (Apple Silicon)..."
GOOS=darwin GOARCH=arm64 go build -o bin/sysadmin-darwin-arm64
if [ $? -eq 0 ]; then
    echo "✓ macOS arm64 собран успешно"
else
    echo "✗ Ошибка сборки macOS arm64"
fi
echo ""

echo "Сборка завершена!"
echo "Файлы находятся в директории bin/"

