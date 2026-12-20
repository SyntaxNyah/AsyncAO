package logbrowser

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	benchLogLines    = 10000
	benchLogLineText = "ordinary transcript text with several words"
)

func benchLogFixture(b *testing.B) (root, server, session string) {
	b.Helper()
	root = b.TempDir()
	server = "server"
	session = "2026-06-29_08-00-00.log"
	if err := os.MkdirAll(filepath.Join(root, server), 0o755); err != nil {
		b.Fatal(err)
	}
	var body strings.Builder
	for i := 0; i < benchLogLines; i++ {
		fmt.Fprintf(&body, "[2026-06-29 08:00:00] Phoenix: %s %d\n", benchLogLineText, i)
	}
	if err := os.WriteFile(filepath.Join(root, server, session), []byte(body.String()), 0o644); err != nil {
		b.Fatal(err)
	}
	return root, server, session
}

func BenchmarkLoad10kLines(b *testing.B) {
	root, server, session := benchLogFixture(b)
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		result := Load(root, server, session)
		if len(result.Lines) != benchLogLines {
			b.Fatalf("lines = %d", len(result.Lines))
		}
	}
}

func BenchmarkFilterLines10k(b *testing.B) {
	root, server, session := benchLogFixture(b)
	lines := Load(root, server, session).Lines
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		_ = FilterLines(lines, "Phoenix", false, "")
	}
}
