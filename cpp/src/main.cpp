#include "generator.hpp"
#include "processor.hpp"
#include "sync_bench.hpp"
#include "banker.hpp"
#include <algorithm>
#include <chrono>
#include <cstdlib>
#include <iomanip>
#include <iostream>
#include <stdexcept>
#include <string>
#include <thread>

namespace {
// Все настраиваемые параметры программы собраны в одной структуре.
struct Options {
    std::size_t size = 100000; // Сколько строк покупок сгенерировать.
    std::size_t threads = std::min(8u, std::max(2u, std::thread::hardware_concurrency()));
    std::string product = "Чай"; // Какой товар искать в строках чеков.
    std::uint64_t seed = 42;     // Seed обеспечивает повторяемый набор входных данных.
    std::size_t laps = 100;      // Число кругов в демонстрационной гонке.
    std::size_t bench = 20000;   // Число операций на поток для теста примитивов.
};

void usage() {
    std::cout << "LR4, variant 15 (C++20)\n"
              << "Options: --size N --threads N --product NAME --seed N --laps N --bench N --help\n";
}

// Читает аргументы командной строки и проверяет допустимость значений.
Options parse_args(int argc, char** argv) {
    Options o;
    for (int i = 1; i < argc; ++i) {
        const std::string key = argv[i];
        if (key == "--help") { usage(); std::exit(0); }
        if (i + 1 >= argc) throw std::invalid_argument("Не задано значение для " + key);
        const std::string value = argv[++i];
        if (!value.empty() && value.front() == '-' && key != "--product")
            throw std::invalid_argument("Числовой параметр не может быть отрицательным: " + key);
        if (key == "--size") o.size = std::stoull(value);
        else if (key == "--threads") o.threads = std::stoull(value);
        else if (key == "--product") o.product = value;
        else if (key == "--seed") o.seed = std::stoull(value);
        else if (key == "--laps") o.laps = std::stoull(value);
        else if (key == "--bench") o.bench = std::stoull(value);
        else throw std::invalid_argument("Неизвестный параметр: " + key);
    }
    if (o.threads == 0 || o.threads > 256) throw std::invalid_argument("--threads должен быть от 1 до 256");
    if (o.size == 0) throw std::invalid_argument("--size должен быть больше 0");
    return o;
}

// Переводит целое число копеек в привычный денежный формат 123.45.
// Для хранения денег используется целое число, чтобы не копить ошибки округления.
void print_money(std::int64_t cents) {
    std::cout << cents / 100 << '.' << std::setw(2) << std::setfill('0') << std::llabs(cents % 100) << std::setfill(' ');
}
}

