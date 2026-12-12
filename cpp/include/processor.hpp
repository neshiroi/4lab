#pragma once
#include "model.hpp"
#include <cstddef>
#include <string>
#include <vector>

namespace lab {
// Последовательно просматривает весь массив одним потоком выполнения.
ProcessResult process_sequential(const std::vector<PurchaseLine>& data, const std::string& target);

// Делит массив на thread_count непересекающихся частей, обрабатывает их
// отдельными потоками, затем объединяет частичные результаты.
ProcessResult process_parallel(const std::vector<PurchaseLine>& data, const std::string& target, std::size_t thread_count);

// Сравнивает не только сумму и количество, но и все найденные строки.
bool same_result(const ProcessResult& a, const ProcessResult& b);
}
