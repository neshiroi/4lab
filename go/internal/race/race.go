// Package race содержит модель гонки нескольких конкурирующих горутин.
package race

import (
	"math/rand"
	"sync"
	"time"
)

// Runner описывает финишировавшего участника гонки.
type Runner struct {
	ID     int
	Symbol rune // Печатный символ ASCII, назначенный участнику.
}

// Run запускает threadCount участников. Канал start удерживает горутины
// до общего старта, WaitGroup ждёт их завершения, Mutex защищает общий список.
func Run(threadCount, laps int) []Runner {
	if threadCount < 1 {
		threadCount = 1
	}
	var finishMu sync.Mutex
	finishOrder := make([]Runner, 0, threadCount)
	start := make(chan struct{}) // Закрытие канала одновременно разблокирует всех ожидающих.
	var wg sync.WaitGroup
	wg.Add(threadCount)

	for id := 1; id <= threadCount; id++ {
		go func(id int) {
			defer wg.Done()
			// У каждой горутины свой генератор, поэтому символ и паузы независимы.
			rng := rand.New(rand.NewSource(time.Now().UnixNano() + int64(id)*7919))
			symbol := rune(rng.Intn(94) + 33) // Диапазон печатных символов: '!' .. '~'.
			<-start                           // Ждём общего сигнала старта.

			for lap := 0; lap < laps; lap++ {
				if lap%10 == 0 {
					time.Sleep(time.Duration(rng.Intn(101)) * time.Microsecond)
				}
			}

			// Несколько горутин не должны одновременно менять один срез.
			finishMu.Lock()
			finishOrder = append(finishOrder, Runner{ID: id, Symbol: symbol})
			finishMu.Unlock()
		}(id)
	}

	close(start) // Разблокируем всех участников — начинается гонка.
	wg.Wait()    // Главная функция ждёт, пока финишируют все участники.
	return finishOrder
}
