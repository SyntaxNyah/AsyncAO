// Package mix binds SDL3_mixer. SDL documents every call here as safe from any thread, except that a device's Mixer
// opens and closes on the main thread (hard rule 1).
package mix

/*
#cgo pkg-config: sdl3-mixer
#include <SDL3_mixer/SDL_mixer.h>

static bool asyncaoPlay(MIX_Track *track, Sint64 fadeInMs) {
	SDL_PropertiesID props = SDL_CreateProperties();
	if (props == 0) {
		return false;
	}
	SDL_SetNumberProperty(props, MIX_PROP_PLAY_FADE_IN_MILLISECONDS_NUMBER, fadeInMs);
	bool ok = MIX_PlayTrack(track, props);
	SDL_DestroyProperties(props);
	return ok;
}
*/
import "C"

import (
	"errors"
	"unsafe"

	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
)

// Mixer mixes tracks into one output.
type Mixer C.MIX_Mixer

// Track plays one Stream at a time.
type Track C.MIX_Track

func failed() error {
	if err := sdl.GetError(); err != nil {
		return err
	}
	return errors.New("mix: call failed without an error message")
}

// OpenDevice opens the default playback device, mixing at freq Hz.
func OpenDevice(freq, channels int) (*Mixer, error) {
	if !C.MIX_Init() {
		return nil, failed()
	}
	spec := C.SDL_AudioSpec{format: C.SDL_AUDIO_F32, channels: C.int(channels), freq: C.int(freq)}
	m := C.MIX_CreateMixerDevice(C.SDL_AUDIO_DEVICE_DEFAULT_PLAYBACK, &spec)
	if m == nil {
		err := failed()
		C.MIX_Quit()
		return nil, err
	}
	return (*Mixer)(m), nil
}

// NewHeadless creates a mixer with no device, whose output is pulled with Generate as float32 samples.
func NewHeadless(freq, channels int) (*Mixer, error) {
	if !C.MIX_Init() {
		return nil, failed()
	}
	spec := C.SDL_AudioSpec{format: C.SDL_AUDIO_F32, channels: C.int(channels), freq: C.int(freq)}
	m := C.MIX_CreateMixer(&spec)
	if m == nil {
		err := failed()
		C.MIX_Quit()
		return nil, err
	}
	return (*Mixer)(m), nil
}

func (m *Mixer) c() *C.MIX_Mixer { return (*C.MIX_Mixer)(m) }

// Close stops every track, closes the device and frees the tracks.
func (m *Mixer) Close() {
	C.MIX_DestroyMixer(m.c())
	C.MIX_Quit()
}

// Generate mixes len(out) samples of a headless mixer's output into out.
func (m *Mixer) Generate(out []float32) error {
	if len(out) == 0 {
		return nil
	}
	bytes := len(out) * int(unsafe.Sizeof(out[0]))
	if C.MIX_Generate(m.c(), unsafe.Pointer(&out[0]), C.int(bytes)) < 0 {
		return failed()
	}
	return nil
}

// NewTrack creates a track on the mixer.
func (m *Mixer) NewTrack() (*Track, error) {
	t := C.MIX_CreateTrack(m.c())
	if t == nil {
		return nil, failed()
	}
	return (*Track)(t), nil
}

func (t *Track) c() *C.MIX_Track { return (*C.MIX_Track)(t) }

// Destroy frees the track.
func (t *Track) Destroy() { C.MIX_DestroyTrack(t.c()) }

// PlayStream starts a track whose input is a Stream, fading in over fadeInMs when > 0.
func (t *Track) PlayStream(fadeInMs int) error {
	if !C.asyncaoPlay(t.c(), C.Sint64(fadeInMs)) {
		return failed()
	}
	return nil
}

// Stop stops the track, fading out over fadeOutMs first when > 0.
func (t *Track) Stop(fadeOutMs int) {
	C.MIX_StopTrack(t.c(), C.MIX_TrackMSToFrames(t.c(), C.Sint64(fadeOutMs)))
}

// Playing reports whether the track is producing sound (not stopped or ended).
func (t *Track) Playing() bool { return bool(C.MIX_TrackPlaying(t.c())) }

// SetGain sets the track's volume: 0 silent, 1 unchanged.
func (t *Track) SetGain(gain float32) { C.MIX_SetTrackGain(t.c(), C.float(gain)) }
