package banker

import "testing"

func TestExampleSafeSequence(t *testing.T) {
	s := ExampleState()
	r, err := CheckSafety(s)
	if err != nil {
		t.Fatal(err)
	}
	if !r.Safe {
		t.Fatalf("expected safe state, unfinished=%v", r.Unfinished)
	}
	want := []int{1, 3, 4, 0, 2}
	if len(r.Sequence) != len(want) {
		t.Fatalf("sequence=%v", r.Sequence)
	}
	for i := range want {
		if r.Sequence[i] != want[i] {
			t.Fatalf("sequence=%v, want=%v", r.Sequence, want)
		}
	}
}
func TestSafeRequestGranted(t *testing.T) {
	s := ExampleState()
	r, err := Request(&s, 1, []int{1, 0, 2})
	if err != nil {
		t.Fatal(err)
	}
	if r.Status != Granted {
		t.Fatalf("status=%v", r.Status)
	}
}
func TestUnsafeRequestRolledBack(t *testing.T) {
	s := ExampleState()
	before := ExampleState()
	r, err := Request(&s, 4, []int{3, 3, 0})
	if err != nil {
		t.Fatal(err)
	}
	if r.Status != Unsafe {
		t.Fatalf("status=%v", r.Status)
	}
	for j := range s.Available {
		if s.Available[j] != before.Available[j] {
			t.Fatal("available was not rolled back")
		}
	}
	for i := range s.Allocation {
		for j := range s.Allocation[i] {
			if s.Allocation[i][j] != before.Allocation[i][j] {
				t.Fatal("allocation was not rolled back")
			}
		}
	}
}
