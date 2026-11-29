package response

import (
	"math/rand/v2"
	"slices"
	"testing"
)

func TestFFTPlanMatchesUncachedTransform(t *testing.T) {
	const seed, stream = 12, 34
	const transformsPerPlan = 2
	random := rand.New(rand.NewPCG(seed, stream))
	for _, period := range []int{minPeriod, broadbandPeriod, bassPeriod, maxPeriod} {
		plan := newFFTPlan(period, true)
		for range transformsPerPlan {
			for i := range plan.scratch {
				plan.scratch[i] = complex(random.Float64(), random.Float64())
			}
			expected := slices.Clone(plan.scratch)
			fft(expected)
			plan.transform()
			if !slices.Equal(plan.scratch, expected) {
				t.Fatalf("reused FFT plan differs from the uncached transform at period %d", period)
			}
		}
	}
}
