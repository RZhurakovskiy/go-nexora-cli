/* Package cmd содержит команды для анализа использования дискового пространства.
Предоставляет функционал для анализа размеров директорий и поиска больших файлов. */
package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"cli-go/internal/utils"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var diskAnalysisCmd = &cobra.Command{
	Use:   "disk-usage [path]",
	Short: "Анализ использования дискового пространства",
	Long:  "Показывает размер директорий и помогает найти большие файлы и папки",
	Args:  cobra.MaximumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		path := "."
		if len(args) > 0 {
			path = args[0]
		}
		
		top, _ := cmd.Flags().GetInt("top")
		analyzeDiskUsage(path, top)
	},
}

func init() {
	diskAnalysisCmd.Flags().IntP("top", "n", 10, "Показать топ N самых больших директорий")
	systemCmd.AddCommand(diskAnalysisCmd)
}

type dirSize struct {
	path string
	size int64
}

/* analyzeDiskUsage анализирует использование дискового пространства в указанной директории.
Показывает топ самых больших директорий и общий размер. */
func analyzeDiskUsage(rootPath string, topN int) {
	color.Cyan("\n╔════════════════════════════════════════════════════════════╗")
	color.Cyan("║           АНАЛИЗ ИСПОЛЬЗОВАНИЯ ДИСКА                     ║")
	color.Cyan("╚════════════════════════════════════════════════════════════╝\n")
	
	absPath, err := filepath.Abs(rootPath)
	if err != nil {
		color.Red("Ошибка: неверный путь")
		return
	}
	
	color.Yellow("Анализ директории: %s\n", absPath)
	fmt.Println()
	
	dirSizes := make(map[string]int64)
	
	color.Yellow("Сканирование файлов...")
	
	err = filepath.Walk(rootPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		
		if !info.IsDir() {
			dir := filepath.Dir(path)
			dirSizes[dir] += info.Size()
		}
		
		return nil
	})
	
	if err != nil {
		color.Red("Ошибка при сканировании: %v", err)
		return
	}
	
	var sizes []dirSize
	for path, size := range dirSizes {
		sizes = append(sizes, dirSize{path: path, size: size})
	}
	
	sort.Slice(sizes, func(i, j int) bool {
		return sizes[i].size > sizes[j].size
	})
	
	totalSize := int64(0)
	for _, ds := range sizes {
		totalSize += ds.size
	}
	
	color.Green("Общий размер: %s\n", utils.FormatBytes(uint64(totalSize)))
	fmt.Println()
	
	if topN > len(sizes) {
		topN = len(sizes)
	}
	
	color.Yellow("Топ %d самых больших директорий:\n", topN)
	fmt.Println(string(color.CyanString("────────────────────────────────────────────────────────────────────────")))
	fmt.Printf("%-60s %15s\n", "ПУТЬ", "РАЗМЕР")
	fmt.Println(string(color.CyanString("────────────────────────────────────────────────────────────────────────")))
	
	for i := 0; i < topN && i < len(sizes); i++ {
		ds := sizes[i]
		percent := float64(ds.size) / float64(totalSize) * 100
		
		displayPath := ds.path
		if len(displayPath) > 58 {
			displayPath = "..." + displayPath[len(displayPath)-55:]
		}
		
		if percent > 10 {
			color.Red("%-60s %15s (%.1f%%)\n", displayPath, utils.FormatBytes(uint64(ds.size)), percent)
		} else if percent > 5 {
			color.Yellow("%-60s %15s (%.1f%%)\n", displayPath, utils.FormatBytes(uint64(ds.size)), percent)
		} else {
			fmt.Printf("%-60s %15s (%.1f%%)\n", displayPath, utils.FormatBytes(uint64(ds.size)), percent)
		}
	}
}

