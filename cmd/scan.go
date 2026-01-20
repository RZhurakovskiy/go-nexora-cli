// Package cmd содержит команды для сканирования сети и портов.
// Предоставляет функционал для сканирования диапазонов портов, подсетей
// и поиска активных хостов в сети.
package cmd

import (
	"fmt"
	stdnet "net"
	"strconv"
	"sync"
	"time"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var scanCmd = &cobra.Command{
	Use:   "scan",
	Short: "Команды для сканирования сети и портов",
	Long:  "Команды для сканирования портов, подсетей и поиска активных хостов",
}

var portScanCmd = &cobra.Command{
	Use:   "ports [host] [start-port] [end-port]",
	Short: "Сканировать диапазон портов на хосте",
	Args:  cobra.ExactArgs(3),
	Run: func(cmd *cobra.Command, args []string) {
		host := args[0]
		startPort, err1 := strconv.Atoi(args[1])
		endPort, err2 := strconv.Atoi(args[2])
		
		if err1 != nil || err2 != nil {
			color.Red("Ошибка: неверные номера портов")
			return
		}
		
		timeout, _ := cmd.Flags().GetInt("timeout")
		threads, _ := cmd.Flags().GetInt("threads")
		
		scanPortRange(host, startPort, endPort, time.Duration(timeout)*time.Second, threads)
	},
}

var subnetScanCmd = &cobra.Command{
	Use:   "subnet [subnet]",
	Short: "Сканировать подсеть на наличие активных хостов",
	Long:  "Пример: scan subnet 192.168.1.0/24",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		subnet := args[0]
		timeout, _ := cmd.Flags().GetInt("timeout")
		threads, _ := cmd.Flags().GetInt("threads")
		
		scanSubnet(subnet, time.Duration(timeout)*time.Second, threads)
	},
}

func init() {
	scanCmd.AddCommand(portScanCmd)
	scanCmd.AddCommand(subnetScanCmd)
	
	portScanCmd.Flags().IntP("timeout", "t", 1, "Таймаут подключения в секундах")
	portScanCmd.Flags().IntP("threads", "T", 100, "Количество параллельных потоков")
	
	subnetScanCmd.Flags().IntP("timeout", "t", 1, "Таймаут ping в секундах")
	subnetScanCmd.Flags().IntP("threads", "T", 50, "Количество параллельных потоков")
	
	rootCmd.AddCommand(scanCmd)
}

// scanPortRange сканирует диапазон портов на указанном хосте.
// Использует горутины для параллельного сканирования портов.
// Выводит список открытых портов с возможными сервисами.
func scanPortRange(host string, startPort, endPort int, timeout time.Duration, threads int) {
	color.Cyan("\n╔════════════════════════════════════════════════════════════╗")
	color.Cyan("║              СКАНИРОВАНИЕ ПОРТОВ                           ║")
	color.Cyan("╚════════════════════════════════════════════════════════════╝\n")
	
	color.Yellow("Сканирование %s, порты %d-%d", host, startPort, endPort)
	fmt.Printf("Таймаут: %v, Потоков: %d\n\n", timeout, threads)
	
	if startPort > endPort {
		color.Red("Ошибка: начальный порт больше конечного")
		return
	}
	
	if startPort < 1 || endPort > 65535 {
		color.Red("Ошибка: порты должны быть в диапазоне 1-65535")
		return
	}
	
	totalPorts := endPort - startPort + 1
	ports := make(chan int, totalPorts)
	results := make(chan portScanResult, totalPorts)
	
	var wg sync.WaitGroup
	semaphore := make(chan struct{}, threads)
	
	startTime := time.Now()
	
	for i := startPort; i <= endPort; i++ {
		ports <- i
	}
	close(ports)
	
	for port := range ports {
		wg.Add(1)
		semaphore <- struct{}{}
		
		go func(p int) {
			defer wg.Done()
			defer func() { <-semaphore }()
			
			address := stdnet.JoinHostPort(host, strconv.Itoa(p))
			conn, err := stdnet.DialTimeout("tcp", address, timeout)
			
			if err == nil {
				conn.Close()
				service := getServiceName(p)
				results <- portScanResult{port: p, open: true, service: service}
			} else {
				results <- portScanResult{port: p, open: false, service: ""}
			}
		}(port)
	}
	
	go func() {
		wg.Wait()
		close(results)
	}()
	
	openPorts := make([]portScanResult, 0)
	scanned := 0
	
	for result := range results {
		scanned++
		if result.open {
			openPorts = append(openPorts, result)
		}
		
		if scanned%100 == 0 {
			fmt.Printf("\rСканировано: %d/%d портов...", scanned, totalPorts)
		}
	}
	
	fmt.Printf("\rСканировано: %d/%d портов   \n\n", scanned, totalPorts)
	
	elapsed := time.Since(startTime)
	
	if len(openPorts) > 0 {
		color.Green("Найдено открытых портов: %d\n", len(openPorts))
		fmt.Println(string(color.CyanString("────────────────────────────────────────────────────────────────────────")))
		fmt.Printf("%-8s %-20s %s\n", "ПОРТ", "СТАТУС", "СЕРВИС")
		fmt.Println(string(color.CyanString("────────────────────────────────────────────────────────────────────────")))
		
		for _, result := range openPorts {
			serviceInfo := result.service
			if serviceInfo == "" {
				serviceInfo = "неизвестно"
			}
			color.Green("%-8d %-20s %s\n", result.port, "ОТКРЫТ", serviceInfo)
		}
	} else {
		color.Yellow("Открытых портов не найдено")
	}
	
	fmt.Printf(color.CyanString("\nВремя сканирования: %v\n"), elapsed)
	fmt.Printf(color.YellowString("Скорость: %.2f портов/сек\n"), float64(totalPorts)/elapsed.Seconds())
}

