package sdl

import (
	"testing"
	"unsafe"
)

const (
	statsTextureSize    = 4
	statsUpdateW        = 2
	statsUpdateH        = 2
	statsBytesPerPixel  = 4
	statsTextureCount   = 2
	statsUpdateCount    = 1
	statsTargetSwitches = 2
)

func TestTextureStats(t *testing.T) {
	ren := newSoftwareRenderer(t)
	before := ren.TextureStats
	tex, err := ren.CreateTexture(uint32(PIXELFORMAT_ABGR8888), TEXTUREACCESS_STATIC, statsTextureSize, statsTextureSize)
	if err != nil {
		t.Fatalf("CreateTexture: %v", err)
	}
	pixels := make([]byte, statsUpdateW*statsUpdateH*statsBytesPerPixel)
	rect := Rect{W: statsUpdateW, H: statsUpdateH}
	if err := tex.Update(&rect, unsafe.Pointer(&pixels[0]), statsUpdateW*statsBytesPerPixel); err != nil {
		t.Fatalf("Update: %v", err)
	}
	target, err := ren.CreateTexture(uint32(PIXELFORMAT_ABGR8888), TEXTUREACCESS_TARGET, statsTextureSize, statsTextureSize)
	if err != nil {
		t.Fatalf("CreateTexture target: %v", err)
	}
	if err := ren.SetRenderTarget(target); err != nil {
		t.Fatalf("SetRenderTarget target: %v", err)
	}
	if err := ren.SetRenderTarget(nil); err != nil {
		t.Fatalf("SetRenderTarget window: %v", err)
	}
	if err := tex.Destroy(); err != nil {
		t.Fatalf("Destroy texture: %v", err)
	}
	if err := target.Destroy(); err != nil {
		t.Fatalf("Destroy target: %v", err)
	}
	got := TextureStats{
		Created:        ren.TextureStats.Created - before.Created,
		Destroyed:      ren.TextureStats.Destroyed - before.Destroyed,
		Updated:        ren.TextureStats.Updated - before.Updated,
		UploadedBytes:  ren.TextureStats.UploadedBytes - before.UploadedBytes,
		TargetSwitches: ren.TextureStats.TargetSwitches - before.TargetSwitches,
	}
	want := TextureStats{
		Created: statsTextureCount, Destroyed: statsTextureCount, Updated: statsUpdateCount,
		UploadedBytes: statsUpdateW * statsUpdateH * statsBytesPerPixel, TargetSwitches: statsTargetSwitches,
	}
	if got != want {
		t.Fatalf("TextureStats = %+v, want %+v", got, want)
	}
}
