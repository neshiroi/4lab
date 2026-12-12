// Package processor реализует последовательный и параллельный поиск товара.
package processor

import (
	"runtime"
	"sort"
	"sync"

	"lr4variant15/internal/model"
)

// addIfMatch проверяет одну строку покупки. При совпадении товара обновляет
// локальные суммы и сохраняет чек, цену, количество и стоимость строки.
func addIfMatch(result *model.ProcessResult, line model.PurchaseLine, target string) {
	if line.Product != target {
		return // Строка относится не к тому товару, который требуется найти.
	}
	result.TotalQuantity += uint64(line.Quantity)
	result.TotalRevenueCents += line.UnitPriceCents * int64(line.Quantity)
	result.Matches = append(result.Matches, model.Match{
		ReceiptID:      line.ReceiptID,
		UnitPriceCents: line.UnitPriceCents,
		Quantity:       line.Quantity,
		LineTotalCents: line.UnitPriceCents * int64(line.Quantity),
		LineNo:         line.LineNo,
	})
}

// sortMatches приводит результат к одному порядку независимо от того,
// в какой последовательности горутины закончили обработку своих частей.
func sortMatches(result *model.ProcessResult) {
	sort.Slice(result.Matches, func(i, j int) bool {
		if result.Matches[i].ReceiptID != result.Matches[j].ReceiptID {
			return result.Matches[i].ReceiptID < result.Matches[j].ReceiptID
		}
		return result.Matches[i].LineNo < result.Matches[j].LineNo
	})
}

// Sequential — простой эталонный вариант. Один цикл перебирает весь массив.
func Sequential(data []model.PurchaseLine, target string) model.ProcessResult {
	result := model.ProcessResult{Matches: make([]model.Match, 0)}
	for _, line := range data {
		addIfMatch(&result, line, target)
	}
	sortMatches(&result)
	return result
}

// Parallel делит массив на непересекающиеся диапазоны и передаёт каждый
// диапазон отдельной горутине. У каждой горутины свой ProcessResult — поэтому
// нет одновременной записи в общий срез и не требуется mutex для результатов.
func Parallel(data []model.PurchaseLine, target string, workers int) model.ProcessResult {
	if len(data) == 0 {
		return model.ProcessResult{Matches: make([]model.Match, 0)}
	}
	if workers < 1 {
		workers = 1
	}
	if workers > len(data) {
		workers = len(data) // Нет смысла запускать больше работников, чем записей.
	}

	local := make([]model.ProcessResult, workers) // Частичный ответ каждой горутины.
	var wg sync.WaitGroup
	wg.Add(workers)
	for worker := 0; worker < workers; worker++ {
		// Формулы гарантируют, что диапазоны покрывают массив без пропусков
		// и пересечений, даже когда len(data) не делится на workers нацело.
		begin := len(data) * worker / workers
		end := len(data) * (worker + 1) / workers
		go func(index, from, to int) {
			defer wg.Done() // Отмечаем завершение этой горутины при выходе.
			part := model.ProcessResult{Matches: make([]model.Match, 0)}
			for i := from; i < to; i++ {
				addIfMatch(&part, data[i], target)
			}
			local[index] = part // Каждая горутина записывает только в свой индекс.
		}(worker, begin, end)
	}

	wg.Wait() // Сначала ждём всех работников, только потом читаем их результаты.

	// Объединяем суммы и списки совпадений в общий ответ.
	result := model.ProcessResult{Matches: make([]model.Match, 0)}
	for _, part := range local {
		result.TotalQuantity += part.TotalQuantity
		result.TotalRevenueCents += part.TotalRevenueCents
		result.Matches = append(result.Matches, part.Matches...)
	}
	sortMatches(&result)
	return result
}

// SameResult сравнивает все поля двух результатов; используется для проверки
// того, что многопоточная версия не потеряла и не продублировала данные.
func SameResult(a, b model.ProcessResult) bool {
	if a.TotalQuantity != b.TotalQuantity || a.TotalRevenueCents != b.TotalRevenueCents || len(a.Matches) != len(b.Matches) {
		return false
	}
	for i := range a.Matches {
		if a.Matches[i] != b.Matches[i] {
			return false
		}
	}
	return true
}

// DefaultWorkers выбирает число горутин по количеству логических CPU,
// ограничивая его диапазоном 2..8 для удобного запуска по умолчанию.
func DefaultWorkers() int {
	workers := runtime.NumCPU()
	if workers < 2 {
		workers = 2
	}
	if workers > 8 {
		workers = 8
	}
	return workers
}
