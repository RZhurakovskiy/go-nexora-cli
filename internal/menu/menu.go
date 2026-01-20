/* Package menu предоставляет интерактивное меню для навигации по командам приложения.
 Использует библиотеку promptui для создания красивого интерактивного интерфейса
 с поддержкой поиска и навигации стрелками. */
package menu

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strconv"

	"github.com/fatih/color"
	"github.com/manifoldco/promptui"
)


type MenuItem struct {
	Label       string
	Description string
	Action      func()
}

/* ShowInteractiveMenu отображает главное интерактивное меню приложения.
 Позволяет пользователю выбирать команды из списка с помощью стрелок и поиска.
 После выполнения команды возвращает пользователя в меню. */
func ShowInteractiveMenu() {
	items := []MenuItem{
		{
			Label:       "Системная информация",
			Description: "Просмотр информации о системе, CPU, памяти, дисках и процессах",
			Action:      func() { runCommand("system", "info") },
		},
		{
			Label:       "Мониторинг CPU",
			Description: "Информация о процессоре и его загрузке",
			Action:      func() { runCommand("system", "cpu") },
		},
		{
			Label:       "Мониторинг памяти",
			Description: "Использование RAM и Swap памяти",
			Action:      func() { runCommand("system", "mem") },
		},
		{
			Label:       "Информация о дисках",
			Description: "Использование дискового пространства",
			Action:      func() { runCommand("system", "disk") },
		},
		{
			Label:       "Список процессов",
			Description: "Активные процессы с использованием ресурсов",
			Action:      func() { runCommand("system", "processes") },
		},
		{
			Label:       "Сетевые интерфейсы",
			Description: "Список всех сетевых интерфейсов с IP адресами",
			Action:      func() { runCommand("network", "interfaces") },
		},
		{
			Label:       "Активные подключения",
			Description: "Список всех сетевых подключений (netstat)",
			Action:      func() { runCommand("network", "connections") },
		},
		{
			Label:       "Ping хоста",
			Description: "Проверка доступности сетевого хоста",
			Action:      func() { runPingInteractive() },
		},
		{
			Label:       "Проверка портов",
			Description: "Проверка доступности портов (поддержка нескольких портов)",
			Action:      func() { runPortCheckInteractive() },
		},
		{
			Label:       "Сканирование портов",
			Description: "Сканирование диапазона портов на хосте",
			Action:      func() { runPortScanInteractive() },
		},
		{
			Label:       "Сканирование подсети",
			Description: "Поиск активных хостов в подсети",
			Action:      func() { runSubnetScanInteractive() },
		},
		{
			Label:       "DNS Lookup",
			Description: "Получение IP адресов для доменного имени",
			Action:      func() { runDNSLookupInteractive() },
		},
		{
			Label:       "Анализ использования диска",
			Description: "Поиск самых больших директорий и файлов",
			Action:      func() { runDiskAnalysisInteractive() },
		},
		{
			Label:       "Запросы",
			Description: "Сделать N HTTP-запросов к сайту (в горутине)",
			Action:      func() { runRequestsInteractive() },
		},
		{
			Label:       "Выход",
			Description: "Завершить работу программы",
			Action:      func() { os.Exit(0) },
		},
	}

	for {
		selected := showMenu("ГЛАВНОЕ МЕНЮ", items)
		if selected == -1 {
			fmt.Println()
			color.Yellow("Выход из программы...")
			os.Exit(0)
		}
		
		if selected >= 0 && selected < len(items) {
			items[selected].Action()
			
			fmt.Println()
			color.Cyan("Нажмите Enter для возврата в меню...")
			fmt.Scanln()
		}
	}
}

/* showMenu отображает интерактивное меню с указанным заголовком и списком пунктов.
 Возвращает индекс выбранного пункта или -1 при отмене (Ctrl+C).
 Поддерживает поиск по названию и описанию пунктов меню. */
