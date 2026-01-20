# Инструкции по сборке

## Быстрая сборка для Windows 10 x64

Для Windows 10 x64 (64-битная система) используйте:

```bash
GOOS=windows GOARCH=amd64 go build -o sysadmin.exe
```

Или просто запустите скрипт сборки:

**Linux/macOS:**
```bash
./build.sh
```

**Windows:**
```cmd
build.bat
```

## Разница между архитектурами Windows

### Windows amd64 (x64) - 64-битная
- **GOARCH=amd64**
- Для Windows 10 x64, Windows 11
- Современные системы (с 2005 года)
- Поддерживает больше 4GB RAM
- **Рекомендуется для Windows 10 x64**

### Windows 386 (x86) - 32-битная
- **GOARCH=386**
- Для старых 32-битных систем Windows
- Ограничение до 4GB RAM
- Встречается редко в современных системах

## Поддерживаемые платформы

Скрипты сборки создают билды для:

1. **Linux amd64** - `sysadmin-linux-amd64`
2. **Windows amd64 (x64)** - `sysadmin-windows-amd64.exe`
3. **Windows 386 (x86)** - `sysadmin-windows-386.exe`
4. **macOS amd64** - `sysadmin-darwin-amd64`
5. **macOS arm64 (Apple Silicon)** - `sysadmin-darwin-arm64`

## Ручная сборка

### Windows 10 x64
```bash
GOOS=windows GOARCH=amd64 go build -o sysadmin.exe
```

### Windows 32-bit
```bash
GOOS=windows GOARCH=386 go build -o sysadmin-32.exe
```

### Linux
```bash
GOOS=linux GOARCH=amd64 go build -o sysadmin
```

### macOS Intel
```bash
GOOS=darwin GOARCH=amd64 go build -o sysadmin
```

### macOS Apple Silicon
```bash
GOOS=darwin GOARCH=arm64 go build -o sysadmin
```

## Использование собранного файла

После сборки для Windows:
1. Скопируйте `sysadmin.exe` на Windows машину
2. Запустите через командную строку или PowerShell:
   ```cmd
   sysadmin.exe
   ```
3. Или просто дважды кликните по файлу

## Требования

- Go 1.23 или выше
- Все зависимости будут включены в бинарный файл (статическая сборка)

## Примечания

- Для Windows 10 x64 используйте **amd64** архитектуру
- 32-битные версии Windows встречаются крайне редко
- Все бинарные файлы самодостаточны и не требуют установки Go на целевой системе

