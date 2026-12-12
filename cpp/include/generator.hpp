#pragma once
#include "model.hpp"
#include <cstddef>
#include <cstdint>
#include <vector>

namespace lab {
// Создаёт size тестовых строк покупок. seed задаёт начальное состояние
// генератора, поэтому одинаковые size и seed дают одинаковый массив.
std::vector<PurchaseLine> generate_data(std::size_t size, std::uint64_t seed);
}
