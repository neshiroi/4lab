#include "banker.hpp"
#include <algorithm>
#include <stdexcept>

namespace lab::banker {
namespace {
void validate(const State& s) {
    if (s.maximum.empty() || s.available.empty() || s.maximum.size() != s.allocation.size())
        throw std::invalid_argument("Некорректные размеры матриц банкира");
    const auto m = s.available.size();
    for (std::size_t i = 0; i < s.maximum.size(); ++i) {
        if (s.maximum[i].size() != m || s.allocation[i].size() != m)
            throw std::invalid_argument("Число типов ресурсов в матрицах не совпадает");
        for (std::size_t j = 0; j < m; ++j) {
            if (s.available[j] < 0 || s.allocation[i][j] < 0 || s.maximum[i][j] < s.allocation[i][j])
                throw std::invalid_argument("Отрицательный ресурс или Allocation больше Max");
        }
    }
}
}

State example_state() {
    return {{3, 3, 2},
            {{7, 5, 3}, {3, 2, 2}, {9, 0, 2}, {2, 2, 2}, {4, 3, 3}},
            {{0, 1, 0}, {2, 0, 0}, {3, 0, 2}, {2, 1, 1}, {0, 0, 2}}};
}

Matrix calculate_need(const State& s) {
    validate(s);
    Matrix need = s.maximum;
    for (std::size_t i = 0; i < need.size(); ++i)
        for (std::size_t j = 0; j < need[i].size(); ++j)
            need[i][j] -= s.allocation[i][j];
    return need;
}

SafetyResult check_safety(const State& s) {
    const auto need = calculate_need(s);
    Vector work = s.available;
    std::vector<bool> finish(s.maximum.size(), false);
    SafetyResult result;
    bool progress = true;
    while (progress) {
        progress = false;
        for (std::size_t i = 0; i < finish.size(); ++i) {
            if (finish[i]) continue;
            bool can_finish = true;
            for (std::size_t j = 0; j < work.size(); ++j)
                if (need[i][j] > work[j]) { can_finish = false; break; }
            if (!can_finish) continue;
            for (std::size_t j = 0; j < work.size(); ++j) work[j] += s.allocation[i][j];
            finish[i] = true;
            result.sequence.push_back(i);
            progress = true;
        }
    }
    for (std::size_t i = 0; i < finish.size(); ++i)
        if (!finish[i]) result.unfinished.push_back(i);
    result.safe = result.unfinished.empty();
    return result;
}

RequestResult request_resources(State& s, std::size_t p, const Vector& req) {
    validate(s);
    if (p >= s.maximum.size() || req.size() != s.available.size())
        throw std::invalid_argument("Неверный процесс или размер вектора запроса");
    const auto need = calculate_need(s);
    for (std::size_t j = 0; j < req.size(); ++j) {
        if (req[j] < 0) throw std::invalid_argument("Запрос не может быть отрицательным");
        if (req[j] > need[p][j]) return {RequestStatus::ExceedsNeed, {}};
        if (req[j] > s.available[j]) return {RequestStatus::Wait, {}};
    }
    for (std::size_t j = 0; j < req.size(); ++j) {
        s.available[j] -= req[j];
        s.allocation[p][j] += req[j];
    }
    auto safety = check_safety(s);
    if (safety.safe) return {RequestStatus::Granted, safety};
    for (std::size_t j = 0; j < req.size(); ++j) {
        s.available[j] += req[j];
        s.allocation[p][j] -= req[j];
    }
    return {RequestStatus::Unsafe, safety};
}

std::string status_text(RequestStatus s) {
    switch (s) {
        case RequestStatus::Granted: return "выдан: состояние безопасно";
        case RequestStatus::Wait: return "ожидание: недостаточно свободных ресурсов";
        case RequestStatus::ExceedsNeed: return "отклонён: запрос превышает Need процесса";
        case RequestStatus::Unsafe: return "отклонён: после выдачи состояние небезопасно (выполнен откат)";
    }
    return "неизвестный статус";
}
} // namespace lab::banker
