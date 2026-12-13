// Package format - API форматирования результата и размера
package format

import (
	"fmt"
	"math"
	"strconv"
)

const bytesPerUnit = 1024

// Size - отформатировать размер с учетом флага human
func Size(size int64, human bool) string {
	units := []string{"B", "KB", "MB", "GB", "TB", "PB", "EB"}
	baseUnit := units[0]

	if !human || size < bytesPerUnit {
		return fmt.Sprintf("%d%s", size, baseUnit)
	}

	value := float64(size)
	for _, unit := range units[:len(units)-1] {
		if math.Round(value*10)/10 < bytesPerUnit {
			return fmt.Sprintf("%.1f%s", value, unit)
		}
		value /= bytesPerUnit
	}

	return fmt.Sprintf("%.1f%s", value, units[len(units)-1])
}

// SizePathLine - получить форматированный результат
func SizePathLine(size, path string) string {
	q := strconv.QuoteToGraphic(path)

	return fmt.Sprintf("%s\t%s\n", size, q[1:len(q)-1])
}
