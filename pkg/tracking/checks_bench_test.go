package tracking

import "testing"

func BenchmarkCheckRerun(b *testing.B) {
	failed, pass := attempts()
	baseline, rerun := observation(failed), observation(pass)
	b.ReportAllocs()
	for b.Loop() {
		history := make(checkFailures)
		history.observe(baseline)
		history.observe(rerun)
	}
}
