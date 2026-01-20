// Package cmd содержит команды CLI приложения.
// requests.go добавляет команду "requests" для выполнения заданного количества HTTP-запросов к сайту.
package cmd

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strconv"
	"time"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

type requestResult struct {
	index      int
	statusCode int
	duration   time.Duration
	err        error
}

var requestsCmd = &cobra.Command{
	Use:   "requests [url] [count]",
	Short: "Сделать N HTTP-запросов к сайту (в горутине)",
	Long: `Команда выполняет заданное количество HTTP GET запросов к URL.
Запросы выполняются в отдельной горутине, результаты печатаются в консоль с краткой статистикой.`,
	Args: cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		url := args[0]
		countStr := args[1]

		count, err := strconv.Atoi(countStr)
		if err != nil || count <= 0 {
			color.Red("Ошибка: count должен быть положительным числом")
			return
		}

		runRequests(url, count)
	},
}

func init() {
	rootCmd.AddCommand(requestsCmd)
}

func runRequests(url string, count int) {
	color.Cyan("\n╔════════════════════════════════════════════════════════════╗")
	color.Cyan("║                  ЗАПРОСЫ К САЙТУ                          ║")
	color.Cyan("╚════════════════════════════════════════════════════════════╝\n")

	color.Yellow("URL: %s", url)
	color.Yellow("Количество запросов: %d\n", count)

	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	results := make(chan requestResult, count)

	startAll := time.Now()

	// Вся "работа" выполняется в одной отдельной горутине (как вы просили).
	go func() {
		for i := 1; i <= count; i++ {
			reqCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)

			start := time.Now()
			req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, url, nil)
			if err != nil {
				cancel()
				results <- requestResult{index: i, err: err}
				continue
			}
			req.Header.Set("User-Agent", "nexora/requests")

			resp, err := client.Do(req)
			elapsed := time.Since(start)
			if err != nil {
				cancel()
				results <- requestResult{index: i, duration: elapsed, err: err}
				continue
			}

			_, _ = io.Copy(io.Discard, resp.Body)
			_ = resp.Body.Close()
			cancel()

			results <- requestResult{index: i, statusCode: resp.StatusCode, duration: elapsed, err: nil}
		}
		close(results)
	}()

	ok := 0
	fail := 0
	statusCounts := map[int]int{}
	var total time.Duration

	for r := range results {
		if r.err != nil {
			fail++
			color.Red("[%d/%d] Ошибка: %v", r.index, count, r.err)
			continue
		}

		ok++
		total += r.duration
		statusCounts[r.statusCode]++

		if r.statusCode >= 200 && r.statusCode < 300 {
			color.Green("[%d/%d] %d (%v)", r.index, count, r.statusCode, r.duration)
		} else if r.statusCode >= 300 && r.statusCode < 400 {
			color.Yellow("[%d/%d] %d (%v)", r.index, count, r.statusCode, r.duration)
		} else {
			color.Red("[%d/%d] %d (%v)", r.index, count, r.statusCode, r.duration)
		}
	}

	allElapsed := time.Since(startAll)

	fmt.Println()
	color.Cyan("Итоги:")
	fmt.Printf("  • Успешно: %d\n", ok)
	fmt.Printf("  • Ошибки: %d\n", fail)
	fmt.Printf("  • Общее время: %v\n", allElapsed)
	if ok > 0 {
		fmt.Printf("  • Среднее время (по успешным): %v\n", total/time.Duration(ok))
	}

	if len(statusCounts) > 0 {
		fmt.Println("  • Коды ответов:")
		codes := make([]int, 0, len(statusCounts))
		for code := range statusCounts {
			codes = append(codes, code)
		}
		sort.Ints(codes)
		for _, code := range codes {
			fmt.Printf("    - %d: %d\n", code, statusCounts[code])
		}
	}
}

