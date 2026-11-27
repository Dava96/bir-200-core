package noisesuppressor

import "testing"

func TestParameterLimits(t *testing.T) {
	b, err := Decode([]string{"FF", "1E"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.Value(Threshold); err == nil {
		t.Fatal("accepted unknown threshold")
	}
	for _, p := range []Parameter{Threshold, Release} {
		for _, value := range []int{0, 1, 100} {
			if err := b.Set(p, value); err != nil {
				t.Fatal(err)
			}
			if got, err := b.Value(p); err != nil || got != value {
				t.Fatalf("parameter %d: got %d, %v; want %d", p, got, err, value)
			}
		}
		for _, value := range []int{-1, 101} {
			if err := b.Set(p, value); err == nil {
				t.Fatalf("accepted %d", value)
			}
		}
		if got, err := b.Value(p); err != nil || got != 100 {
			t.Fatal("rejected edit changed setting", got, err)
		}
	}
}
