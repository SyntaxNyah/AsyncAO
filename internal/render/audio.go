package render

import (
	"context"
	"log"
	"os"
	"sync"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/assets"
	"github.com/SyntaxNyah/AsyncAO/internal/audio"
	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/helper/value"
	"github.com/SyntaxNyah/AsyncAO/internal/media"
	"github.com/SyntaxNyah/AsyncAO/internal/mix"
)

const (
	// effectVoices is how many effects can overlap; one more is dropped.
	effectVoices = 14
	// shoutVoices lets a shout ring out under the next one.
	shoutVoices = 2

	// soundCacheMax bounds the decoded sounds kept.
	soundCacheMax = 64

	// soundWait is how long a sound is worth waiting for while its file is on the way.
	soundWait = 10 * time.Second
	// expireStep is how often the files that did not come in time are given up.
	expireStep = time.Second

	fullVolumePercent = 100
)

// Audio implements courtroom.AudioSink: it fetches and keeps the files, and the channels of the audio package play
// them. Its own goroutine takes in what arrives, so that no sound waits for a frame. Call it from the render thread.
type Audio struct {
	media   *media.Manager
	results *assets.Results
	// wake gets a parked frame loop to look; it runs on any goroutine.
	wake func()

	// mixer is nil when no device opened (headless CI), making every method a no-op.
	mixer *mix.Mixer
	// alerts are the callword and friend pings and the mod sounds, which nothing in a courtroom can cut.
	blips, shouts, effects, alerts *audio.SoundChannel
	music                          *audio.MusicChannel

	// alert and modSounds are built in, for when the user set no file of their own.
	alert     *audio.File
	modSounds map[ModAction]*audio.File

	// blipVol and blipScale are percents; the scale is the speaker's own attenuation (100 = none).
	blipVol, blipScale int

	stop context.CancelFunc
	ctx  context.Context
	done chan struct{} // closed once run has ended, nil if it never began
	// loading counts the goroutines that read a user's file.
	loading sync.WaitGroup

	// mu guards the rest, which the goroutine shares.
	mu         sync.Mutex
	sounds     map[string]*audio.File // loaded, by asset base or local path
	soundOrder []string               // oldest first, for eviction
	coming     map[string]*comingSound
	song       *songRequest // the music asked for and not here yet; only the last one counts

	loops     loopPoints
	swapSnaps map[string]musicSwapSnap
	swapOrder []string // oldest first, for eviction
}

// comingSound is a file on its way.
type comingSound struct {
	file     *audio.File
	deadline time.Time
}

// NewAudio builds the sink on mixer and takes ownership of it; a nil mixer gives a disabled but working sink.
func NewAudio(m *media.Manager, results *assets.Results, mixer *mix.Mixer) *Audio {
	EnableDebugLogCapture()
	a := newAudio(m, results, mixer)
	a.done = make(chan struct{})
	go a.run()
	return a
}

// newAudio builds the sink without its goroutine.
func newAudio(m *media.Manager, results *assets.Results, mixer *mix.Mixer) *Audio {
	a := &Audio{
		media:     m,
		results:   results,
		wake:      func() {},
		blipVol:   fullVolumePercent,
		blipScale: fullVolumePercent,
		sounds:    map[string]*audio.File{},
		coming:    map[string]*comingSound{},
		loops:     newLoopPoints(),
		swapSnaps: map[string]musicSwapSnap{},
	}
	a.ctx, a.stop = context.WithCancel(context.Background())
	if m != nil {
		a.loops.fetch = func(ctx context.Context, url string) ([]byte, error) { return assets.Raw(ctx, m, url) }
		a.wake = results.Wake
	}
	if mixer == nil {
		return a
	}
	a.mixer = mixer
	one := audio.SoundOptions{Voices: 1, ReplacesOldest: true, MaxLate: soundWait}
	a.blips = audio.NewSoundChannel(mixer, one) // one message at a time
	a.shouts = audio.NewSoundChannel(mixer, audio.SoundOptions{Voices: shoutVoices, ReplacesOldest: true, MaxLate: soundWait})
	a.effects = audio.NewSoundChannel(mixer, audio.SoundOptions{Voices: effectVoices, MaxLate: soundWait})
	a.alerts = audio.NewSoundChannel(mixer, one)
	a.music = audio.NewMusicChannel(mixer, a.wake)
	a.alert = builtinSound(builtinAlertWAV())
	a.modSounds = map[ModAction]*audio.File{
		ModBan:  builtinSound(builtinModWAV(ModBan)),
		ModKick: builtinSound(builtinModWAV(ModKick)),
		ModMute: builtinSound(builtinModWAV(ModMute)),
	}
	return a
}

func builtinSound(wav []byte) *audio.File {
	f := audio.NewFile()
	if err := f.Load(wav); err != nil {
		log.Printf("render: built-in sound failed: %v", err)
	}
	return f
}

func (a *Audio) enabled() bool { return a.mixer != nil }

// Close ends the goroutine and every sound, and closes the mixer.
func (a *Audio) Close() {
	a.stop()
	if a.done != nil {
		<-a.done
	}
	a.loading.Wait()
	if !a.enabled() {
		return
	}
	for _, c := range [...]*audio.SoundChannel{a.blips, a.shouts, a.effects, a.alerts} {
		c.Close()
	}
	a.music.Close()
	a.mixer.Close()
	a.mixer = nil
}

// run takes in files and loop points as they arrive.
func (a *Audio) run() {
	defer close(a.done)
	var arrived <-chan assets.AudioAsset
	if a.results != nil {
		arrived = a.results.Audio()
	}
	expire := time.NewTicker(expireStep)
	defer expire.Stop()
	for {
		select {
		case <-a.ctx.Done():
			return
		case asset := <-arrived:
			a.takeIn(asset)
		case result := <-a.loops.results:
			a.takeInLoop(result)
		case now := <-expire.C:
			a.expireSounds(now)
		}
	}
}

