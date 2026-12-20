package main

import (
	"errors"
	"fmt"
	"time"
)

const (
	direct3D11RendererName = "direct3d11"
	presentWaitTimeout     = 50 * time.Millisecond
	fallbackEnterNumerator = 4
	fallbackEnterDivisor   = 5
	fallbackExitNumerator  = 3
	fallbackExitDivisor    = 5
	fallbackHold           = 2 * time.Second
)

type presentationMode uint8

const (
	presentationCurrent presentationMode = iota
	presentationVBlank
	presentationVSync
)

type presentationConfig struct {
	d3d11          bool
	vsyncRequested bool
	vsyncActive    bool
	fullscreen     bool
	refresh        time.Duration
	setVSync       func(bool) (bool, error)
	waitVBlank     func(time.Duration) (bool, error)
}

// presentation chooses the actual presentation mode and owns the workload fallback's hysteresis.
type presentation struct {
	setVSync          func(bool) (bool, error)
	waitVBlank        func(time.Duration) (bool, error)
	refresh           time.Duration
	d3d11             bool
	vsyncRequested    bool
	vsyncAvailable    bool
	vsync             bool
	fullscreen        bool
	mode              presentationMode
	fallback          bool
	fallbackUntil     time.Time
	vblankUnavailable bool
}

func newPresentation(cfg presentationConfig) (*presentation, error) {
	p := &presentation{
		setVSync:       cfg.setVSync,
		waitVBlank:     cfg.waitVBlank,
		refresh:        cfg.refresh,
		d3d11:          cfg.d3d11,
		vsyncRequested: cfg.vsyncRequested,
		vsyncAvailable: cfg.vsyncRequested && cfg.vsyncActive,
		vsync:          cfg.vsyncActive,
		fullscreen:     cfg.fullscreen,
		mode:           presentationCurrent,
	}
	if !p.automatic() {
		return p, nil
	}
	if p.fullscreen {
		return p, p.useVSync()
	}
	return p, p.useVBlank()
}

func (p *presentation) automatic() bool {
	return p.d3d11 && p.vsyncRequested && p.vsyncAvailable
}

func (p *presentation) useVSync() error {
	p.mode = presentationCurrent // Never leave vblank active while fullscreen or fallback may need vsync.
	active, err := p.setVSync(true)
	p.vsync = active
	if err != nil {
		p.vsyncAvailable = false
		return err
	}
	if !active {
		p.vsyncAvailable = false
		return errors.New("vsync unavailable")
	}
	p.mode = presentationVSync
	return nil
}

func (p *presentation) useVBlank() error {
	p.mode = presentationCurrent
	active, err := p.setVSync(false)
	p.vsync = active
	if err != nil {
		p.vsyncAvailable = false
		return err
	}
	if active {
		p.vsyncAvailable = false
		return errors.New("could not disable vsync for the vblank wait")
	}
	p.mode = presentationVBlank
	return nil
}

func (p *presentation) apply(mode presentationMode) error {
	switch mode {
	case presentationVBlank:
		return p.useVBlank()
	case presentationVSync:
		return p.useVSync()
	default:
		return nil
	}
}

// Update applies the workload fallback and reports one count only when a new fallback reaches vsync Present.
func (p *presentation) Update(workP99 time.Duration, now time.Time) (bool, error) {
	if !p.automatic() || p.fullscreen {
		return false, nil
	}
	wasFallback := p.fallback
	previousMode := p.mode
	p.observeWork(workP99, now)
	desired := presentationVBlank
	if p.fallback || p.vblankUnavailable {
		desired = presentationVSync
	}
	if desired == p.mode {
		return false, nil
	}
	err := p.apply(desired)
	started := !wasFallback && p.fallback && previousMode != presentationVSync && p.mode == presentationVSync
	return started, err
}

func (p *presentation) observeWork(workP99 time.Duration, now time.Time) {
	if workP99 <= 0 || p.refresh <= 0 {
		return
	}
	if workP99*fallbackEnterDivisor >= p.refresh*fallbackEnterNumerator {
		p.fallback = true
		p.fallbackUntil = now.Add(fallbackHold)
		return
	}
	if p.fallback && !now.Before(p.fallbackUntil) && workP99*fallbackExitDivisor <= p.refresh*fallbackExitNumerator {
		p.fallback = false
		p.fallbackUntil = time.Time{}
	}
}

// SetFullscreen applies the window event's mode immediately; fullscreen never uses the vblank path.
func (p *presentation) SetFullscreen(fullscreen bool) error {
	if p.fullscreen == fullscreen {
		return nil
	}
	p.fullscreen = fullscreen
	p.fallback = false
	p.fallbackUntil = time.Time{}
	if !p.automatic() {
		return nil
	}
	if fullscreen || p.vblankUnavailable {
		return p.useVSync()
	}
	return p.useVBlank()
}

// Wait paces an active vblank frame and permanently falls back to vsync if the output wait is unavailable.
func (p *presentation) Wait(active bool) error {
	if !active || p.mode != presentationVBlank {
		return nil
	}
	available, err := p.waitVBlank(presentWaitTimeout)
	if available {
		return err
	}
	p.vblankUnavailable = true
	if syncErr := p.useVSync(); syncErr != nil {
		return fmt.Errorf("vblank unavailable; vsync fallback failed: %w", syncErr)
	}
	if err != nil {
		return fmt.Errorf("vblank unavailable; using vsync: %w", err)
	}
	return errors.New("vblank unavailable; using vsync")
}

func (p *presentation) needsWorkP99() bool { return p.automatic() && !p.fullscreen }
func (p *presentation) presentPaced() bool { return p.vsync || p.mode == presentationVBlank }
func (p *presentation) vsyncActive() bool  { return p.vsync }
func (p *presentation) vblankActive() bool { return p.mode == presentationVBlank }