int main(int argc, char** argv) {
    try {
        const auto options = parse_args(argc, argv);

        // ---------------- ЗАДАНИЕ 1 ----------------
        // Сначала показываем гонку и порядок, в котором потоки финишировали.
        std::cout << "=== Задание 1. Гонка потоков ===\n";
        const auto race = lab::run_race(options.threads, options.laps);
        std::cout << "Участников: " << options.threads << ", кругов: " << options.laps << "\nПорядок финиша: ";
        for (std::size_t i = 0; i < race.size(); ++i) {
            if (i) std::cout << " -> ";
            std::cout << "поток " << race[i].id << " ['" << race[i].symbol << "', ASCII " << static_cast<int>(static_cast<unsigned char>(race[i].symbol)) << "]";
        }

        // Затем сравниваем время выполнения шести примитивов синхронизации.
        std::cout << "\n\nЗамеры примитивов (" << options.bench << " операций на поток):\n";
        for (const auto& row : lab::benchmark_primitives(options.threads, options.bench)) {
            std::cout << "  " << std::left << std::setw(12) << row.name << std::right << std::fixed << std::setprecision(3)
                      << row.milliseconds << " мс; операций/ожиданий: " << row.operations << '\n';
        }

        // ---------------- ЗАДАНИЕ 2, ВАРИАНТ 15 ----------------
        // Создаём входной массив один раз. Обе версии алгоритма получают один
        // и тот же массив, поэтому сравнение времени является корректным.
        std::cout << "\n=== Задание 2. Вариант 15: продажи товара ===\n";
        const auto data = lab::generate_data(options.size, options.seed);
        std::cout << "Строк покупок: " << data.size() << ", искомый товар: " << options.product << '\n';

        // Замеряем последовательную обработку.
        const auto seq_start = std::chrono::steady_clock::now();
        const auto sequential = lab::process_sequential(data, options.product);
        const auto seq_ms = std::chrono::duration<double, std::milli>(std::chrono::steady_clock::now() - seq_start).count();

        // Замеряем параллельную обработку того же массива.
        const auto par_start = std::chrono::steady_clock::now();
        const auto parallel = lab::process_parallel(data, options.product, options.threads);
        const auto par_ms = std::chrono::duration<double, std::milli>(std::chrono::steady_clock::now() - par_start).count();

        // Прежде чем показывать результаты, убеждаемся, что алгоритмы дали один ответ.
        if (!lab::same_result(sequential, parallel)) throw std::runtime_error("Результаты последовательной и параллельной обработки не совпадают!");

        // Выводим агрегированные показатели по всем строкам искомого товара.
        std::cout << "Найдено строк товара: " << parallel.matches.size() << '\n'
                  << "Общее количество проданных единиц: " << parallel.total_quantity << '\n'
                  << "Общая стоимость проданного товара: ";
        print_money(parallel.total_revenue_cents);
        std::cout << '\n';

        // Чтобы консольный вывод не был слишком длинным, показываем максимум 20 строк.
        const std::size_t limit = std::min<std::size_t>(parallel.matches.size(), 20);
        std::cout << "Номера чеков и стоимость (первые " << limit << " строк):\n";
        for (std::size_t i = 0; i < limit; ++i) {
            const auto& m = parallel.matches[i];
            std::cout << "  чек " << m.receipt_id << ": цена/шт. "; print_money(m.unit_price_cents);
            std::cout << ", количество " << m.quantity << ", стоимость строки "; print_money(m.line_total_cents); std::cout << '\n';
        }
        if (parallel.matches.size() > limit) std::cout << "  ... (ещё " << parallel.matches.size() - limit << " строк)\n";

        // Ускорение — отношение времени последовательной версии к параллельной.
        std::cout << std::fixed << std::setprecision(3)
                  << "Время последовательно: " << seq_ms << " мс\n"
                  << "Время параллельно (" << options.threads << " потоков): " << par_ms << " мс\n";
        if (par_ms > 0.0) std::cout << "Ускорение T1/Tn: " << seq_ms / par_ms << "x\n";
        std::cout << "Проверка результатов: OK (совпадают)\n";

        // ---------------- ЗАДАНИЕ 3, ВАРИАНТ 1: АЛГОРИТМ БАНКИРА ----------------
        // Классический пример Дейкстры: 5 процессов и 3 типа ресурсов.
        std::cout << "\n=== Задание 3. Вариант 1: алгоритм банкира ===\n";
        auto banker_state = lab::banker::example_state();
        const auto initial_safety = lab::banker::check_safety(banker_state);
        std::cout << "Исходное состояние: " << (initial_safety.safe ? "БЕЗОПАСНО" : "НЕБЕЗОПАСНО") << "\n";
        std::cout << "Безопасная последовательность: ";
        for (std::size_t i = 0; i < initial_safety.sequence.size(); ++i) {
            if (i) std::cout << " -> ";
            std::cout << "P" << initial_safety.sequence[i];
        }
        std::cout << "\nNeed = Max - Allocation:\n";
        const auto need = lab::banker::calculate_need(banker_state);
        for (std::size_t i = 0; i < need.size(); ++i)
            std::cout << "  P" << i << ": [" << need[i][0] << ", " << need[i][1] << ", " << need[i][2] << "]\n";

        auto safe_request_state = lab::banker::example_state();
        const auto safe_request = lab::banker::request_resources(safe_request_state, 1, {1, 0, 2});
        std::cout << "Запрос P1 [1, 0, 2]: " << lab::banker::status_text(safe_request.status) << "\n";
        auto unsafe_request_state = lab::banker::example_state();
        const auto unsafe_request = lab::banker::request_resources(unsafe_request_state, 4, {3, 3, 0});
        std::cout << "Запрос P4 [3, 3, 0]: " << lab::banker::status_text(unsafe_request.status) << "\n";
        if (!initial_safety.safe || safe_request.status != lab::banker::RequestStatus::Granted ||
            unsafe_request.status != lab::banker::RequestStatus::Unsafe)
            throw std::runtime_error("Проверка алгоритма банкира не пройдена");
        std::cout << "Проверка алгоритма банкира: OK\n";
        return 0;
    } catch (const std::exception& ex) {
        // Все ошибки аргументов и выполнения выводятся в одном месте.
        std::cerr << "Ошибка: " << ex.what() << "\n";
        usage();
        return 1;
    }
}