type portScanResult struct {
	port    int
	open    bool
	service string
}

// scanSubnet сканирует подсеть на наличие активных хостов.
// Использует ping для проверки доступности хостов в указанной подсети.
func scanSubnet(subnet string, timeout time.Duration, threads int) {
	color.Cyan("\n╔════════════════════════════════════════════════════════════╗")
	color.Cyan("║              СКАНИРОВАНИЕ ПОДСЕТИ                          ║")
	color.Cyan("╚════════════════════════════════════════════════════════════╝\n")
	
	color.Yellow("Сканирование подсети: %s", subnet)
	fmt.Printf("Таймаут: %v, Потоков: %d\n\n", timeout, threads)
	
	ip, ipNet, err := stdnet.ParseCIDR(subnet)
	if err != nil {
		color.Red("Ошибка: неверный формат подсети. Используйте формат: 192.168.1.0/24")
		return
	}
	
	hosts := generateHosts(ip, ipNet)
	if len(hosts) == 0 {
		color.Red("Ошибка: не удалось сгенерировать список хостов")
		return
	}
	
	color.Yellow("Сканирование %d хостов...\n", len(hosts))
	
	semaphore := make(chan struct{}, threads)
	results := make(chan hostScanResult, len(hosts))
	var wg sync.WaitGroup
	
	startTime := time.Now()
	
	for _, host := range hosts {
		wg.Add(1)
		semaphore <- struct{}{}
		
		go func(h string) {
			defer wg.Done()
			defer func() { <-semaphore }()
			
			alive := checkHostAlive(h, timeout)
			results <- hostScanResult{host: h, alive: alive}
		}(host)
	}
	
	go func() {
		wg.Wait()
		close(results)
	}()
	
	aliveHosts := make([]string, 0)
	scanned := 0
	
	for result := range results {
		scanned++
		if result.alive {
			aliveHosts = append(aliveHosts, result.host)
		}
		
		if scanned%10 == 0 {
			fmt.Printf("\rСканировано: %d/%d хостов...", scanned, len(hosts))
		}
	}
	
	fmt.Printf("\rСканировано: %d/%d хостов   \n\n", scanned, len(hosts))
	
	elapsed := time.Since(startTime)
	
	if len(aliveHosts) > 0 {
		color.Green("Найдено активных хостов: %d\n", len(aliveHosts))
		fmt.Println(string(color.CyanString("────────────────────────────────────────────────────────────────────────")))
		
		for _, host := range aliveHosts {
			color.Green("  %s\n", host)
		}
	} else {
		color.Yellow("Активных хостов не найдено")
	}
	
	fmt.Printf(color.CyanString("\nВремя сканирования: %v\n"), elapsed)
}

type hostScanResult struct {
	host  string
	alive bool
}

// generateHosts генерирует список IP адресов для сканирования из подсети.
func generateHosts(ip stdnet.IP, ipNet *stdnet.IPNet) []string {
	var hosts []string
	
	for ip := ip.Mask(ipNet.Mask); ipNet.Contains(ip); inc(ip) {
		hosts = append(hosts, ip.String())
	}
	
	return hosts[1 : len(hosts)-1]
}

// inc увеличивает IP адрес на единицу.
func inc(ip stdnet.IP) {
	for j := len(ip) - 1; j >= 0; j-- {
		ip[j]++
		if ip[j] > 0 {
			break
		}
	}
}

// checkHostAlive проверяет доступность хоста с помощью TCP подключения к портам 80 или 22.
func checkHostAlive(host string, timeout time.Duration) bool {
	conn, err := stdnet.DialTimeout("tcp", stdnet.JoinHostPort(host, "80"), timeout)
	if err != nil {
		conn, err = stdnet.DialTimeout("tcp", stdnet.JoinHostPort(host, "22"), timeout)
		if err != nil {
			return false
		}
	}
	conn.Close()
	return true
}

