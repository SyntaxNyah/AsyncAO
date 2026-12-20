package main

import (
	"errors"
	"testing"
	"time"
)

const presentTestRefresh = 10 * time.Millisecond

type fakePresentationNative struct {
	vsync         bool
	waitAvailable bool
	setErr        error
	setCalls      []bool
	waitCalls     int
	waitTimeout   time.Duration
}

func (f *fakePresentationNative) setVSync(enabled bool) (bool, error) {
	f.setCalls = append(f.setCalls, enabled)
	if f.setErr != nil {
		return f.vsync, f.setErr
	}
	f.vsync = enabled
	return f.vsync, nil
}

func (f *fakePresentationNative) waitVBlank(timeout time.Duration) (bool, error) {
	f.waitCalls++
	f.waitTimeout = timeout
	return f.waitAvailable, nil
}

func newFakePresentation(t *testing.T, d3d11, requested, initialVSync, fullscreen bool) (*presentation, *fakePresentationNative) {
	t.Helper()
	native := &fakePresentationNative{vsync: initialVSync, waitAvailable: true}
	p, err := newPresentation(presentationConfig{
		d3d11:          d3d11,
		vsyncRequested: requested,
		vsyncActive:    initialVSync,
		fullscreen:     fullscreen,
		refresh:        presentTestRefresh,
		setVSync:       native.setVSync,
		waitVBlank:     native.waitVBlank,
	})
	if err != nil {
		t.Fatal(err)
	}
	return p, native
}

func TestPresentationWindowedWaitsForVBlank(t *testing.T) {
	p, native := newFakePresentation(t, true, true, true, false)
	if !p.vblankActive() || p.vsyncActive() || native.vsync {
		t.Fatal("windowed D3D11 did not disable vsync for the vblank path")
	}
	if err := p.Wait(true); err != nil {
		t.Fatal(err)
	}
	if native.waitCalls != 1 || native.waitTimeout != presentWaitTimeout {
		t.Fatalf("wait calls = %d, timeout = %s; want 1, %s", native.waitCalls, native.waitTimeout, presentWaitTimeout)
	}
	if err := p.Wait(false); err != nil {
		t.Fatal(err)
	}
	if native.waitCalls != 1 {
		t.Fatal("an inactive frame waited for vblank")
	}
}

func TestPresentationFullscreenUsesVSync(t *testing.T) {
	p, native := newFakePresentation(t, true, true, true, false)
	if err := p.SetFullscreen(true); err != nil {
		t.Fatal(err)
	}
	if !p.vsyncActive() || p.vblankActive() || !native.vsync {
		t.Fatal("fullscreen did not restore vsync")
	}
	if err := p.Wait(true); err != nil {
		t.Fatal(err)
	}
	if native.waitCalls != 0 {
		t.Fatal("fullscreen waited for vblank")
	}
	if err := p.SetFullscreen(false); err != nil {
		t.Fatal(err)
	}
	if !p.vblankActive() || p.vsyncActive() {
		t.Fatal("leaving fullscreen did not restore the windowed vblank path")
	}

	initial, initialNative := newFakePresentation(t, true, true, true, true)
	if !initial.vsyncActive() || initial.vblankActive() {
		t.Fatal("starting fullscreen did not keep vsync")
	}
	if err := initial.Wait(true); err != nil {
		t.Fatal(err)
	}
	if initialNative.waitCalls != 0 {
		t.Fatal("starting fullscreen waited for vblank")
	}
}

