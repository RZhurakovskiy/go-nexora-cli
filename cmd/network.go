// Package cmd содержит команды для сетевого администрирования и диагностики.
// Предоставляет функционал для работы с сетевыми интерфейсами, подключениями,
// проверки доступности хостов и портов с поддержкой параллельной проверки.
package cmd

import (
	"fmt"
	stdnet "net"
	"strconv"
	"sync"
	"time"

	"cli-go/internal/utils"

	"github.com/fatih/color"
	"github.com/shirou/gopsutil/v3/net"
	"github.com/spf13/cobra"
)

var networkCmd = &cobra.Command{
	Use:   "network",
	Short: "Команды для сетевого администрирования",
	Long:  "Команды для диагностики и мониторинга сетевых подключений",
}

var interfacesCmd = &cobra.Command{
	Use:   "interfaces",
	Short: "Показать сетевые интерфейсы",
	Aliases: []string{"ifaces", "if"},
	Run: func(cmd *cobra.Command, args []string) {
		printInterfaces()
	},
}

var connectionsCmd = &cobra.Command{
	Use:   "connections",
	Short: "Показать активные сетевые подключения",
	Aliases: []string{"conn", "netstat"},
	Run: func(cmd *cobra.Command, args []string) {
		printConnections()
	},
}

var pingCmd = &cobra.Command{
	Use:   "ping [host]",
	Short: "Проверить доступность хоста",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		host := args[0]
		count, _ := cmd.Flags().GetInt("count")
		pingHost(host, count)
	},
}

var portCmd = &cobra.Command{
	Use:   "port [host] [port]",
	Short: "Проверить доступность порта",
	Args:  cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		host := args[0]
		
		if len(args) == 2 {
			port, err := strconv.Atoi(args[1])
			if err != nil {
				color.Red("Ошибка: неверный номер порта")
				return
			}
			checkPort(host, port)
		} else {
			ports := make([]int, 0, len(args)-1)
			for i := 1; i < len(args); i++ {
				port, err := strconv.Atoi(args[i])
				if err != nil {
					color.Red("Ошибка: неверный номер порта: %s", args[i])
					return
				}
				ports = append(ports, port)
			}
			if len(ports) > 0 {
				checkPortsParallel(host, ports)
			} else {
				cmd.Help()
			}
		}
	},
}

func init() {
	networkCmd.AddCommand(interfacesCmd)
	networkCmd.AddCommand(connectionsCmd)
	networkCmd.AddCommand(pingCmd)
	networkCmd.AddCommand(portCmd)
	
	pingCmd.Flags().IntP("count", "c", 4, "Количество пакетов для отправки")
}

// printInterfaces выводит список всех сетевых интерфейсов системы.
// Для каждого интерфейса показывает MAC адрес, MTU, IP адреса (IPv4 и IPv6)
// и статистику передачи данных (отправлено/получено байт и пакетов).
func printInterfaces() {
	color.Cyan("\n╔════════════════════════════════════════════════════════════╗")
	color.Cyan("║                  СЕТЕВЫЕ ИНТЕРФЕЙСЫ                      ║")
	color.Cyan("╚════════════════════════════════════════════════════════════╝\n")

	interfaces, _ := stdnet.Interfaces()

	for _, iface := range interfaces {
		addrs, _ := iface.Addrs()
		
		color.Yellow("Интерфейс: %s", iface.Name)
		fmt.Printf("  • MAC адрес: %s\n", iface.HardwareAddr)
		fmt.Printf("  • MTU: %d\n", iface.MTU)
		
		if len(addrs) > 0 {
			fmt.Printf("  • IP адреса:\n")
			for _, addr := range addrs {
				ip, _, _ := stdnet.ParseCIDR(addr.String())
				if ip != nil {
					if ip.To4() != nil {
						fmt.Printf("    - IPv4: %s\n", ip)
					} else {
						fmt.Printf("    - IPv6: %s\n", ip)
					}
				}
			}
		}
		
		stats, _ := net.IOCounters(true)
		for _, stat := range stats {
			if stat.Name == iface.Name {
				fmt.Printf("  • Отправлено: %s\n", utils.FormatBytes(stat.BytesSent))
				fmt.Printf("  • Получено: %s\n", utils.FormatBytes(stat.BytesRecv))
				fmt.Printf("  • Пакетов отправлено: %d\n", stat.PacketsSent)
				fmt.Printf("  • Пакетов получено: %d\n", stat.PacketsRecv)
				break
			}
		}
		fmt.Println()
	}
}

