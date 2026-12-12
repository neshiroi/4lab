#include "generator.hpp"
#include <array>

namespace lab {
namespace {
// SplitMix64 — простой детерминированный генератор псевдослучайных чисел.
// Такая же последовательность операций есть в Go-версии проекта: это нужно,
// чтобы при одинаковом seed оба языка формировали один и тот же набор покупок.
class SplitMix64 {
    std::uint64_t state_;
public:
    explicit SplitMix64(std::uint64_t seed) : state_(seed) {}

    // Возвращает следующее 64-битное псевдослучайное значение.
    std::uint64_t next() {
        std::uint64_t z = (state_ += 0x9E3779B97F4A7C15ULL);
        z = (z ^ (z >> 30)) * 0xBF58476D1CE4E5B9ULL;
        z = (z ^ (z >> 27)) * 0x94D049BB133111EBULL;
        return z ^ (z >> 31);
    }
};
}

// Генерирует записи с детерминированными номерами чеков и случайными полями.
std::vector<PurchaseLine> generate_data(std::size_t size, std::uint64_t seed) {
    static const std::array<std::string, 6> products = {"Чай", "Кофе", "Молоко", "Хлеб", "Сок", "Шоколад"};
    SplitMix64 rng(seed);
    std::vector<PurchaseLine> data;
    data.reserve(size); // Резервируем память заранее, чтобы уменьшить перевыделения.

    for (std::size_t i = 0; i < size; ++i) {
        // В каждом чеке по три строки: номер чека одинаков для i/3.
        // Цена хранится целым числом в копейках, чтобы избежать ошибок double.
        data.push_back(PurchaseLine{
            100000ULL + static_cast<std::uint64_t>(i / 3),
            products[rng.next() % products.size()],
            50 + static_cast<std::int64_t>(rng.next() % 149951ULL),
            1 + static_cast<int>(rng.next() % 8ULL),
            static_cast<std::uint64_t>(i)
        });
    }
    return data;
}
} // namespace lab
