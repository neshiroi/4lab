#include "sync_bench.hpp"
#include <algorithm>
#include <atomic>
#include <barrier>
#include <chrono>
#include <condition_variable>
#include <mutex>
#include <random>
#include <semaphore>
#include <thread>


namespace lab {
namespace {
using Clock = std::chrono::steady_clock; // Монотонные часы: подходят для замера длительности.

// Общая функция измерения для примитивов, которые защищают один счётчик.
// Каждый поток выполняет iterations критических операций, а lock_fn
// блокирует общий ресурс, увеличивает счётчик и снимает блокировку.
template<class Fn>
BenchRow measure_locked(const std::string& name, std::size_t thread_count, std::size_t iterations, Fn lock_fn) {
    std::uint64_t counter = 0;
    std::vector<std::thread> workers;
    workers.reserve(thread_count);
    const auto start = Clock::now();

    for (std::size_t t = 0; t < thread_count; ++t) {
        workers.emplace_back([&] {
            for (std::size_t i = 0; i < iterations; ++i) {
                lock_fn(counter);
            }
        });
    }
    for (auto& w : workers) w.join(); // Замер заканчивается после выполнения всех операций.

    const auto elapsed = std::chrono::duration<double, std::milli>(Clock::now() - start).count();
    return {name, elapsed, counter};
}

// Простейший SpinLock на atomic_flag. Поток повторяет попытку захвата,
// пока флаг занят; yield позволяет уступить процессор другим потокам.
class SpinLock {
    std::atomic_flag flag = ATOMIC_FLAG_INIT;
public:
    void lock() {
        while (flag.test_and_set(std::memory_order_acquire)) std::this_thread::yield();
    }
    void unlock() { flag.clear(std::memory_order_release); }
};

// Монитор объединяет взаимное исключение и условную переменную.
// enter/exit ограничивают критическую секцию, wait ожидает условие,
// pulse будит один ожидающий поток, pulse_all — все ожидающие потоки.
class Monitor {
    std::recursive_mutex mutex_;
    std::condition_variable_any condition_;
public:
    void enter() { mutex_.lock(); }
    void exit() { mutex_.unlock(); }
    void wait() { condition_.wait(mutex_); } // Вызывать, удерживая mutex_ (и проверяя условие в цикле).
    void pulse() { condition_.notify_one(); }
    void pulse_all() { condition_.notify_all(); }
};
} // namespace

// Модель гонки: участники одновременно начинают движение, выполняют laps
// кругов с небольшими случайными паузами, а затем записывают порядок финиша.
std::vector<RunnerResult> run_race(std::size_t thread_count, std::size_t laps) {
    thread_count = std::max<std::size_t>(1, thread_count);
    std::mutex finish_mutex; // Защищает общий вектор от одновременной записи.
    std::vector<RunnerResult> finish_order;
    finish_order.reserve(thread_count);
    std::vector<std::thread> runners;
    runners.reserve(thread_count);
    std::atomic<bool> start{false}; // Общий сигнал: false — ждём старта, true — можно бежать.

    for (std::size_t id = 0; id < thread_count; ++id) {
        runners.emplace_back([&, id] {
            // У каждого участника собственный генератор, чтобы получать
            // независимые символы ASCII и длительности небольших пауз.
            std::mt19937 rng(static_cast<unsigned>(std::random_device{}()) + static_cast<unsigned>(id));
            std::uniform_int_distribution<int> symbol_dist(33, 126); // Печатные ASCII: '!' ... '~'.
            std::uniform_int_distribution<int> pause_dist(0, 100);
            const char symbol = static_cast<char>(symbol_dist(rng));

            // Потоки ждут общего сигнала, чтобы старт был практически одновременным.
            while (!start.load(std::memory_order_acquire)) std::this_thread::yield();
            for (std::size_t lap = 0; lap < laps; ++lap) {
                if ((lap % 10) == 0) {
                    std::this_thread::sleep_for(std::chrono::microseconds(pause_dist(rng)));
                }
            }

            // Запись в общий вектор выполняется под mutex — без этого был бы data race.
            std::lock_guard<std::mutex> guard(finish_mutex);
            finish_order.push_back({id + 1, symbol});
        });
    }

    start.store(true, std::memory_order_release); // Разрешаем участникам начать гонку.
    for (auto& runner : runners) runner.join();   // Ждём финиша всех участников.
    return finish_order;
}

// Запускает отдельные измерения для шести механизмов синхронизации.
std::vector<BenchRow> benchmark_primitives(std::size_t thread_count, std::size_t iterations) {
    thread_count = std::max<std::size_t>(1, thread_count);
    iterations = std::max<std::size_t>(1, iterations);
    std::vector<BenchRow> rows;
    rows.reserve(6);

    // 1. Mutex: только один поток одновременно может увеличить общий счётчик.
    std::mutex mutex;
    rows.push_back(measure_locked("Mutex", thread_count, iterations, [&](std::uint64_t& c) {
        std::lock_guard<std::mutex> guard(mutex);
        ++c;
    }));

    // 2. Semaphore с ёмкостью 1 работает как пропуск на одну критическую секцию.
    std::counting_semaphore<1> semaphore(1);
    rows.push_back(measure_locked("Semaphore", thread_count, iterations, [&](std::uint64_t& c) {
        semaphore.acquire();
        ++c;
        semaphore.release();
    }));

    // 3. SpinLock: ожидающий поток активно повторяет попытки захвата блокировки.
    SpinLock spin;
    rows.push_back(measure_locked("SpinLock", thread_count, iterations, [&](std::uint64_t& c) {
        spin.lock();
        ++c;
        spin.unlock();
    }));

    // 4. Monitor: вход и выход из монитора защищают общий счётчик.
    Monitor monitor;
    rows.push_back(measure_locked("Monitor", thread_count, iterations, [&](std::uint64_t& c) {
        monitor.enter();
        ++c;
        monitor.exit();
    }));

    // 5. Barrier: каждый поток ждёт, пока к барьеру придут все участники.
    // Это замер стоимости совместной точки встречи, а не скорости блокировки.
    {
        std::barrier<> sync_point(static_cast<std::ptrdiff_t>(thread_count));
        std::vector<std::thread> workers;
        workers.reserve(thread_count);
        const auto start = Clock::now();
        for (std::size_t t = 0; t < thread_count; ++t) {
            workers.emplace_back([&] {
                for (std::size_t i = 0; i < iterations; ++i) sync_point.arrive_and_wait();
            });
        }
        for (auto& w : workers) w.join();
        const auto ms = std::chrono::duration<double, std::milli>(Clock::now() - start).count();
        rows.push_back({"Barrier", ms, static_cast<std::uint64_t>(thread_count) * iterations});
    }

    // 6. SpinWait: потоки активно проверяют флаг общего старта. Здесь
    // измеряется ожидание сигнала, а не взаимное исключение для общего счётчика.
    {
        std::atomic<std::size_t> ready{0};
        std::atomic<bool> release{false};
        std::vector<std::thread> workers;
        workers.reserve(thread_count);
        const auto start = Clock::now();
        for (std::size_t t = 0; t < thread_count; ++t) {
            workers.emplace_back([&] {
                ready.fetch_add(1, std::memory_order_release); // Сообщаем, что поток готов.
                unsigned spins = 0;
                while (!release.load(std::memory_order_acquire)) {
                    if (++spins % 64 == 0) std::this_thread::yield();
                }
                // Небольшая локальная работа после получения сигнала.
                volatile std::size_t local = 0;
                for (std::size_t i = 0; i < iterations; ++i) local = local + 1;
                (void)local;
            });
        }
        // Главный поток ждёт, когда все рабочие потоки дойдут до точки ожидания.
        while (ready.load(std::memory_order_acquire) != thread_count) std::this_thread::yield();
        release.store(true, std::memory_order_release); // Разбудить ожидающие потоки.
        for (auto& w : workers) w.join();
        const auto ms = std::chrono::duration<double, std::milli>(Clock::now() - start).count();
        rows.push_back({"SpinWait", ms, static_cast<std::uint64_t>(thread_count) * iterations});
    }
    return rows;
}
} // namespace lab
