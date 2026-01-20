# Руководство по изучению горутин в Go

Этот проект содержит практические примеры работы с горутинами в Go. Все примеры можно запустить через CLI и изучить исходный код.

## Что такое горутины?

**Горутина (goroutine)** - это легковесный поток выполнения в Go. Горутины позволяют выполнять код параллельно, что значительно ускоряет выполнение программ.

### Ключевые особенности:
- **Легковесные** - можно создавать тысячи горутин без проблем
- **Дешевые** - создание горутины стоит очень мало ресурсов
- **Параллельные** - выполняются одновременно на разных ядрах CPU

## Как запустить примеры

```bash
# Базовый пример
./sysadmin goroutines basic

# Каналы
./sysadmin goroutines channels

# WaitGroup
./sysadmin goroutines waitgroup

# Select
./sysadmin goroutines select

# Worker Pool
./sysadmin goroutines workerpool

# Mutex
./sysadmin goroutines mutex
```

## Примеры в коде

### 1. Базовые горутины (`goroutines basic`)

**Файл:** `cmd/goroutines.go`, функция `demoBasicGoroutines()`

**Что изучаем:**
- Как запустить горутину: `go functionName()`
- Разница между последовательным и параллельным выполнением
- Измерение производительности

**Ключевой код:**
```go
// БЕЗ горутин (последовательно)
for i := 1; i <= 3; i++ {
    task(i)  // Выполняется одна за другой
}

// С горутинами (параллельно)
for i := 1; i <= 3; i++ {
    go task(i)  // Выполняются одновременно!
}
```

### 2. Каналы (`goroutines channels`)

**Файл:** `cmd/goroutines.go`, функция `demoChannels()`

**Что изучаем:**
- Создание канала: `ch := make(chan string)`
- Отправка данных: `ch <- data`
- Получение данных: `data := <-ch`
- Закрытие канала: `close(ch)`
- Чтение через `for range`

**Ключевой код:**
```go
ch := make(chan string)

// Горутина отправляет данные
go func() {
    ch <- "данные"
    close(ch)
}()

// Читаем данные
for data := range ch {
    fmt.Println(data)
}
```

### 3. WaitGroup (`goroutines waitgroup`)

**Файл:** `cmd/goroutines.go`, функция `demoWaitGroup()`

**Что изучаем:**
- Синхронизация горутин
- `wg.Add(1)` - увеличить счетчик
- `wg.Done()` - уменьшить счетчик
- `wg.Wait()` - ждать пока счетчик не станет 0

**Ключевой код:**
```go
var wg sync.WaitGroup

for i := 0; i < 5; i++ {
    wg.Add(1)
    go func(id int) {
        defer wg.Done()  // Уменьшаем при завершении
        // работа...
    }(i)
}

wg.Wait()  // Ждем завершения всех
```

### 4. Select (`goroutines select`)

**Файл:** `cmd/goroutines.go`, функция `demoSelect()`

**Что изучаем:**
- Выбор из нескольких каналов
- Неблокирующие операции
- Обработка таймаутов

**Ключевой код:**
```go
select {
case msg1 := <-ch1:
    // Обработка данных из ch1
case msg2 := <-ch2:
    // Обработка данных из ch2
case <-time.After(1 * time.Second):
    // Таймаут
}
```

### 5. Worker Pool (`goroutines workerpool`)

**Файл:** `cmd/goroutines.go`, функция `demoWorkerPool()`

**Что изучаем:**
- Паттерн пула воркеров
- Ограничение параллелизма
- Распределение задач между воркерами

**Ключевой код:**
```go
// Создаем фиксированное число воркеров
for i := 0; i < numWorkers; i++ {
    go worker(tasks, results)
}

// Воркер обрабатывает задачи из канала
func worker(tasks <-chan int, results chan<- string) {
    for task := range tasks {
        // Обработка задачи
        results <- result
    }
}
```

### 6. Mutex (`goroutines mutex`)

**Файл:** `cmd/goroutines.go`, функция `demoMutex()`

**Что изучаем:**
- Защита общих данных
- Race conditions (гонки данных)
- `mu.Lock()` и `mu.Unlock()`

**Ключевой код:**
```go
var counter int
var mu sync.Mutex

go func() {
    mu.Lock()         // Блокируем доступ
    counter++         // Безопасная операция
    mu.Unlock()       // Разблокируем
}()
```

## Практический пример: Параллельная проверка портов

**Файл:** `cmd/network.go`, функция `checkPortsParallel()`

Это реальный пример использования горутин в проекте:

```go
// Проверяем несколько портов параллельно
for _, port := range ports {
    wg.Add(1)
    go func(p int) {
        defer wg.Done()
        // Проверка порта...
        results <- result
    }(port)
}
```

**Использование:**
```bash
./sysadmin network port localhost 22 80 443 3306
```

## Советы по изучению

1. **Начните с базовых примеров** - запустите `goroutines basic` и изучите код
2. **Читайте комментарии** - в коде много объяснений
3. **Экспериментируйте** - изменяйте код и смотрите что происходит
4. **Изучайте исходники** - все примеры в `cmd/goroutines.go`
5. **Практикуйтесь** - попробуйте написать свои примеры

## Дополнительные ресурсы

- [Официальная документация Go о горутинах](https://go.dev/tour/concurrency/1)
- [Effective Go - Concurrency](https://go.dev/doc/effective_go#concurrency)
- [Go by Example - Goroutines](https://gobyexample.com/goroutines)

## Что дальше?

После изучения примеров попробуйте:
1. Создать свою команду с горутинами
2. Оптимизировать существующие команды
3. Реализовать более сложные паттерны (context, errgroup и т.д.)

Удачи в изучении!

