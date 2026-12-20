package theme

import (
	"runtime"
	"testing"
)

// BenchmarkLoadDefaultPackage parses the embedded package afresh on every iteration, as a cold process does.
func BenchmarkLoadDefaultPackage(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		pkg, err := LoadDefaultPackage()
		if err != nil {
			b.Fatal(err)
		}
		runtime.KeepAlive(pkg)
	}
}
