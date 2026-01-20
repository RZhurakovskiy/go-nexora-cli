// Package cmd содержит команды для мониторинга системных ресурсов.
// Предоставляет функционал для получения информации о системе, процессоре,
// памяти, дисках и запущенных процессах.
package cmd

import (
	"fmt"
	"runtime"
	"time"

	"cli-go/internal/utils"

	"github.com/fatih/color"
	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/host"
	"github.com/shirou/gopsutil/v3/mem"
	"github.com/shirou/gopsutil/v3/process"
	"github.com/spf13/cobra"
)

var systemCmd = &cobra.Command{
	Use:   "system",
	Short: "Команды для мониторинга системы",
	Long:  "Команды для получения информации о системе, CPU, памяти, дисках и процессах",
}

var infoCmd = &cobra.Command{
	Use:   "info",
	Short: "Показать общую информацию о системе",
	Run: func(cmd *cobra.Command, args []string) {
		printSystemInfo()
	},
}

var cpuCmd = &cobra.Command{
	Use:   "cpu",
	Short: "Показать информацию о CPU",
	Run: func(cmd *cobra.Command, args []string) {
		printCPUInfo()
	},
}

var memCmd = &cobra.Command{
	Use:   "mem",
	Short: "Показать информацию о памяти",
	Run: func(cmd *cobra.Command, args []string) {
		printMemoryInfo()
	},
}

var diskCmd = &cobra.Command{
	Use:   "disk",
	Short: "Показать информацию о дисках",
	Run: func(cmd *cobra.Command, args []string) {
		printDiskInfo()
	},
}

var processesCmd = &cobra.Command{
	Use:   "processes",
	Short: "Показать список процессов",
	Aliases: []string{"ps"},
	Run: func(cmd *cobra.Command, args []string) {
		printProcesses()
	},
}

func init() {
	systemCmd.AddCommand(infoCmd)
	systemCmd.AddCommand(cpuCmd)
	systemCmd.AddCommand(memCmd)
	systemCmd.AddCommand(diskCmd)
	systemCmd.AddCommand(processesCmd)
}

// printSystemInfo выводит общую информацию о системе и Go runtime.
// Отображает данные об операционной системе, ядре, hostname, uptime,
// а также информацию о версии Go и количестве доступных ресурсов.
func printSystemInfo() {
	color.Cyan("\n╔════════════════════════════════════════════════════════════╗")
	color.Cyan("║                    ИНФОРМАЦИЯ О СИСТЕМЕ                  ║")
	color.Cyan("╚════════════════════════════════════════════════════════════╝\n")

	hostInfo, _ := host.Info()
	
	color.Yellow("Операционная система:")
	fmt.Printf("  • Платформа: %s\n", hostInfo.Platform)
	fmt.Printf("  • Версия: %s\n", hostInfo.PlatformVersion)
	fmt.Printf("  • Семейство: %s\n", hostInfo.PlatformFamily)
	fmt.Printf("  • Архитектура: %s\n", hostInfo.KernelArch)
	fmt.Printf("  • Ядро: %s\n", hostInfo.KernelVersion)
	fmt.Printf("  • Hostname: %s\n", hostInfo.Hostname)
	fmt.Printf("  • Uptime: %s\n", utils.FormatUptime(hostInfo.Uptime))
	
	color.Yellow("\nGo Runtime:")
	fmt.Printf("  • Версия Go: %s\n", runtime.Version())
	fmt.Printf("  • ОС: %s\n", runtime.GOOS)
	fmt.Printf("  • Архитектура: %s\n", runtime.GOARCH)
	fmt.Printf("  • Количество CPU: %d\n", runtime.NumCPU())
	fmt.Printf("  • Количество горутин: %d\n", runtime.NumGoroutine())
}

// printCPUInfo выводит информацию о процессоре и его текущей загрузке.
// Показывает модель процессора, количество ядер, частоту и процент использования CPU.
func printCPUInfo() {
	color.Cyan("\n╔════════════════════════════════════════════════════════════╗")
	color.Cyan("║                      ИНФОРМАЦИЯ О CPU                     ║")
	color.Cyan("╚════════════════════════════════════════════════════════════╝\n")

	cpuInfo, _ := cpu.Info()
	cpuPercent, _ := cpu.Percent(time.Second, false)

	if len(cpuInfo) > 0 {
		info := cpuInfo[0]
		color.Yellow("Процессор:")
		fmt.Printf("  • Модель: %s\n", info.ModelName)
		fmt.Printf("  • Ядер: %d\n", info.Cores)
		fmt.Printf("  • Потоков: %d\n", info.Cores*2)
		fmt.Printf("  • Частота: %.2f GHz\n", info.Mhz/1000)
	}

	color.Yellow("\nИспользование:")
	if len(cpuPercent) > 0 {
		usage := cpuPercent[0]
		fmt.Printf("  • Загрузка CPU: ")
		if usage > 80 {
			color.Red("%.2f%%", usage)
		} else if usage > 50 {
			color.Yellow("%.2f%%", usage)
		} else {
			color.Green("%.2f%%", usage)
		}
		fmt.Println()
	}
}

