// Package banner предоставляет функции для отображения ASCII баннера при запуске приложения.
// Использует библиотеку go-figure для создания красивого текстового логотипа.
package banner

import (
	"fmt"

	"github.com/common-nighthawk/go-figure"
	"github.com/fatih/color"
)

// PrintBanner выводит ASCII баннер с названием приложения и информацией о версии.
// Баннер отображается в стиле "slant" с цветным обрамлением.
func PrintBanner() {
	myFigure := figure.NewFigure("SysAdmin CLI", "slant", true)
	myFigure.Print()
	
	fmt.Println()
	color.Cyan("╔════════════════════════════════════════════════════════════╗")
	color.Cyan("║  Утилита для системного и сетевого администрирования     ║")
	color.Cyan("║  Версия: 1.0.0                                            ║")
	color.Cyan("╚════════════════════════════════════════════════════════════╝")
}
