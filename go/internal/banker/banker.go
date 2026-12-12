// Package banker implements Dijkstra's Banker's algorithm for deadlock avoidance.
package banker

import "fmt"

type State struct {
	Available  []int
	Maximum    [][]int
	Allocation [][]int
}
type SafetyResult struct {
	Safe       bool
	Sequence   []int
	Unfinished []int
}
type RequestStatus int

const (
	Granted RequestStatus = iota
	Wait
	ExceedsNeed
	Unsafe
)

type RequestResult struct {
	Status RequestStatus
	Safety SafetyResult
}

func ExampleState() State {
	return State{
		Available:  []int{3, 3, 2},
		Maximum:    [][]int{{7, 5, 3}, {3, 2, 2}, {9, 0, 2}, {2, 2, 2}, {4, 3, 3}},
		Allocation: [][]int{{0, 1, 0}, {2, 0, 0}, {3, 0, 2}, {2, 1, 1}, {0, 0, 2}},
	}
}
func validate(s State) error {
	if len(s.Maximum) == 0 || len(s.Available) == 0 || len(s.Maximum) != len(s.Allocation) {
		return fmt.Errorf("invalid banker matrix dimensions")
	}
	m := len(s.Available)
	for i := range s.Maximum {
		if len(s.Maximum[i]) != m || len(s.Allocation[i]) != m {
			return fmt.Errorf("resource dimensions do not match")
		}
		for j := 0; j < m; j++ {
			if s.Available[j] < 0 || s.Allocation[i][j] < 0 || s.Maximum[i][j] < s.Allocation[i][j] {
				return fmt.Errorf("negative resource or Allocation exceeds Max")
			}
		}
	}
	return nil
}
func Need(s State) ([][]int, error) {
	if err := validate(s); err != nil {
		return nil, err
	}
	need := make([][]int, len(s.Maximum))
	for i := range need {
		need[i] = make([]int, len(s.Available))
		for j := range need[i] {
			need[i][j] = s.Maximum[i][j] - s.Allocation[i][j]
		}
	}
	return need, nil
}
func CheckSafety(s State) (SafetyResult, error) {
	need, err := Need(s)
	if err != nil {
		return SafetyResult{}, err
	}
	work := append([]int(nil), s.Available...)
	finish := make([]bool, len(s.Maximum))
	result := SafetyResult{}
	progress := true
	for progress {
		progress = false
		for i := range finish {
			if finish[i] {
				continue
			}
			canFinish := true
			for j := range work {
				if need[i][j] > work[j] {
					canFinish = false
					break
				}
			}
			if !canFinish {
				continue
			}
			for j := range work {
				work[j] += s.Allocation[i][j]
			}
			finish[i] = true
			result.Sequence = append(result.Sequence, i)
			progress = true
		}
	}
	for i, done := range finish {
		if !done {
			result.Unfinished = append(result.Unfinished, i)
		}
	}
	result.Safe = len(result.Unfinished) == 0
	return result, nil
}
func Request(s *State, process int, req []int) (RequestResult, error) {
	if err := validate(*s); err != nil {
		return RequestResult{}, err
	}
	if process < 0 || process >= len(s.Maximum) || len(req) != len(s.Available) {
		return RequestResult{}, fmt.Errorf("invalid process or request dimensions")
	}
	need, _ := Need(*s)
	for j, amount := range req {
		if amount < 0 {
			return RequestResult{}, fmt.Errorf("request cannot be negative")
		}
		if amount > need[process][j] {
			return RequestResult{Status: ExceedsNeed}, nil
		}
		if amount > s.Available[j] {
			return RequestResult{Status: Wait}, nil
		}
	}
	for j, amount := range req {
		s.Available[j] -= amount
		s.Allocation[process][j] += amount
	}
	safety, err := CheckSafety(*s)
	if err != nil {
		return RequestResult{}, err
	}
	if safety.Safe {
		return RequestResult{Status: Granted, Safety: safety}, nil
	}
	for j, amount := range req {
		s.Available[j] += amount
		s.Allocation[process][j] -= amount
	}
	return RequestResult{Status: Unsafe, Safety: safety}, nil
}
func StatusText(s RequestStatus) string {
	switch s {
	case Granted:
		return "выдан: состояние безопасно"
	case Wait:
		return "ожидание: недостаточно свободных ресурсов"
	case ExceedsNeed:
		return "отклонён: запрос превышает Need процесса"
	case Unsafe:
		return "отклонён: после выдачи состояние небезопасно (выполнен откат)"
	default:
		return "неизвестный статус"
	}
}