// printMemoryInfo выводит информацию об использовании оперативной памяти и swap.
// Отображает общий объем, использованное и свободное пространство,
// а также предупреждения при высоком использовании памяти.
func printMemoryInfo() {
	color.Cyan("\n╔════════════════════════════════════════════════════════════╗")
	color.Cyan("║                    ИНФОРМАЦИЯ О ПАМЯТИ                    ║")
	color.Cyan("╚════════════════════════════════════════════════════════════╝\n")

	memInfo, _ := mem.VirtualMemory()
	swapInfo, _ := mem.SwapMemory()

	color.Yellow("Оперативная память:")
	fmt.Printf("  • Всего: %s\n", utils.FormatBytes(memInfo.Total))
	fmt.Printf("  • Использовано: %s (%.2f%%)\n", utils.FormatBytes(memInfo.Used), memInfo.UsedPercent)
	fmt.Printf("  • Свободно: %s\n", utils.FormatBytes(memInfo.Available))
	fmt.Printf("  • Кэш: %s\n", utils.FormatBytes(memInfo.Cached))

	if memInfo.UsedPercent > 80 {
		color.Red("  ⚠ Высокое использование памяти!")
	} else if memInfo.UsedPercent > 50 {
		color.Yellow("  ⚠ Умеренное использование памяти")
	} else {
		color.Green("  Нормальное использование памяти")
	}

	color.Yellow("\nSwap:")
	fmt.Printf("  • Всего: %s\n", utils.FormatBytes(swapInfo.Total))
	fmt.Printf("  • Использовано: %s (%.2f%%)\n", utils.FormatBytes(swapInfo.Used), swapInfo.UsedPercent)
	fmt.Printf("  • Свободно: %s\n", utils.FormatBytes(swapInfo.Free))
}

// printDiskInfo выводит информацию о всех подключенных дисках и разделах.
// Для каждого диска показывает точку монтирования, файловую систему,
// общий объем, использованное и свободное пространство с предупреждениями.
func printDiskInfo() {
	color.Cyan("\n╔════════════════════════════════════════════════════════════╗")
	color.Cyan("║                    ИНФОРМАЦИЯ О ДИСКАХ                    ║")
	color.Cyan("╚════════════════════════════════════════════════════════════╝\n")

	partitions, _ := disk.Partitions(false)

	for _, partition := range partitions {
		usage, _ := disk.Usage(partition.Mountpoint)
		
		color.Yellow("\nДиск: %s", partition.Device)
		fmt.Printf("  • Точка монтирования: %s\n", partition.Mountpoint)
		fmt.Printf("  • Файловая система: %s\n", partition.Fstype)
		fmt.Printf("  • Всего: %s\n", utils.FormatBytes(usage.Total))
		fmt.Printf("  • Использовано: %s (%.2f%%)\n", utils.FormatBytes(usage.Used), usage.UsedPercent)
		fmt.Printf("  • Свободно: %s\n", utils.FormatBytes(usage.Free))

		if usage.UsedPercent > 90 {
			color.Red("  ⚠ Критически мало места!")
		} else if usage.UsedPercent > 80 {
			color.Yellow("  ⚠ Мало свободного места")
		} else {
			color.Green("  Достаточно места")
		}
	}
}

// printProcesses выводит список активных процессов с информацией об использовании ресурсов.
// Отображает PID, процент использования CPU и памяти, имя процесса и объем используемой памяти.
// Показывает первые 20 процессов, если процессов больше - выводит информацию о количестве остальных.
func printProcesses() {
	color.Cyan("\n╔════════════════════════════════════════════════════════════╗")
	color.Cyan("║                      СПИСОК ПРОЦЕССОВ                     ║")
	color.Cyan("╚════════════════════════════════════════════════════════════╝\n")

	processes, _ := process.Processes()

	color.Yellow(fmt.Sprintf("%-8s %-8s %-8s %-30s %s\n", "PID", "CPU%", "MEM%", "ИМЯ", "ПАМЯТЬ"))
	fmt.Println(string(color.CyanString("────────────────────────────────────────────────────────────────────────")))

	for i, proc := range processes {
		if i >= 20 {
			break
		}

		name, _ := proc.Name()
		cpuPercent, _ := proc.CPUPercent()
		memPercent, _ := proc.MemoryPercent()
		memInfo, _ := proc.MemoryInfo()

		pid := proc.Pid
		cpuStr := fmt.Sprintf("%.2f", cpuPercent)
		memStr := fmt.Sprintf("%.2f", memPercent)
		memBytes := utils.FormatBytes(memInfo.RSS)

		if len(name) > 30 {
			name = name[:27] + "..."
		}

		fmt.Printf("%-8d %-8s %-8s %-30s %s\n", pid, cpuStr, memStr, name, memBytes)
	}

	if len(processes) > 20 {
		color.Cyan(fmt.Sprintf("\n... и еще %d процессов\n", len(processes)-20))
	}
}


