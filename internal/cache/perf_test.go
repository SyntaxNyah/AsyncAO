package cache

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

const (
	perfDiskBlobBytes = 256 << 10
	perfDiskFileMode  = 0o600
	perfDiskDirMode   = 0o755
)

func BenchmarkKey(b *testing.B) {
	const url = "https://assets.example.com/characters/phoenix/(a)normal.webp"
	b.ReportAllocs()
	var sink string
	for i := 0; i < b.N; i++ {
		sink = Key(url)
	}
	if len(sink) != hashHexLen {
		b.Fatalf("key length = %d", len(sink))
	}
}

func BenchmarkDiskGet(b *testing.B) {
	disk, err := NewDiskCache(b.TempDir(), 0)
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(disk.Close)
	const url = "https://assets.example.com/characters/phoenix/(a)normal.webp"
	path := disk.Path(url)
	if err := os.MkdirAll(filepath.Dir(path), perfDiskDirMode); err != nil {
		b.Fatal(err)
	}
	payload := bytes.Repeat([]byte("sprite-bytes-"), perfDiskBlobBytes/len("sprite-bytes-"))
	if err := os.WriteFile(path, payload, perfDiskFileMode); err != nil {
		b.Fatal(err)
	}

	b.ReportAllocs()
	b.ResetTimer()
	var sink []byte
	for i := 0; i < b.N; i++ {
		data, ok := disk.Get(url)
		if !ok {
			b.Fatal("disk blob missed")
		}
		sink = data
	}
	if len(sink) != len(payload) {
		b.Fatalf("read %d bytes, want %d", len(sink), len(payload))
	}
}