func showMenu(title string, items []MenuItem) int {
	templates := &promptui.SelectTemplates{
		Label:    "{{ . }}?",
		Active:   color.CyanString("> {{ .Label | cyan }}"),
		Inactive: "  {{ .Label }}",
		Selected: color.GreenString("Выбрано: {{ .Label }}"),
		Details: `
╔════════════════════════════════════════════════════════════╗
║ {{ .Description }}                                         ║
╚════════════════════════════════════════════════════════════╝`,
		Help: `Используйте стрелки для навигации: ↑ ↓ и / для поиска`,
	}

	searcher := func(input string, index int) bool {
		item := items[index]
		name := item.Label + " " + item.Description
		return contains(name, input)
	}

	prompt := promptui.Select{
		Label:     title,
		Items:     items,
		Templates: templates,
		Size:      12,
		Searcher:  searcher,
	}

	index, _, err := prompt.Run()

	if err != nil {
		if err == promptui.ErrInterrupt {
			return -1
		}
		return -1
	}

	return index
}


/* runCommand выполняет указанную команду CLI приложения как подпроцесс.
Использует текущий исполняемый файл для запуска команды с переданными аргументами. */
func runCommand(cmd string, args ...string) {
	executable, err := os.Executable()
	if err != nil {
		executable = "./nexora"
	}

	var cmdArgs []string
	cmdArgs = append(cmdArgs, cmd)
	cmdArgs = append(cmdArgs, args...)

	command := exec.Command(executable, cmdArgs...)
	command.Stdout = os.Stdout
	command.Stderr = os.Stderr
	command.Stdin = os.Stdin

	if err := command.Run(); err != nil {
		if exitError, ok := err.(*exec.ExitError); ok {
			_ = exitError
		}
	}
}

/* runPingInteractive запрашивает у пользователя адрес хоста и выполняет команду ping.
 Использует интерактивный ввод с валидацией для получения адреса хоста. */
func runPingInteractive() {
	prompt := promptui.Prompt{
		Label: "Введите адрес хоста для ping",
		Validate: func(input string) error {
			if len(input) == 0 {
				return fmt.Errorf("адрес не может быть пустым")
			}
			return nil
		},
	}

	host, err := prompt.Run()
	if err != nil {
		if err == promptui.ErrInterrupt {
			return
		}
		color.Red("Ошибка: %v", err)
		return
	}

	runCommand("network", "ping", host)
}

/* runPortCheckInteractive запрашивает у пользователя адрес хоста и номера портов для проверки.
 Поддерживает ввод нескольких портов через пробел или запятую и выполняет параллельную проверку. */
func runPortCheckInteractive() {
	prompt := promptui.Prompt{
		Label: "Введите адрес хоста",
		Validate: func(input string) error {
			if len(input) == 0 {
				return fmt.Errorf("адрес не может быть пустым")
			}
			return nil
		},
	}

	host, err := prompt.Run()
	if err != nil {
		if err == promptui.ErrInterrupt {
			return
		}
		color.Red("Ошибка: %v", err)
		return
	}

	portsPrompt := promptui.Prompt{
		Label: "Введите номера портов через пробел (например: 22 80 443)",
		Validate: func(input string) error {
			if len(input) == 0 {
				return fmt.Errorf("нужно указать хотя бы один порт")
			}
			return nil
		},
	}

	ports, err := portsPrompt.Run()
	if err != nil {
		if err == promptui.ErrInterrupt {
			return
		}
		color.Red("Ошибка: %v", err)
		return
	}

	args := []string{"network", "port", host}
	portList := splitPorts(ports)
	args = append(args, portList...)

	runCommand(args[0], args[1:]...)
}

/* splitPorts разбивает строку с номерами портов на отдельные значения.
 Поддерживает разделители: пробел и запятая. Возвращает слайс строк с номерами портов. */
func splitPorts(ports string) []string {
	var result []string
	var current string
	
	for _, char := range ports {
		if char == ' ' || char == ',' {
			if len(current) > 0 {
				result = append(result, current)
				current = ""
			}
		} else {
			current += string(char)
		}
	}
	
	if len(current) > 0 {
		result = append(result, current)
	}
	
	return result
}

/* contains проверяет, содержит ли строка подстроку (регистронезависимый поиск). */
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0 || 
		indexOfSubstring(s, substr) >= 0)
}

/* indexOfSubstring находит индекс первого вхождения подстроки в строке.
 Возвращает -1, если подстрока не найдена. */
func indexOfSubstring(s, substr string) int {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}

/* clearScreen очищает экран терминала.
 Использует команду clear для Unix-систем и cls для Windows.
 runPortScanInteractive запрашивает у пользователя параметры для сканирования портов. */
