// Программа демонстрирует многопоточность (конкурентность) и решает вариант 15.
// В Go единицей конкурентного выполнения является goroutine — лёгкая горутина.
package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"lr4variant15/internal/banker"
	"lr4variant15/internal/generator"
	"lr4variant15/internal/processor"
	"lr4variant15/internal/race"
	"lr4variant15/internal/syncbench"
)

// printMoney форматирует сумму, которая хранится целым числом копеек/центов.
// Такой способ хранения денег не создаёт ошибок двоичного округления float.
func printMoney(cents int64) string {
	return fmt.Sprintf("%d.%02d", cents/100, cents%100)
}

func main() {
	// Параметры можно менять при запуске из терминала. Значения по умолчанию
	// позволяют запустить лабораторную без дополнительных аргументов.
	size := flag.Int("size", 100000, "число строк покупок")
	threads := flag.Int("threads", processor.DefaultWorkers(), "число потоков/горутин")
	product := flag.String("product", "Чай", "искомый товар T")
	seed := flag.Int64("seed", 42, "seed генератора данных")
	laps := flag.Int("laps", 100, "кругов на участника гонки")
	bench := flag.Int("bench", 20000, "операций на участника для benchmark")
	flag.Parse()

	// Проверяем параметры до начала работы, чтобы не запускать некорректный тест.
	if *size < 1 || *threads < 1 || *threads > 256 || *laps < 0 || *bench < 1 {
		fmt.Fprintln(os.Stderr, "Ошибка: size и threads должны быть положительными (threads <= 256), laps >= 0, bench > 0")
		os.Exit(2)
	}

	// ---------------- ЗАДАНИЕ 1 ----------------
	// Запускаем участников гонки. Каждый получает случайный печатный ASCII-символ,
	// выполняет заданное число кругов, затем добавляется в список финишировавших.
	fmt.Println("=== Задание 1. Гонка потоков ===")
	finish := race.Run(*threads, *laps)
	fmt.Printf("Участников: %d, кругов: %d\nПорядок финиша: ", *threads, *laps)
	for i, runner := range finish {
		if i > 0 {
			fmt.Print(" -> ")
		}
		fmt.Printf("поток %d ['%c', ASCII %d]", runner.ID, runner.Symbol, runner.Symbol)
	}

	// Выводим измерения для Mutex, Semaphore, Barrier, SpinLock, SpinWait, Monitor.
	fmt.Printf("\n\nЗамеры примитивов (%d операций на поток):\n", *bench)
	for _, row := range syncbench.Benchmark(*threads, *bench) {
		fmt.Printf("  %-12s %9.3f мс; операций/ожиданий: %d\n", row.Name, float64(row.Duration)/float64(time.Millisecond), row.Operations)
	}

	// ---------------- ЗАДАНИЕ 2, ВАРИАНТ 15 ----------------
	// Генерируем набор данных один раз. Последовательная и параллельная версии
	// ниже получают один и тот же массив, чтобы сравнение было честным.
	fmt.Println("\n=== Задание 2. Вариант 15: продажи товара ===")
	data := generator.Generate(*size, *seed)
	fmt.Printf("Строк покупок: %d, искомый товар: %s\n", len(data), *product)

	// Измеряем эталонный вариант, работающий в одном потоке выполнения.
	seqStart := time.Now()
	sequential := processor.Sequential(data, *product)
	seqDuration := time.Since(seqStart)

	// Измеряем параллельный вариант. Он распределяет части массива между горутинами.
	parStart := time.Now()
	parallel := processor.Parallel(data, *product, *threads)
	parDuration := time.Since(parStart)

	// Контроль корректности: все поля результатов двух алгоритмов должны совпасть.
	if !processor.SameResult(sequential, parallel) {
		fmt.Fprintln(os.Stderr, "Ошибка: результаты последовательной и параллельной обработки не совпадают")
		os.Exit(1)
	}

	// Выводим итоги: сколько строк найдено, сколько единиц продано и на какую сумму.
	fmt.Printf("Найдено строк товара: %d\nОбщее количество проданных единиц: %d\nОбщая стоимость проданного товара: %s\n", len(parallel.Matches), parallel.TotalQuantity, printMoney(parallel.TotalRevenueCents))

	// Для компактного вывода на экран показываем не больше первых 20 строк.
	limit := len(parallel.Matches)
	if limit > 20 {
		limit = 20
	}
	fmt.Printf("Номера чеков и стоимость (первые %d строк):\n", limit)
	for _, match := range parallel.Matches[:limit] {
		fmt.Printf("  чек %d: цена/шт. %s, количество %d, стоимость строки %s\n",
			match.ReceiptID, printMoney(match.UnitPriceCents), match.Quantity, printMoney(match.LineTotalCents))
	}
	if len(parallel.Matches) > limit {
		fmt.Printf("  ... (ещё %d строк)\n", len(parallel.Matches)-limit)
	}

	// Ускорение = время одного потока / время нескольких горутин.
	fmt.Printf("Время последовательно: %.3f мс\n", float64(seqDuration)/float64(time.Millisecond))
	fmt.Printf("Время параллельно (%d горутин): %.3f мс\n", *threads, float64(parDuration)/float64(time.Millisecond))
	if parDuration > 0 {
		fmt.Printf("Ускорение T1/Tn: %.3fx\n", float64(seqDuration)/float64(parDuration))
	}
	fmt.Println("Проверка результатов: OK (совпадают)")

	// ---------------- ЗАДАНИЕ 3, ВАРИАНТ 1: АЛГОРИТМ БАНКИРА ----------------
	// Классический пример Дейкстры: 5 процессов и 3 типа ресурсов.
	fmt.Println("\n=== Задание 3. Вариант 1: алгоритм банкира ===")
	bankerState := banker.ExampleState()
	initialSafety, err := banker.CheckSafety(bankerState)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Ошибка алгоритма банкира:", err)
		os.Exit(1)
	}
	if initialSafety.Safe {
		fmt.Println("Исходное состояние: БЕЗОПАСНО")
	} else {
		fmt.Println("Исходное состояние: НЕБЕЗОПАСНО")
	}
	fmt.Print("Безопасная последовательность: ")
	for i, process := range initialSafety.Sequence {
		if i > 0 {
			fmt.Print(" -> ")
		}
		fmt.Printf("P%d", process)
	}
	fmt.Println("\nNeed = Max - Allocation:")
	need, err := banker.Need(bankerState)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	for i, row := range need {
		fmt.Printf("  P%d: %v\n", i, row)
	}

	safeRequestState := banker.ExampleState()
	safeRequest, err := banker.Request(&safeRequestState, 1, []int{1, 0, 2})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("Запрос P1 [1, 0, 2]:", banker.StatusText(safeRequest.Status))
	unsafeRequestState := banker.ExampleState()
	unsafeRequest, err := banker.Request(&unsafeRequestState, 4, []int{3, 3, 0})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("Запрос P4 [3, 3, 0]:", banker.StatusText(unsafeRequest.Status))
	if !initialSafety.Safe || safeRequest.Status != banker.Granted || unsafeRequest.Status != banker.Unsafe {
		fmt.Fprintln(os.Stderr, "Проверка алгоритма банкира не пройдена")
		os.Exit(1)
	}
	fmt.Println("Проверка алгоритма банкира: OK")
}
