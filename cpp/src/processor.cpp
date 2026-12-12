#include "processor.hpp"
#include <algorithm>
#include <thread>

namespace lab {
namespace {
// Проверяет одну запись. Если товар совпал с искомым, обновляет итоги
// и добавляет подробную информацию о строке в локальный результат.
void add_if_match(ProcessResult& result, const PurchaseLine& line, const std::string& target) {
    if (line.product != target) return; // Эта строка относится к другому товару.

    result.total_quantity += static_cast<std::uint64_t>(line.quantity);
    result.total_revenue_cents += line.unit_price_cents * line.quantity;
    result.matches.push_back(Match{line.receipt_id, line.unit_price_cents, line.quantity,
                                   line.unit_price_cents * line.quantity, line.line_no});
}

// Сортировка нужна для стабильного и одинакового порядка вывода:
// сначала по номеру чека, затем по исходному номеру строки.
void sort_matches(ProcessResult& result) {
    std::sort(result.matches.begin(), result.matches.end(), [](const Match& a, const Match& b) {
        if (a.receipt_id != b.receipt_id) return a.receipt_id < b.receipt_id;
        return a.line_no < b.line_no;
    });
}
} // namespace

// Эталонный однопоточный алгоритм: последовательно проверяем каждую запись.
ProcessResult process_sequential(const std::vector<PurchaseLine>& data, const std::string& target) {
    ProcessResult result;
    for (const auto& line : data) {
        add_if_match(result, line, target);
    }
    sort_matches(result);
    return result;
}

// Параллельный алгоритм. Каждый поток получает собственный диапазон массива
// и собственную структуру ProcessResult. Поэтому потоки не изменяют один
// общий счётчик или vector и не конфликтуют друг с другом при записи.
ProcessResult process_parallel(const std::vector<PurchaseLine>& data, const std::string& target, std::size_t thread_count) {
    if (data.empty()) return {}; // Для пустого массива создавать потоки незачем.

    // Нельзя создать ноль потоков или больше потоков, чем элементов данных.
    thread_count = std::max<std::size_t>(1, std::min(thread_count, data.size()));
    std::vector<ProcessResult> local(thread_count); // Отдельный результат на каждый поток.
    std::vector<std::thread> workers;
    workers.reserve(thread_count);

    for (std::size_t t = 0; t < thread_count; ++t) {
        // Границы частей вычисляются так, чтобы покрыть весь массив без
        // пересечений и пропусков, даже если размер не делится на число потоков.
        const std::size_t begin = data.size() * t / thread_count;
        const std::size_t end = data.size() * (t + 1) / thread_count;
        workers.emplace_back([&, t, begin, end] {
            for (std::size_t i = begin; i < end; ++i) {
                add_if_match(local[t], data[i], target);
            }
        });
    }

    // join дожидается завершения всех рабочих потоков перед объединением данных.
    for (auto& worker : workers) worker.join();

    // Складываем частичные суммы и объединяем списки найденных строк.
    ProcessResult result;
    for (auto& part : local) {
        result.total_quantity += part.total_quantity;
        result.total_revenue_cents += part.total_revenue_cents;
        result.matches.insert(result.matches.end(), part.matches.begin(), part.matches.end());
    }
    sort_matches(result);
    return result;
}

// Контрольная проверка: последовательная и параллельная версии должны
// вернуть идентичное содержимое. Это позволяет обнаружить ошибки распараллеливания.
bool same_result(const ProcessResult& a, const ProcessResult& b) {
    if (a.total_quantity != b.total_quantity || a.total_revenue_cents != b.total_revenue_cents || a.matches.size() != b.matches.size()) return false;
    for (std::size_t i = 0; i < a.matches.size(); ++i) {
        const auto& x = a.matches[i];
        const auto& y = b.matches[i];
        if (x.receipt_id != y.receipt_id || x.unit_price_cents != y.unit_price_cents ||
            x.quantity != y.quantity || x.line_total_cents != y.line_total_cents || x.line_no != y.line_no) return false;
    }
    return true;
}
} // namespace lab