// printConnections выводит список активных сетевых подключений.
// Отображает PID процесса, локальный и удаленный адреса, статус подключения и тип (TCP/UDP).
// Показывает первые 50 подключений, если подключений больше - выводит информацию о количестве остальных.
func printConnections() {
	color.Cyan("\n╔════════════════════════════════════════════════════════════╗")
	color.Cyan("║                АКТИВНЫЕ СЕТЕВЫЕ ПОДКЛЮЧЕНИЯ               ║")
	color.Cyan("╚════════════════════════════════════════════════════════════╝\n")

	connections, _ := net.Connections("all")

	color.Yellow(fmt.Sprintf("%-8s %-20s %-20s %-12s %s\n", "PID", "ЛОКАЛЬНЫЙ АДРЕС", "УДАЛЕННЫЙ АДРЕС", "СТАТУС", "ТИП"))
	fmt.Println(string(color.CyanString("────────────────────────────────────────────────────────────────────────")))

	for i, conn := range connections {
		if i >= 50 {
			break
		}

		localAddr := fmt.Sprintf("%s:%d", conn.Laddr.IP, conn.Laddr.Port)
		remoteAddr := "N/A"
		if conn.Raddr.IP != "" {
			remoteAddr = fmt.Sprintf("%s:%d", conn.Raddr.IP, conn.Raddr.Port)
		}

		status := conn.Status
		connType := "TCP"
		if conn.Type == 2 {
			connType = "UDP"
		}

		fmt.Printf("%-8d %-20s %-20s %-12s %s\n", 
			conn.Pid, localAddr, remoteAddr, status, connType)
	}

	if len(connections) > 50 {
		color.Cyan(fmt.Sprintf("\n... и еще %d подключений\n", len(connections)-50))
	}
}

// pingHost проверяет доступность указанного хоста отправкой сетевых пакетов.
// Использует ICMP ping, при недоступности ICMP пытается TCP подключение к порту 80.
// Выводит статистику: количество отправленных/полученных пакетов, процент потерь и среднее время отклика.
func pingHost(host string, count int) {
	color.Cyan("\n╔════════════════════════════════════════════════════════════╗")
	color.Cyan("║                      PING %-30s ║", host)
	color.Cyan("╚════════════════════════════════════════════════════════════╝\n")

	successCount := 0
	var totalTime time.Duration

	for i := 0; i < count; i++ {
		start := time.Now()
		conn, err := stdnet.DialTimeout("ip4:icmp", host, 3*time.Second)
		if err != nil {
			conn, err = stdnet.DialTimeout("tcp", stdnet.JoinHostPort(host, "80"), 3*time.Second)
			if err != nil {
				color.Red("Пакет %d: Недоступен", i+1)
				continue
			}
		}
		conn.Close()
		
		elapsed := time.Since(start)
		totalTime += elapsed
		successCount++
		
		if elapsed < 10*time.Millisecond {
			color.Green("Пакет %d: Ответ получен за %v", i+1, elapsed)
		} else if elapsed < 100*time.Millisecond {
			color.Yellow("Пакет %d: Ответ получен за %v", i+1, elapsed)
		} else {
			color.Red("Пакет %d: Ответ получен за %v", i+1, elapsed)
		}
		
		time.Sleep(1 * time.Second)
	}

	fmt.Println()
	if successCount > 0 {
		avgTime := totalTime / time.Duration(successCount)
		color.Cyan("Статистика:")
		fmt.Printf("  • Отправлено: %d\n", count)
		fmt.Printf("  • Получено: %d\n", successCount)
		fmt.Printf("  • Потеряно: %d (%.1f%%)\n", count-successCount, float64(count-successCount)/float64(count)*100)
		fmt.Printf("  • Среднее время: %v\n", avgTime)
	} else {
		color.Red("Хост недоступен!")
	}
}

