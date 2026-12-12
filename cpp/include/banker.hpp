#pragma once
#include <cstddef>
#include <string>
#include <vector>

namespace lab::banker {
using Vector = std::vector<int>;
using Matrix = std::vector<Vector>;

struct State {
    Vector available;
    Matrix maximum;
    Matrix allocation;
};

struct SafetyResult {
    bool safe = false;
    std::vector<std::size_t> sequence;
    std::vector<std::size_t> unfinished;
};

enum class RequestStatus { Granted, Wait, ExceedsNeed, Unsafe };
struct RequestResult {
    RequestStatus status;
    SafetyResult safety;
};

State example_state();
Matrix calculate_need(const State& state);
SafetyResult check_safety(const State& state);
RequestResult request_resources(State& state, std::size_t process, const Vector& request);
std::string status_text(RequestStatus status);
} // namespace lab::banker