func TestPresentationFallbackHysteresis(t *testing.T) {
	p, native := newFakePresentation(t, true, true, true, false)
	now := time.Now()
	high := presentTestRefresh * fallbackEnterNumerator / fallbackEnterDivisor
	low := presentTestRefresh * fallbackExitNumerator / fallbackExitDivisor
	middle := low + time.Millisecond

	started, err := p.Update(high, now)
	if err != nil {
		t.Fatal(err)
	}
	if !started || !p.fallback || !p.vsyncActive() || p.vblankActive() {
		t.Fatal("high work p99 did not start one vsync fallback")
	}
	started, err = p.Update(high, now)
	if err != nil {
		t.Fatal(err)
	}
	if started {
		t.Fatal("a continuing fallback was counted twice")
	}

	beforeHoldEnds := now.Add(fallbackHold - time.Nanosecond)
	if _, err := p.Update(low, beforeHoldEnds); err != nil {
		t.Fatal(err)
	}
	if !p.fallback || !p.vsyncActive() {
		t.Fatal("low work p99 ended the fallback before the hold elapsed")
	}
	holdEnds := now.Add(fallbackHold)
	if _, err := p.Update(middle, holdEnds); err != nil {
		t.Fatal(err)
	}
	if !p.fallback || !p.vsyncActive() {
		t.Fatal("work between the exit and enter thresholds ended the fallback")
	}
	if _, err := p.Update(low, holdEnds); err != nil {
		t.Fatal(err)
	}
	if p.fallback || !p.vblankActive() || native.vsync {
		t.Fatal("low work p99 after the hold did not restore vblank waiting")
	}
	started, err = p.Update(high, holdEnds)
	if err != nil {
		t.Fatal(err)
	}
	if !started || !p.fallback {
		t.Fatal("high work did not start a new fallback after recovery")
	}
}

func TestPresentationKeepsCurrentPathWithoutAutomaticVSync(t *testing.T) {
	tests := []struct {
		name         string
		d3d11        bool
		requested    bool
		initialVSync bool
		wantPaced    bool
	}{
		{"other renderer", false, true, true, true},
		{"vsync unavailable", true, true, false, false},
		{"vsync disabled", true, false, false, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			p, native := newFakePresentation(t, tc.d3d11, tc.requested, tc.initialVSync, false)
			started, err := p.Update(presentTestRefresh, time.Now())
			if err != nil {
				t.Fatal(err)
			}
			if started {
				t.Fatal("the current path started an automatic fallback")
			}
			if err := p.Wait(true); err != nil {
				t.Fatal(err)
			}
			if native.waitCalls != 0 || len(native.setCalls) != 0 {
				t.Fatal("the current path called the automatic presentation natives")
			}
			if p.presentPaced() != tc.wantPaced {
				t.Fatalf("present paced = %t, want %t", p.presentPaced(), tc.wantPaced)
			}
		})
	}
}

func TestPresentationVBlankUnavailableUsesVSync(t *testing.T) {
	p, native := newFakePresentation(t, true, true, true, false)
	native.waitAvailable = false
	if err := p.Wait(true); err == nil {
		t.Fatal("an unavailable vblank wait was not reported")
	}
	if !p.vsyncActive() || p.vblankActive() || !native.vsync {
		t.Fatal("unavailable vblank did not fall back to vsync")
	}
	if err := p.Wait(true); err != nil {
		t.Fatal(err)
	}
	if native.waitCalls != 1 {
		t.Fatal("the unavailable vblank path was retried every frame")
	}
}

func TestPresentationNativeFailureKeepsCurrentPath(t *testing.T) {
	p, native := newFakePresentation(t, true, true, true, false)
	native.setErr = errors.New("set vsync failed")
	if err := p.SetFullscreen(true); err == nil {
		t.Fatal("the native failure was not reported")
	}
	if p.automatic() || p.vblankActive() {
		t.Fatal("a native failure left automatic presentation enabled")
	}
	callsAfterFailure := len(native.setCalls)
	if err := p.SetFullscreen(false); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Update(presentTestRefresh, time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := p.Wait(true); err != nil {
		t.Fatal(err)
	}
	if len(native.setCalls) != callsAfterFailure || native.waitCalls != 0 {
		t.Fatal("the current path retried automatic presentation after a native failure")
	}
}
