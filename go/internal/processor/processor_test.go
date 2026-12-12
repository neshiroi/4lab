package processor

import (
	"testing"

	"lr4variant15/internal/generator"
)

// Тест гарантирует, что параллельный алгоритм даёт тот же ответ,
// что и последовательный, при разном числе рабочих горутин.
func TestParallelMatchesSequential(t *testing.T) {
	data := generator.Generate(50000, 42)
	want := Sequential(data, "Чай")
	for _, workers := range []int{1, 2, 4, 8} {
		got := Parallel(data, "Чай", workers)
		if !SameResult(want, got) {
			t.Fatalf("результаты различаются при workers=%d", workers)
		}
	}
}