func (a *Audio) takeIn(asset assets.AudioAsset) {
	if asset.Stream != nil {
		a.takeInSong(asset.Base, asset.Stream)
		return
	}
	if !a.enabled() {
		return
	}
	a.mu.Lock()
	_, isKept := a.sounds[asset.Base]
	file := audio.NewFile()
	if c, ok := a.coming[asset.Base]; ok {
		file = c.file
	}
	a.mu.Unlock()
	if isKept {
		return
	}
	a.loadSound(asset.Base, file, asset.Data)
	a.wake() // a message may be waiting for it
}

// loadSound decodes data and keeps the sound; what waits for it starts.
func (a *Audio) loadSound(key string, file *audio.File, data []byte) {
	err := file.Load(data)
	a.mu.Lock()
	defer a.mu.Unlock()
	delete(a.coming, key)
	if err != nil {
		log.Printf("render: audio decode %s failed: %v", key, err)
		return
	}
	if _, isKept := a.sounds[key]; !isKept {
		if len(a.soundOrder) >= soundCacheMax {
			delete(a.sounds, a.soundOrder[0]) // one that plays goes on
			a.soundOrder = a.soundOrder[1:]
		}
		a.soundOrder = append(a.soundOrder, key)
	}
	a.sounds[key] = file
}

func (a *Audio) expireSounds(now time.Time) {
	a.mu.Lock()
	defer a.mu.Unlock()
	for base, c := range a.coming {
		if now.After(c.deadline) {
			c.file.Fail()
			delete(a.coming, base)
		}
	}
}

// sound is the file for key, which is on its way when isComing.
func (a *Audio) sound(key string) (file *audio.File, isComing bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if file, ok := a.sounds[key]; ok {
		return file, false
	}
	c, ok := a.coming[key]
	if !ok {
		c = &comingSound{file: audio.NewFile()}
		a.coming[key] = c
	}
	c.deadline = time.Now().Add(soundWait)
	return c.file, true
}

// HasChunk reports whether the sound for base is loaded, the audio analogue of TextureStore.Contains.
func (a *Audio) HasChunk(base string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	_, ok := a.sounds[base]
	return ok
}

func gain(percent int) float32 { return float32(percent) / fullVolumePercent }

// SetVolumes applies music, SFX and blip volumes (0-100), heard at once.
func (a *Audio) SetVolumes(music, sfx, blip int) {
	a.blipVol = blip
	if !a.enabled() {
		return
	}
	a.music.SetGain(gain(music))
	a.shouts.SetGain(gain(sfx))
	a.effects.SetGain(gain(sfx))
	a.applyBlipVolume()
}

func (a *Audio) applyBlipVolume() { a.blips.SetGain(gain(a.blipVol) * gain(a.blipScale)) }

// SetAlertVolume sets the callword and friend ping volume (0-100), so that a muted SFX mix can't silence name pings.
func (a *Audio) SetAlertVolume(percent int) {
	if a.enabled() {
		a.alerts.SetGain(gain(percent))
	}
}

// SetBlipScale sets the speaker's blip attenuation (0-100).
func (a *Audio) SetBlipScale(percent int) {
	a.blipScale = value.Clamp(percent, 0, fullVolumePercent)
	if a.enabled() {
		a.applyBlipVolume()
	}
}

// PlayShout plays a character's shout cry. // AssetType: SFX
func (a *Audio) PlayShout(base string) {
	if base != "" && a.enabled() {
		a.shouts.Play(a.fetched(base))
	}
}

// PlaySFX plays an effect after delay. // AssetType: SFX
func (a *Audio) PlaySFX(base string, delay time.Duration) courtroom.Sound {
	if base == "" || !a.enabled() {
		return courtroom.NopSound{}
	}
	return a.effects.Play(a.fetched(base), delay)
}

// PlayBlips plays base at each of the times, counted from now, in place of the blips before. // AssetType: Blip
func (a *Audio) PlayBlips(base string, at []time.Duration) courtroom.Sound {
	if base == "" || len(at) == 0 || !a.enabled() {
		return courtroom.NopSound{}
	}
	file, _ := a.sound(base) // the courtroom fetches blips itself
	return a.blips.Play(file, at...)
}

// fetched is the sound for base, which it fetches unless it is here.
func (a *Audio) fetched(base string) *audio.File {
	file, isComing := a.sound(base)
	if isComing && a.media != nil {
		a.media.Get(assets.ChainKey(base, assets.AssetTypeSFX), media.Now, 0) // AssetType: SFX
	}
	return file
}

// PlayAlert plays the built-in ping.
func (a *Audio) PlayAlert() {
	if a.enabled() {
		a.alerts.Play(a.alert)
	}
}

// PlayModAction plays the user's file or the built-in sound.
func (a *Audio) PlayModAction(action ModAction, customPath string) {
	if customPath != "" {
		a.PlayFile(customPath)
		return
	}
	if sound := a.modSounds[action]; sound != nil && a.enabled() {
		a.alerts.Play(sound)
	}
}

// PlayFile plays a user's alert sound from a local path, outside the asset pipeline.
func (a *Audio) PlayFile(path string) {
	if path == "" || !a.enabled() {
		return
	}
	file, isComing := a.sound(path)
	a.alerts.Play(file)
	if !isComing {
		return
	}
	a.loading.Add(1)
	go func() {
		defer a.loading.Done()
		data, err := os.ReadFile(path)
		if err != nil {
			log.Printf("render: alert sound %s failed: %v", path, err)
			return
		}
		a.loadSound(path, file, data)
	}()
}