func runPortScanInteractive() {
	hostPrompt := promptui.Prompt{
		Label: "Введите адрес хоста",
		Validate: func(input string) error {
			if len(input) == 0 {
				return fmt.Errorf("адрес не может быть пустым")
			}
			return nil
		},
	}

	host, err := hostPrompt.Run()
	if err != nil {
		if err == promptui.ErrInterrupt {
			return
		}
		color.Red("Ошибка: %v", err)
		return
	}

	startPortPrompt := promptui.Prompt{
		Label: "Начальный порт (например: 1)",
		Validate: func(input string) error {
			port, err := strconv.Atoi(input)
			if err != nil || port < 1 || port > 65535 {
				return fmt.Errorf("порт должен быть числом от 1 до 65535")
			}
			return nil
		},
	}

	startPort, err := startPortPrompt.Run()
	if err != nil {
		if err == promptui.ErrInterrupt {
			return
		}
		return
	}

	endPortPrompt := promptui.Prompt{
		Label: "Конечный порт (например: 1000)",
		Validate: func(input string) error {
			port, err := strconv.Atoi(input)
			if err != nil || port < 1 || port > 65535 {
				return fmt.Errorf("порт должен быть числом от 1 до 65535")
			}
			return nil
		},
	}

	endPort, err := endPortPrompt.Run()
	if err != nil {
		if err == promptui.ErrInterrupt {
			return
		}
		return
	}

	runCommand("scan", "ports", host, startPort, endPort)
}

/* runSubnetScanInteractive запрашивает у пользователя подсеть для сканирования. */
func runSubnetScanInteractive() {
	prompt := promptui.Prompt{
		Label: "Введите подсеть (например: 192.168.1.0/24)",
		Validate: func(input string) error {
			if len(input) == 0 {
				return fmt.Errorf("подсеть не может быть пустой")
			}
			return nil
		},
	}

	subnet, err := prompt.Run()
	if err != nil {
		if err == promptui.ErrInterrupt {
			return
		}
		color.Red("Ошибка: %v", err)
		return
	}

	runCommand("scan", "subnet", subnet)
}

/* runDNSLookupInteractive запрашивает у пользователя доменное имя для DNS lookup. */
func runDNSLookupInteractive() {
	prompt := promptui.Prompt{
		Label: "Введите доменное имя",
		Validate: func(input string) error {
			if len(input) == 0 {
				return fmt.Errorf("доменное имя не может быть пустым")
			}
			return nil
		},
	}

	hostname, err := prompt.Run()
	if err != nil {
		if err == promptui.ErrInterrupt {
			return
		}
		color.Red("Ошибка: %v", err)
		return
	}

	runCommand("network", "dns", "lookup", hostname)
}

/* runDiskAnalysisInteractive запрашивает у пользователя путь для анализа диска. */
func runDiskAnalysisInteractive() {
	prompt := promptui.Prompt{
		Label:    "Введите путь для анализа (Enter для текущей директории)",
		Validate: func(input string) error { return nil },
	}

	path, err := prompt.Run()
	if err != nil && err != promptui.ErrInterrupt {
		color.Red("Ошибка: %v", err)
		return
	}

	if path == "" {
		path = "."
	}

	runCommand("system", "disk-usage", path)
}

// runRequestsInteractive запрашивает у пользователя URL сайта и количество запросов,
// затем запускает команду requests.
func runRequestsInteractive() {
	urlPrompt := promptui.Prompt{
		Label: "Введите URL (например: https://example.com)",
		Validate: func(input string) error {
			if len(input) == 0 {
				return fmt.Errorf("URL не может быть пустым")
			}
			return nil
		},
	}

	url, err := urlPrompt.Run()
	if err != nil {
		if err == promptui.ErrInterrupt {
			return
		}
		color.Red("Ошибка: %v", err)
		return
	}

	countPrompt := promptui.Prompt{
		Label: "Введите количество запросов (например: 10)",
		Validate: func(input string) error {
			n, err := strconv.Atoi(input)
			if err != nil || n <= 0 {
				return fmt.Errorf("количество должно быть положительным числом")
			}
			return nil
		},
	}

	count, err := countPrompt.Run()
	if err != nil {
		if err == promptui.ErrInterrupt {
			return
		}
		color.Red("Ошибка: %v", err)
		return
	}

	runCommand("requests", url, count)
}

func clearScreen() {
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command("cmd", "/c", "cls")
	} else {
		cmd = exec.Command("clear")
	}
	cmd.Stdout = os.Stdout
	cmd.Run()
}

