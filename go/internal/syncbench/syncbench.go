// Package syncbench содержит демонстрационные реализации примитивов
// синхронизации и измеряет время их работы на небольшой искусственной нагрузке.
package syncbench

import (
	"runtime"
	"sync"
	"sync/atomic"
	"time"
)

// Row — результат одного измерения: название механизма, длительность и счётчик.
type Row struct {
	Name       string
	Duration   time.Duration
	Operations uint64
}

// spinLock — простая блокировка на атомарном флаге (busy waiting).
type spinLock struct{ flag atomic.Bool }

// Lock постоянно пробует поменять флаг false на true.
// Если ресурс занят, Gosched уступает время выполнения другой горутине.
func (s *spinLock) Lock() {
	for !s.flag.CompareAndSwap(false, true) {
		runtime.Gosched()
	}
}

// Unlock освобождает блокировку.
func (s *spinLock) Unlock() { s.flag.Store(false) }

// monitor демонстрирует монитор: mutex защищает состояние, Cond позволяет
// ожидать событие и уведомлять ожидающие горутины.
type monitor struct {
	mu   sync.Mutex
	cond *sync.Cond
}

// newMonitor создаёт монитор и связывает условную переменную с его mutex.
func newMonitor() *monitor {
	m := &monitor{}
	m.cond = sync.NewCond(&m.mu)
	return m
}

// Enter/Exit обозначают вход в критическую секцию и выход из неё.
func (m *monitor) Enter() { m.mu.Lock() }
func (m *monitor) Exit()  { m.mu.Unlock() }

// Wait вызывается при уже захваченном mutex: Cond временно отпускает mutex,
// усыпляет горутину, а перед возвратом снова захватывает mutex.
func (m *monitor) Wait() { m.cond.Wait() }

// Pulse будит одну ожидающую горутину; PulseAll — все ожидающие.
func (m *monitor) Pulse()    { m.cond.Signal() }
func (m *monitor) PulseAll() { m.cond.Broadcast() }

// measureLocked запускает workers горутин. Каждая workers раз выполняет lock,
// внутри которого увеличивается единый счётчик. Возвращает длительность теста.
func measureLocked(name string, workers, iterations int, lock func(*uint64)) Row {
	var counter uint64
	var wg sync.WaitGroup
	start := time.Now()
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func() {
			defer wg.Done()
			for j := 0; j < iterations; j++ {
				lock(&counter)
			}
		}()
	}
	wg.Wait()
	return Row{Name: name, Duration: time.Since(start), Operations: counter}
}

// CyclicBarrier — многоразовый барьер. Горутины ждут друг друга в каждой
// итерации; generation позволяет отличить текущий проход от предыдущего.
type CyclicBarrier struct {
	mu         sync.Mutex
	cond       *sync.Cond
	parties    int    // Сколько участников должны прийти к барьеру.
	arrived    int    // Сколько участников уже пришли в текущем проходе.
	generation uint64 // Номер прохода через барьер.
}

// NewCyclicBarrier создаёт барьер для parties участников.
func NewCyclicBarrier(parties int) *CyclicBarrier {
	b := &CyclicBarrier{parties: parties}
	b.cond = sync.NewCond(&b.mu)
	return b
}

// Wait увеличивает число пришедших участников. Последний пришедший
// начинает новое поколение и будит остальных. Остальные ждут изменения номера.
func (b *CyclicBarrier) Wait() {
	b.mu.Lock()
	generation := b.generation
	b.arrived++
	if b.arrived == b.parties {
		b.arrived = 0
		b.generation++
		b.cond.Broadcast()
		b.mu.Unlock()
		return
	}
	for generation == b.generation {
		b.cond.Wait()
	}
	b.mu.Unlock()
}

// Benchmark выполняет шесть замеров. Для Mutex, Semaphore, SpinLock и Monitor
// измеряется защита общего счётчика. Barrier и SpinWait имеют другую задачу,
// поэтому их показатели нельзя напрямую трактовать как рейтинг блокировок.
func Benchmark(workers, iterations int) []Row {
	if workers < 1 {
		workers = 1
	}
	if iterations < 1 {
		iterations = 1
	}
	rows := make([]Row, 0, 6)

	// 1. Mutex — стандартная блокировка взаимного исключения Go.
	var mu sync.Mutex
	rows = append(rows, measureLocked("Mutex", workers, iterations, func(c *uint64) {
		mu.Lock()
		*c++ // Доступ к общему счётчику только под mutex.
		mu.Unlock()
	}))

	// 2. Semaphore — буферизированный канал ёмкости 1. Токен в канале
	// означает, что критическую секцию сейчас может занять один участник.
	semaphore := make(chan struct{}, 1)
	semaphore <- struct{}{}
	rows = append(rows, measureLocked("Semaphore", workers, iterations, func(c *uint64) {
		<-semaphore
		*c++
		semaphore <- struct{}{}
	}))

	// 3. SpinLock — собственная атомарная блокировка с активными попытками захвата.
	var spin spinLock
	rows = append(rows, measureLocked("SpinLock", workers, iterations, func(c *uint64) {
		spin.Lock()
		*c++
		spin.Unlock()
	}))

	// 4. Monitor — вход в монитор блокирует mutex, выход снимает блокировку.
	mon := newMonitor()
	rows = append(rows, measureLocked("Monitor", workers, iterations, func(c *uint64) {
		mon.Enter()
		*c++
		mon.Exit()
	}))

	// 5. Barrier — каждый участник ждёт остальных на каждой итерации.
	// Здесь измеряется стоимость синхронной точки встречи (rendezvous),
	// а не производительность защиты общего счётчика от параллельной записи.
	{
		barrier := NewCyclicBarrier(workers)
		var wg sync.WaitGroup
		start := time.Now()
		wg.Add(workers)
		for i := 0; i < workers; i++ {
			go func() {
				defer wg.Done()
				for j := 0; j < iterations; j++ {
					barrier.Wait()
				}
			}()
		}
		wg.Wait()
		rows = append(rows, Row{Name: "Barrier", Duration: time.Since(start), Operations: uint64(workers) * uint64(iterations)})
	}

	// 6. SpinWait — горутины активно ждут, пока главный поток установит release.
	// Это измерение ожидания сигнала, а не взаимного исключения.
	{
		var ready atomic.Int32 // Сколько горутин уже дошли до ожидания.
		var release atomic.Bool
		var wg sync.WaitGroup
		start := time.Now()
		wg.Add(workers)
		for i := 0; i < workers; i++ {
			go func() {
				defer wg.Done()
				ready.Add(1)
				spins := 0
				for !release.Load() {
					spins++
					if spins%64 == 0 {
						runtime.Gosched() // Периодически уступаем процессор.
					}
				}
				var local uint64 // Локальная работа после получения сигнала.
				for j := 0; j < iterations; j++ {
					local++
				}
				_ = local
			}()
		}
		for ready.Load() != int32(workers) {
			runtime.Gosched() // Главный поток ждёт готовности всех участников.
		}
		release.Store(true) // Отпускаем всех ожидающих.
		wg.Wait()
		rows = append(rows, Row{Name: "SpinWait", Duration: time.Since(start), Operations: uint64(workers) * uint64(iterations)})
	}
	return rows
}