// checkPort проверяет доступность указанного порта на указанном хосте.
// Выполняет TCP подключение с таймаутом 5 секунд и выводит результат проверки.
// При успешном подключении пытается определить возможный сервис по номеру порта.
func checkPort(host string, port int) {
	color.Cyan("\n╔════════════════════════════════════════════════════════════╗")
	color.Cyan("║              ПРОВЕРКА ПОРТА %-30s ║", fmt.Sprintf("%s:%d", host, port))
	color.Cyan("╚════════════════════════════════════════════════════════════╝\n")

	address := stdnet.JoinHostPort(host, strconv.Itoa(port))
	
	color.Yellow("Проверка TCP подключения...")
	start := time.Now()
	conn, err := stdnet.DialTimeout("tcp", address, 5*time.Second)
	elapsed := time.Since(start)
	
	if err != nil {
		color.Red("Порт %d закрыт или недоступен", port)
		fmt.Printf("  Ошибка: %v\n", err)
		return
	}
	defer conn.Close()
	
	color.Green("Порт %d открыт и доступен", port)
	fmt.Printf("  • Время подключения: %v\n", elapsed)
	
	service := getServiceName(port)
	if service != "" {
		fmt.Printf("  • Возможный сервис: %s\n", service)
	}
}

// checkPortsParallel проверяет доступность нескольких портов параллельно с использованием горутин.
// Для каждого порта запускается отдельная горутина, что значительно ускоряет проверку.
// Выводит список открытых и закрытых портов с временем проверки каждого порта и общим временем выполнения.
func checkPortsParallel(host string, ports []int) {
	color.Cyan("\n╔════════════════════════════════════════════════════════════╗")
	color.Cyan("║         ПАРАЛЛЕЛЬНАЯ ПРОВЕРКА ПОРТОВ (ГОРУТИНЫ)          ║")
	color.Cyan("╚════════════════════════════════════════════════════════════╝\n")
	
	color.Yellow("Проверяем %d портов параллельно с использованием горутин...\n", len(ports))
	
	type portResult struct {
		port    int
		open    bool
		elapsed time.Duration
		err     error
	}
	
	results := make(chan portResult, len(ports))
	var wg sync.WaitGroup
	
	start := time.Now()
	
	for _, port := range ports {
		wg.Add(1)
		go func(p int) {
			defer wg.Done()
			
			address := stdnet.JoinHostPort(host, strconv.Itoa(p))
			portStart := time.Now()
			conn, err := stdnet.DialTimeout("tcp", address, 3*time.Second)
			elapsed := time.Since(portStart)
			
			if err != nil {
				results <- portResult{port: p, open: false, elapsed: elapsed, err: err}
				return
			}
			conn.Close()
			results <- portResult{port: p, open: true, elapsed: elapsed, err: nil}
		}(port)
	}
	
	go func() {
		wg.Wait()
		close(results)
	}()
	
	openPorts := make([]portResult, 0)
	closedPorts := make([]portResult, 0)
	
	for result := range results {
		if result.open {
			openPorts = append(openPorts, result)
		} else {
			closedPorts = append(closedPorts, result)
		}
	}
	
	totalTime := time.Since(start)
	
	if len(openPorts) > 0 {
		color.Green("\nОткрытые порты (%d):", len(openPorts))
		for _, result := range openPorts {
			service := getServiceName(result.port)
			serviceInfo := ""
			if service != "" {
				serviceInfo = fmt.Sprintf(" (%s)", service)
			}
			fmt.Printf("  • Порт %d: открыт%s (время: %v)\n", result.port, serviceInfo, result.elapsed)
		}
	}
	
	if len(closedPorts) > 0 {
		color.Red("\nЗакрытые порты (%d):", len(closedPorts))
		for _, result := range closedPorts {
			fmt.Printf("  • Порт %d: закрыт (время: %v)\n", result.port, result.elapsed)
		}
	}
	
	fmt.Printf(color.CyanString("\nОбщее время проверки: %v\n"), totalTime)
	fmt.Printf(color.YellowString("Использовано горутин: %d (параллельная проверка)\n"), len(ports))
}

// getServiceName возвращает название известного сервиса по номеру порта.
// Поддерживает определение популярных сервисов: SSH, HTTP, HTTPS, MySQL, PostgreSQL и других.
func getServiceName(port int) string {
	services := map[int]string{
		22:   "SSH",
		23:   "Telnet",
		25:   "SMTP",
		53:   "DNS",
		80:   "HTTP",
		443:  "HTTPS",
		3306: "MySQL",
		5432: "PostgreSQL",
		6379: "Redis",
		8080: "HTTP-Proxy",
		8443: "HTTPS-Alt",
	}
	
	if service, ok := services[port]; ok {
		return service
	}
	return ""
}


