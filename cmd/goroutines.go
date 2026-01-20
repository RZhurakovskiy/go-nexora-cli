// Package cmd содержит образовательные команды для демонстрации работы с горутинами в Go.
// Предоставляет примеры использования горутин, каналов, WaitGroup, select, worker pool и mutex
// для изучения конкурентного программирования.
package cmd

import (
	"fmt"
	"sync"
	"time"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var goroutinesCmd = &cobra.Command{
	Use:   "goroutines",
	Short: "Демонстрация работы горутин в Go",
	Long: `Образовательная команда для изучения горутин, каналов, 
WaitGroup, select и других паттернов конкурентного программирования в Go.`,
}

var demoBasicCmd = &cobra.Command{
	Use:   "basic",
	Short: "Базовый пример горутин",
	Long:  "Демонстрирует простой запуск горутин и их параллельное выполнение",
	Run: func(cmd *cobra.Command, args []string) {
		demoBasicGoroutines()
	},
}

var demoChannelsCmd = &cobra.Command{
	Use:   "channels",
	Short: "Пример работы с каналами",
	Long:  "Демонстрирует передачу данных через каналы",
	Run: func(cmd *cobra.Command, args []string) {
		demoChannels()
	},
}

var demoWaitGroupCmd = &cobra.Command{
	Use:   "waitgroup",
	Short: "Пример использования WaitGroup",
	Long:  "Демонстрирует синхронизацию горутин с помощью WaitGroup",
	Run: func(cmd *cobra.Command, args []string) {
		demoWaitGroup()
	},
}

var demoSelectCmd = &cobra.Command{
	Use:   "select",
	Short: "Пример использования select",
	Long:  "Демонстрирует работу select для выбора из нескольких каналов",
	Run: func(cmd *cobra.Command, args []string) {
		demoSelect()
	},
}

var demoWorkerPoolCmd = &cobra.Command{
	Use:   "workerpool",
	Short: "Пример worker pool паттерна",
	Long:  "Демонстрирует паттерн worker pool для параллельной обработки задач",
	Run: func(cmd *cobra.Command, args []string) {
		demoWorkerPool()
	},
}

var demoMutexCmd = &cobra.Command{
	Use:   "mutex",
	Short: "Пример использования Mutex",
	Long:  "Демонстрирует защиту общих данных с помощью Mutex",
	Run: func(cmd *cobra.Command, args []string) {
		demoMutex()
	},
}

func init() {
	goroutinesCmd.AddCommand(demoBasicCmd)
	goroutinesCmd.AddCommand(demoChannelsCmd)
	goroutinesCmd.AddCommand(demoWaitGroupCmd)
	goroutinesCmd.AddCommand(demoSelectCmd)
	goroutinesCmd.AddCommand(demoWorkerPoolCmd)
	goroutinesCmd.AddCommand(demoMutexCmd)
	
	rootCmd.AddCommand(goroutinesCmd)
}

// demoBasicGoroutines демонстрирует базовое использование горутин.
// Сравнивает последовательное и параллельное выполнение задач, показывая преимущества использования горутин.
func demoBasicGoroutines() {
	color.Cyan("\n╔════════════════════════════════════════════════════════════╗")
	color.Cyan("║              БАЗОВЫЙ ПРИМЕР ГОРУТИН                      ║")
	color.Cyan("╚════════════════════════════════════════════════════════════╝\n")

	color.Yellow("Пример 1: Последовательное выполнение (БЕЗ горутин)")
	fmt.Println("Запускаем 3 задачи последовательно...")
	start := time.Now()
	
	for i := 1; i <= 3; i++ {
		task(i)
	}
	
	sequentialTime := time.Since(start)
	fmt.Printf(color.GreenString("Время выполнения: %v\n\n"), sequentialTime)

	color.Yellow("Пример 2: Параллельное выполнение (С горутинами)")
	fmt.Println("Запускаем 3 задачи параллельно...")
	start = time.Now()
	
	for i := 1; i <= 3; i++ {
		go task(i)
	}
	
	time.Sleep(2 * time.Second)
	
	parallelTime := time.Since(start)
	fmt.Printf(color.GreenString("Время выполнения: %v\n"), parallelTime)
	fmt.Printf(color.CyanString("Ускорение: %.2fx\n\n"), float64(sequentialTime)/float64(parallelTime))
	
	color.Yellow("Объяснение:")
	fmt.Println("  • Без 'go': задачи выполняются одна за другой")
	fmt.Println("  • С 'go': задачи выполняются параллельно")
	fmt.Println("  • Горутины легковесны и могут выполняться одновременно")
}

// task имитирует выполнение задачи с задержкой.
func task(id int) {
	fmt.Printf("  [Задача %d] Начало работы...\n", id)
	time.Sleep(500 * time.Millisecond)
	fmt.Printf("  [Задача %d] Завершена!\n", id)
}

// demoChannels демонстрирует работу с каналами для передачи данных между горутинами.
// Показывает создание канала, отправку и получение данных, а также закрытие канала.
func demoChannels() {
	color.Cyan("\n╔════════════════════════════════════════════════════════════╗")
	color.Cyan("║              РАБОТА С КАНАЛАМИ                            ║")
	color.Cyan("╚════════════════════════════════════════════════════════════╝\n")

	color.Yellow("Пример: Передача данных через канал")
	
	ch := make(chan string)
	
	go func() {
		colors := []string{"красный", "зеленый", "синий", "желтый", "фиолетовый"}
		for _, color := range colors {
			ch <- color
			time.Sleep(300 * time.Millisecond)
		}
		close(ch)
	}()
	
	fmt.Println("Полученные цвета:")
	for color := range ch {
		fmt.Printf("  • Получен цвет: %s\n", color)
	}
	
	fmt.Println(color.GreenString("\nВсе данные получены!"))
	
	color.Yellow("\nОбъяснение:")
	fmt.Println("  • Канал (chan) - это способ передачи данных между горутинами")
	fmt.Println("  • ch <- data - отправка данных в канал")
	fmt.Println("  • data := <-ch - получение данных из канала")
	fmt.Println("  • close(ch) - закрытие канала")
	fmt.Println("  • for range ch - автоматическое чтение до закрытия канала")
}

// demoWaitGroup демонстрирует использование sync.WaitGroup для синхронизации горутин.
// Показывает как дождаться завершения всех запущенных горутин перед продолжением выполнения.
func demoWaitGroup() {
	color.Cyan("\n╔════════════════════════════════════════════════════════════╗")
	color.Cyan("║              ИСПОЛЬЗОВАНИЕ WAITGROUP                      ║")
	color.Cyan("╚════════════════════════════════════════════════════════════╝\n")

	color.Yellow("Пример: Ожидание завершения всех горутин")
	
	var wg sync.WaitGroup
	
	workers := 5
	fmt.Printf("Запускаем %d рабочих горутин...\n\n", workers)
	
	start := time.Now()
	
	for i := 1; i <= workers; i++ {
		wg.Add(1)
		
		go func(workerID int) {
			defer wg.Done()
			
			fmt.Printf("  [Рабочий %d] Начал работу\n", workerID)
			time.Sleep(time.Duration(workerID) * 200 * time.Millisecond)
			fmt.Printf("  [Рабочий %d] Завершил работу\n", workerID)
		}(i)
	}
	
	fmt.Println("Ожидаем завершения всех горутин...")
	wg.Wait()
	
	elapsed := time.Since(start)
		fmt.Printf(color.GreenString("\nВсе горутины завершены за %v\n"), elapsed)
	
	color.Yellow("\nОбъяснение:")
	fmt.Println("  • sync.WaitGroup - механизм ожидания завершения горутин")
	fmt.Println("  • wg.Add(n) - увеличивает счетчик на n")
	fmt.Println("  • wg.Done() - уменьшает счетчик на 1 (обычно в defer)")
	fmt.Println("  • wg.Wait() - блокирует выполнение пока счетчик не станет 0")
	fmt.Println("  • Позволяет дождаться завершения всех горутин")
}

// demoSelect демонстрирует использование оператора select для выбора из нескольких каналов.
// Показывает как обрабатывать данные из разных каналов одновременно.
func demoSelect() {
	color.Cyan("\n╔════════════════════════════════════════════════════════════╗")
	color.Cyan("║              ИСПОЛЬЗОВАНИЕ SELECT                          ║")
	color.Cyan("╚════════════════════════════════════════════════════════════╝\n")

	color.Yellow("Пример: Выбор из нескольких каналов")
	
	ch1 := make(chan string)
	ch2 := make(chan string)
	ch3 := make(chan string)
	
	go func() {
		time.Sleep(100 * time.Millisecond)
		ch1 <- "Данные из канала 1"
	}()
	
	go func() {
		time.Sleep(200 * time.Millisecond)
		ch2 <- "Данные из канала 2"
	}()
	
	go func() {
		time.Sleep(150 * time.Millisecond)
		ch3 <- "Данные из канала 3"
	}()
	
	fmt.Println("Ожидаем данные из любого канала...\n")
	
	for i := 0; i < 3; i++ {
		select {
		case msg1 := <-ch1:
			color.Green("  Получено из канала 1: %s", msg1)
		case msg2 := <-ch2:
			color.Yellow("  Получено из канала 2: %s", msg2)
		case msg3 := <-ch3:
			color.Cyan("  Получено из канала 3: %s", msg3)
		}
	}
	
	color.Yellow("\nОбъяснение:")
	fmt.Println("  • select - оператор для выбора из нескольких каналов")
	fmt.Println("  • Выполняется первый case с готовыми данными")
	fmt.Println("  • Если несколько каналов готовы, выбирается случайный")
	fmt.Println("  • Полезен для неблокирующих операций и таймаутов")
}

// demoWorkerPool демонстрирует паттерн worker pool для параллельной обработки задач.
// Показывает как ограничить количество одновременно работающих горутин и распределить задачи между ними.
func demoWorkerPool() {
	color.Cyan("\n╔════════════════════════════════════════════════════════════╗")
	color.Cyan("║              ПАТТЕРН WORKER POOL                          ║")
	color.Cyan("╚════════════════════════════════════════════════════════════╝\n")

	color.Yellow("Пример: Параллельная обработка задач с ограниченным числом воркеров")
	
	const numWorkers = 3
	const numTasks = 10
	
	tasks := make(chan int, numTasks)
	results := make(chan string, numTasks)
	
	var wg sync.WaitGroup
	
	fmt.Printf("Запускаем %d воркеров для обработки %d задач...\n\n", numWorkers, numTasks)
	
	for i := 1; i <= numWorkers; i++ {
		wg.Add(1)
		go worker(i, tasks, results, &wg)
	}
	
	for i := 1; i <= numTasks; i++ {
		tasks <- i
	}
	close(tasks)
	
	wg.Wait()
	close(results)
	
	fmt.Println("\nРезультаты:")
	for result := range results {
		fmt.Printf("  %s\n", result)
	}
	
	color.Yellow("\nОбъяснение:")
	fmt.Println("  • Worker Pool - паттерн для ограничения количества параллельных задач")
	fmt.Println("  • Создаем фиксированное число воркеров (горутин)")
	fmt.Println("  • Воркеры берут задачи из общего канала")
	fmt.Println("  • Позволяет контролировать нагрузку на систему")
}

// worker обрабатывает задачи из канала tasks и отправляет результаты в канал results.
// Используется в паттерне worker pool для параллельной обработки задач.
func worker(id int, tasks <-chan int, results chan<- string, wg *sync.WaitGroup) {
	defer wg.Done()
	
	for task := range tasks {
		time.Sleep(100 * time.Millisecond)
		result := fmt.Sprintf("[Воркер %d] Обработал задачу %d", id, task)
		results <- result
	}
}

// demoMutex демонстрирует использование sync.Mutex для защиты общих данных от race conditions.
// Сравнивает небезопасный доступ к общим данным без mutex и безопасный доступ с mutex.
func demoMutex() {
	color.Cyan("\n╔════════════════════════════════════════════════════════════╗")
	color.Cyan("║              ИСПОЛЬЗОВАНИЕ MUTEX                          ║")
	color.Cyan("╚════════════════════════════════════════════════════════════╝\n")

	color.Yellow("Пример: Защита общих данных от гонок (race conditions)")
	
	var unsafeCounter int
	
	var safeCounter int
	var mu sync.Mutex
	
	const numGoroutines = 100
	const incrementsPerGoroutine = 100
	
	var wg sync.WaitGroup
	
	fmt.Println("Тест 1: БЕЗ Mutex (небезопасно)")
	start := time.Now()
	wg.Add(numGoroutines)
	
	for i := 0; i < numGoroutines; i++ {
		go func() {
			defer wg.Done()
			for j := 0; j < incrementsPerGoroutine; j++ {
				unsafeCounter++
			}
		}()
	}
	
	wg.Wait()
	unsafeTime := time.Since(start)
	expected := numGoroutines * incrementsPerGoroutine
	fmt.Printf("  Ожидаемое значение: %d\n", expected)
	fmt.Printf("  Полученное значение: %d\n", unsafeCounter)
	if unsafeCounter != expected {
		color.Red("  ⚠ ОШИБКА! Потеря данных из-за гонки!\n")
	} else {
		color.Green("  Значение корректно (повезло)\n")
	}
	
	fmt.Println("\nТест 2: С Mutex (безопасно)")
	start = time.Now()
	wg.Add(numGoroutines)
	
	for i := 0; i < numGoroutines; i++ {
		go func() {
			defer wg.Done()
			for j := 0; j < incrementsPerGoroutine; j++ {
				mu.Lock()
				safeCounter++
				mu.Unlock()
			}
		}()
	}
	
	wg.Wait()
	safeTime := time.Since(start)
	fmt.Printf("  Ожидаемое значение: %d\n", expected)
	fmt.Printf("  Полученное значение: %d\n", safeCounter)
	if safeCounter == expected {
		color.Green("  Значение корректно!\n")
	}
	
	fmt.Printf("\nВремя без Mutex: %v\n", unsafeTime)
	fmt.Printf("Время с Mutex: %v\n", safeTime)
	
	color.Yellow("\nОбъяснение:")
	fmt.Println("  • Mutex (mutual exclusion) - механизм блокировки")
	fmt.Println("  • mu.Lock() - блокирует доступ другим горутинам")
	fmt.Println("  • mu.Unlock() - разблокирует доступ")
	fmt.Println("  • Защищает общие данные от одновременного доступа")
	fmt.Println("  • Предотвращает race conditions (гонки данных)")
	fmt.Println("  • Небольшая потеря производительности, но гарантирует корректность")
}

