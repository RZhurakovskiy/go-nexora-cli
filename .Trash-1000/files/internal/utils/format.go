// Package utils содержит вспомогательные функции для форматирования данных.
// Предоставляет утилиты для преобразования байтов в читаемый формат и форматирования времени работы системы.
package utils

import "fmt"

// FormatBytes преобразует количество байтов в читаемый формат с единицами измерения.
// Поддерживает единицы: B, KB, MB, GB, TB, PB, EB.
// Пример: 1024 байта -> "1.00 KB", 1048576 байт -> "1.00 MB".
func FormatBytes(bytes uint64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.2f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}

// FormatUptime преобразует количество секунд в читаемый формат времени работы системы.
// Возвращает строку вида "X дней, Y часов, Z минут".
func FormatUptime(seconds uint64) string {
	days := int(seconds / 86400)
	hours := int((seconds % 86400) / 3600)
	minutes := int((seconds % 3600) / 60)
	return fmt.Sprintf("%d дней, %d часов, %d минут", days, hours, minutes)
}
