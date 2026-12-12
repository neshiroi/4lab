// Package model содержит структуры данных, которыми обмениваются части программы.
package model

// PurchaseLine — одна товарная позиция в чеке исходного массива покупок.
type PurchaseLine struct {
	ReceiptID      uint64 // Номер кассового чека.
	Product        string // Название товара.
	UnitPriceCents int64  // Цена одной штуки в копейках/центах.
	Quantity       int    // Количество товара в этой строке чека.
	LineNo         uint64 // Позиция строки в исходном массиве.
}

// Match — копия найденной строки, дополненная рассчитанной стоимостью всей строки.
type Match struct {
	ReceiptID      uint64
	UnitPriceCents int64
	Quantity       int
	LineTotalCents int64 // UnitPriceCents * Quantity.
	LineNo         uint64
}

// ProcessResult — итог поиска: подробный список совпадений и общие суммы.
type ProcessResult struct {
	TotalQuantity     uint64 // Суммарное количество проданных единиц искомого товара.
	TotalRevenueCents int64  // Сумма по всем найденным строкам.
	Matches           []Match
}
