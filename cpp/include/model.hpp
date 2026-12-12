#pragma once
#include <cstdint>
#include <string>
#include <vector>

namespace lab {

// Одна строка покупки в чеке. Один чек может содержать несколько таких строк.
struct PurchaseLine {
    std::uint64_t receipt_id{};       // Номер чека.
    std::string product;              // Название товара.
    std::int64_t unit_price_cents{};  // Цена одной единицы в копейках/центах.
    int quantity{};                   // Количество единиц товара в этой строке.
    std::uint64_t line_no{};          // Порядковый номер строки во входном массиве.
};

// Одна найденная строка, соответствующая искомому товару.
struct Match {
    std::uint64_t receipt_id{};
    std::int64_t unit_price_cents{};
    int quantity{};
    std::int64_t line_total_cents{};  // Цена за единицу * количество.
    std::uint64_t line_no{};
};

// Итог обработки: совпавшие строки и агрегированные показатели по ним.
struct ProcessResult {
    std::uint64_t total_quantity{};       // Сколько единиц товара продано всего.
    std::int64_t total_revenue_cents{};  // Общая стоимость найденных строк.
    std::vector<Match> matches;           // Детализация по каждому совпадению.
};
} // namespace lab
