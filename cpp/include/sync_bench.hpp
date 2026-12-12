#pragma once
#include <cstddef>
#include <cstdint>
#include <string>
#include <vector>

namespace lab {
// Одна строка отчёта по измерению примитива синхронизации.
struct BenchRow { std::string name; double milliseconds{}; std::uint64_t operations{}; };
// Данные участника и его случайный печатный ASCII-символ.
struct RunnerResult { std::size_t id{}; char symbol{}; };

// Запускает гонку thread_count участников; каждый выполняет laps кругов.
std::vector<RunnerResult> run_race(std::size_t thread_count, std::size_t laps);

// Измеряет шесть примитивов/механизмов синхронизации на заданной нагрузке.
std::vector<BenchRow> benchmark_primitives(std::size_t thread_count, std::size_t iterations);
}
