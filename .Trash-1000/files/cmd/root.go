// Package cmd содержит корневую команду и инициализацию CLI приложения.
// Определяет главную команду sysadmin и подключает все подкоманды.
package cmd

import (
	"fmt"
	"os"

	"cli-go/internal/banner"
	"cli-go/internal/menu"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "sysadmin",
	Short: "Утилита для системного и сетевого администрирования",
	Long: `Мощная CLI утилита для системного и сетевого администрирования.
Предоставляет инструменты для мониторинга системы, управления процессами
и диагностики сетевых подключений.`,
	Run: func(cmd *cobra.Command, args []string) {
		banner.PrintBanner()
		fmt.Println()
		if len(args) == 0 {
			color.Cyan("Используйте --help для просмотра всех доступных команд")
			fmt.Println()
			menu.ShowInteractiveMenu()
		} else {
			color.Cyan("Используйте --help для просмотра доступных команд")
			fmt.Println()
		}
	},
}

// Execute запускает корневую команду и обрабатывает ошибки выполнения.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "%s: %v\n", color.RedString("Ошибка"), err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.AddCommand(systemCmd)
	rootCmd.AddCommand(networkCmd)
}
