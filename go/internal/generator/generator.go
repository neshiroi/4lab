// Package generator формирует тестовые записи покупок для лабораторной.
package generator

import "lr4variant15/internal/model"

// splitMix64 — детерминированный генератор 64-битных чисел.
// Его алгоритм повторяет реализацию из C++, чтобы совпадали тестовые наборы.
type splitMix64 struct{ state uint64 }

// next обновляет внутреннее состояние и возвращает следующее псевдослучайное число.
func (r *splitMix64) next() uint64 {
	r.state += 0x9E3779B97F4A7C15
	z := r.state
	z = (z ^ (z >> 30)) * 0xBF58476D1CE4E5B9
	z = (z ^ (z >> 27)) * 0x94D049BB133111EB
	return z ^ (z >> 31)
}

// Generate создаёт size строк чеков. Seed делает генерацию повторяемой:
// если передать то же значение seed, получится тот же массив покупок.
func Generate(size int, seed int64) []model.PurchaseLine {
	products := []string{"Чай", "Кофе", "Молоко", "Хлеб", "Сок", "Шоколад"}
	rng := splitMix64{state: uint64(seed)}
	data := make([]model.PurchaseLine, size)

	for i := range data {
		// Каждые три строки относятся к одному чеку.
		// Цена задаётся в копейках, количество — от 1 до 8 штук.
		data[i] = model.PurchaseLine{
			ReceiptID:      100000 + uint64(i/3),
			Product:        products[rng.next()%uint64(len(products))],
			UnitPriceCents: 50 + int64(rng.next()%149951),
			Quantity:       1 + int(rng.next()%8),
			LineNo:         uint64(i),
		}
	}
	return data
}
