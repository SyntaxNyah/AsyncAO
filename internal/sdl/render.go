package sdl

/*
#ifdef _WIN32
#define COBJMACROS
#include <d3d11.h>
#include <dxgi1_2.h>
#endif
#include <SDL3/SDL.h>

// SDL_FlushRenderer hands the queued draws to Direct3D but does not flush Direct3D itself.
static void asyncaoSubmit(SDL_Renderer *renderer) {
	SDL_FlushRenderer(renderer);
#ifdef _WIN32
	ID3D11Device *device = SDL_GetPointerProperty(SDL_GetRendererProperties(renderer),
		SDL_PROP_RENDERER_D3D11_DEVICE_POINTER, NULL);
	if (device) {
		ID3D11DeviceContext *context = NULL;
		ID3D11Device_GetImmediateContext(device, &context);
		ID3D11DeviceContext_Flush(context);
		ID3D11DeviceContext_Release(context);
	}
#endif
}

static SDL_Renderer *asyncaoCreateRenderer(SDL_Window *window, bool software) {
	return SDL_CreateRenderer(window, software ? SDL_SOFTWARE_RENDERER : NULL);
}

// Keep one frame in D3D11's flip-model queue so Present returns at the vblank that paces the next frame.
static bool asyncaoSetMaximumFrameLatency(SDL_Renderer *renderer, unsigned int latency) {
#ifdef _WIN32
	static const GUID asyncaoDXGIDevice1 = {
		0x77db970f, 0x6276, 0x48ba, { 0xba, 0x28, 0x07, 0x01, 0x43, 0xb4, 0x39, 0x2c }
	};
	IDXGISwapChain1 *swapChain = SDL_GetPointerProperty(SDL_GetRendererProperties(renderer),
		SDL_PROP_RENDERER_D3D11_SWAPCHAIN_POINTER, NULL);
	if (!swapChain) {
		return true; // Another renderer has no DXGI queue to limit.
	}
	IDXGIDevice1 *device = NULL;
	HRESULT hr = IDXGISwapChain1_GetDevice(swapChain, &asyncaoDXGIDevice1, (void **)&device);
	if (FAILED(hr)) {
		return false;
	}
	hr = IDXGIDevice1_SetMaximumFrameLatency(device, latency);
	IDXGIDevice1_Release(device);
	return SUCCEEDED(hr);
#else
	(void)renderer;
	(void)latency;
	return true;
#endif
}

// SDL scales a viewport by the render scale in force, so a set viewport is rescaled to keep its origin in pixels.
static bool asyncaoSetScale(SDL_Renderer *renderer, float x, float y) {
	SDL_Rect vp;
	float ox, oy;
	bool keep = SDL_RenderViewportSet(renderer) && SDL_GetRenderViewport(renderer, &vp) &&
		SDL_GetRenderScale(renderer, &ox, &oy);
	if (!SDL_SetRenderScale(renderer, x, y)) {
		return false;
	}
	if (!keep || (ox == x && oy == y)) {
		return true;
	}
	SDL_Rect scaled = {
		(int)SDL_roundf(vp.x * ox / x), (int)SDL_roundf(vp.y * oy / y),
		(int)SDL_floorf(vp.w * ox / x), (int)SDL_floorf(vp.h * oy / y),
	};
	return SDL_SetRenderViewport(renderer, &scaled);
}

static bool asyncaoIsSoftware(SDL_Renderer *renderer) {
	const char *name = SDL_GetRendererName(renderer);
	return name && SDL_strcmp(name, SDL_SOFTWARE_RENDERER) == 0;
}

// SDL's software renderer run-length encodes a static texture, and a blend from row y of one walks every row above
// it: a label low in a 2048-row atlas cost 2.2 ms against 2.5 us from a streaming texture. Static there means
// streaming.
static SDL_Texture *asyncaoCreateTexture(SDL_Renderer *renderer, SDL_PixelFormat format, SDL_TextureAccess access,
	int w, int h) {
	if (access == SDL_TEXTUREACCESS_STATIC && asyncaoIsSoftware(renderer)) {
		access = SDL_TEXTUREACCESS_STREAMING;
	}
	return SDL_CreateTexture(renderer, format, access, w, h);
}

// SDL_CreateTextureFromSurface always makes a static texture, so the software renderer builds a streaming one and
// carries over what that call would: the pixels, blend mode, colour and alpha mods.
static SDL_Texture *asyncaoCreateTextureFromSurface(SDL_Renderer *renderer, SDL_Surface *surface) {
	if (!asyncaoIsSoftware(renderer)) {
		return SDL_CreateTextureFromSurface(renderer, surface);
	}
	SDL_Surface *src = surface;
	if (surface->format != SDL_PIXELFORMAT_ARGB8888) {
		src = SDL_ConvertSurface(surface, SDL_PIXELFORMAT_ARGB8888);
		if (!src) {
			return NULL;
		}
	}
	SDL_Texture *texture = SDL_CreateTexture(renderer, SDL_PIXELFORMAT_ARGB8888, SDL_TEXTUREACCESS_STREAMING,
		surface->w, surface->h);
	if (texture) {
		SDL_BlendMode blend;
		Uint8 r, g, b, a;
		bool ok = SDL_UpdateTexture(texture, NULL, src->pixels, src->pitch) &&
			SDL_GetSurfaceBlendMode(surface, &blend) && SDL_SetTextureBlendMode(texture, blend) &&
			SDL_GetSurfaceColorMod(surface, &r, &g, &b) && SDL_SetTextureColorMod(texture, r, g, b) &&
			SDL_GetSurfaceAlphaMod(surface, &a) && SDL_SetTextureAlphaMod(texture, a);
		if (!ok) {
			SDL_DestroyTexture(texture);
			texture = NULL;
		}
	}
	if (src != surface) {
		SDL_DestroySurface(src);
	}
	return texture;
}

#define ASYNCAO_TEXTURE_VERSION "asyncao.version"

// Bumps the texture's content version after a successful update, so a copy made from the old pixels can tell.
static bool asyncaoUpdateTexture(SDL_Texture *texture, const SDL_Rect *rect, const void *pixels, int pitch) {
	if (!SDL_UpdateTexture(texture, rect, pixels, pitch)) {
		return false;
	}
	SDL_PropertiesID props = SDL_GetTextureProperties(texture);
	SDL_SetNumberProperty(props, ASYNCAO_TEXTURE_VERSION, SDL_GetNumberProperty(props, ASYNCAO_TEXTURE_VERSION, 0) + 1);
	return true;
}

static void asyncaoTextureState(SDL_Texture *texture, int *w, int *h, Uint8 *r, Uint8 *g, Uint8 *b, Uint8 *a,
	int *blend, int *scale, int *access, Uint32 *id, Sint64 *version) {
	SDL_PropertiesID props = SDL_GetTextureProperties(texture);
	SDL_BlendMode bm = SDL_BLENDMODE_NONE;
	SDL_ScaleMode sm = SDL_SCALEMODE_LINEAR;
	*w = (int)SDL_GetNumberProperty(props, SDL_PROP_TEXTURE_WIDTH_NUMBER, 0);
	*h = (int)SDL_GetNumberProperty(props, SDL_PROP_TEXTURE_HEIGHT_NUMBER, 0);
	SDL_GetTextureColorMod(texture, r, g, b);
	SDL_GetTextureAlphaMod(texture, a);
	SDL_GetTextureBlendMode(texture, &bm);
	SDL_GetTextureScaleMode(texture, &sm);
	*blend = (int)bm;
	*scale = (int)sm;
	*access = (int)SDL_GetNumberProperty(props, SDL_PROP_TEXTURE_ACCESS_NUMBER, -1);
	*id = props;
	*version = SDL_GetNumberProperty(props, ASYNCAO_TEXTURE_VERSION, 0);
}

static const SDL_PixelFormat *asyncaoTextureFormats(SDL_Renderer *renderer) {
	return (const SDL_PixelFormat *)SDL_GetPointerProperty(SDL_GetRendererProperties(renderer),
		SDL_PROP_RENDERER_TEXTURE_FORMATS_POINTER, NULL);
}

// Each target keeps its own draw and clip state. Read it after a target switch so the cache never carries state over
// from the target that was just left.
static bool asyncaoRendererState(SDL_Renderer *renderer, Uint8 *r, Uint8 *g, Uint8 *b, Uint8 *a, int *blend,
	SDL_Rect *clip, int *clipOn) {
	SDL_BlendMode bm;
	if (!SDL_GetRenderDrawColor(renderer, r, g, b, a) || !SDL_GetRenderDrawBlendMode(renderer, &bm) ||
		!SDL_GetRenderClipRect(renderer, clip)) {
		return false;
	}
	*blend = (int)bm;
	*clipOn = SDL_RenderClipEnabled(renderer) ? 1 : 0;
	return true;
}
*/
import "C"

import "unsafe"

// TextureStats counts texture work since renderer creation. It is render-thread-only, like the renderer itself.
type TextureStats struct {
	Created        uint64
	Destroyed      uint64
	Updated        uint64
	UploadedBytes  uint64
	TargetSwitches uint64
}

// Renderer draws into one window. Its cached state is render-thread-only.
type Renderer struct {
	raw *C.SDL_Renderer

	calls        uint64
	TextureStats TextureStats
	drawColor    Color
	drawBlend    BlendMode
	clip         Rect
	clipOn       bool
	target       *Texture
	// vblankResult stays non-nil after a timeout until the one outstanding native wait delivers its result.
	vblankResult chan error
}

// Texture is a GPU image owned by one renderer. Its state changes through this binding, so the cached copy is
// authoritative and lets draw paths avoid a cgo round trip for every modifier read.
type Texture struct {
	raw   *C.SDL_Texture
	owner *Renderer
	state TextureState
}

// BlendMode is how a draw combines with the target.
type BlendMode uint32

// Blend modes in use.
const (
	BLENDMODE_NONE  = C.SDL_BLENDMODE_NONE
	BLENDMODE_BLEND = C.SDL_BLENDMODE_BLEND
	BLENDMODE_ADD   = C.SDL_BLENDMODE_ADD
	BLENDMODE_MOD   = C.SDL_BLENDMODE_MOD
)

// RendererFlip mirrors a texture copy.
type RendererFlip uint32

// Flip directions.
const (
	FLIP_NONE       RendererFlip = C.SDL_FLIP_NONE
	FLIP_HORIZONTAL              = C.SDL_FLIP_HORIZONTAL
	FLIP_VERTICAL                = C.SDL_FLIP_VERTICAL
)

// ScaleMode is the filter a texture is sampled with.
type ScaleMode uint32

// Texture filters.
const (
	ScaleModeNearest ScaleMode = C.SDL_SCALEMODE_NEAREST
	ScaleModeLinear            = C.SDL_SCALEMODE_LINEAR
)

// Texture access modes.
const (
	TEXTUREACCESS_STATIC    = C.SDL_TEXTUREACCESS_STATIC
	TEXTUREACCESS_STREAMING = C.SDL_TEXTUREACCESS_STREAMING
	TEXTUREACCESS_TARGET    = C.SDL_TEXTUREACCESS_TARGET
)

// Renderer creation flags. SDL3 has none of its own: software picks SDL's
// software renderer, and vsync is switched on after creation.
const (
	RENDERER_SOFTWARE = 1 << iota
	RENDERER_ACCELERATED
	RENDERER_PRESENTVSYNC
)

// RendererInfo describes a renderer.
type RendererInfo struct {
	Name           string
	TextureFormats []uint32
}

// CreateRenderer creates a renderer for window. index is ignored (SDL3 picks by
// name); flags are the RENDERER_* constants.
func CreateRenderer(window *Window, _ int, flags uint32) (*Renderer, error) {
	return newRenderer(C.asyncaoCreateRenderer(window.c(), flags&RENDERER_SOFTWARE != 0), flags)
}

// SoftwareRendererName is the name SDL gives its CPU renderer.
const SoftwareRendererName = C.SDL_SOFTWARE_RENDERER

// newRenderer wraps a freshly created renderer and applies the flags SDL3 sets
// after creation.
func newRenderer(raw *C.SDL_Renderer, flags uint32) (*Renderer, error) {
	if raw == nil {
		return nil, errorOr(false)
	}
	if flags&RENDERER_PRESENTVSYNC != 0 {
		C.SDL_SetRenderVSync(raw, 1)
	}
	r := &Renderer{raw: raw}
	if err := r.readState(); err != nil {
		C.SDL_DestroyRenderer(raw)
		return nil, err
	}
	r.calls = 0 // creation and its initial state read are not frame work.
	return r, nil
}

func (r *Renderer) c() *C.SDL_Renderer {
	if r == nil {
		return nil
	}
	return r.raw
}

// Calls returns the number of SDL calls made through this renderer and its textures since creation. Repeated state
// sets served by the cache do not count. It is render-thread-only, like the renderer itself.
func (r *Renderer) Calls() uint64 {
	if r == nil {
		return 0
	}
	return r.calls
}

func (r *Renderer) readState() error {
	var blend, clipOn C.int
	r.calls++
	if !C.asyncaoRendererState(r.c(), (*C.Uint8)(&r.drawColor.R), (*C.Uint8)(&r.drawColor.G),
		(*C.Uint8)(&r.drawColor.B), (*C.Uint8)(&r.drawColor.A), &blend, r.clip.c(), &clipOn) {
		return errorOr(false)
	}
	r.drawBlend = BlendMode(blend)
	r.clipOn = clipOn != 0
	if !r.clipOn {
		r.clip = Rect{}
	}
	return nil
}

// Destroy frees the renderer and every texture it owns.
func (r *Renderer) Destroy() error {
	if r == nil {
		return nil
	}
	r.calls++
	C.SDL_DestroyRenderer(r.c())
	r.raw = nil
	r.target = nil
	return nil
}

// Submit sends the renderer's pending work to the graphics card without showing a frame. Direct3D 11 frees destroyed
// textures and the copies made for uploads only at a flush or a Present, so work done between frames needs one.
func (r *Renderer) Submit() {
	if r == nil {
		return
	}
	r.calls++
	C.asyncaoSubmit(r.c())
}

// GetInfo reports the renderer's name and the texture formats it accepts.
func (r *Renderer) GetInfo() (RendererInfo, error) {
	if r == nil {
		return RendererInfo{}, errUnknown
	}
	r.calls++
	name := C.SDL_GetRendererName(r.c())
	if name == nil {
		return RendererInfo{}, errorOr(false)
	}
	info := RendererInfo{Name: C.GoString(name)}
	if f := C.asyncaoTextureFormats(r.c()); f != nil {
		for p := f; *p != C.SDL_PIXELFORMAT_UNKNOWN; p = (*C.SDL_PixelFormat)(unsafe.Add(unsafe.Pointer(p), unsafe.Sizeof(*p))) {
			info.TextureFormats = append(info.TextureFormats, uint32(*p))
		}
	}
	return info, nil
}

// SetDefaultTextureScaleMode sets the filter for textures created from now on.
func (r *Renderer) SetDefaultTextureScaleMode(mode ScaleMode) error {
	if r == nil {
		return errUnknown
	}
	r.calls++
	return errorOr(C.SDL_SetDefaultTextureScaleMode(r.c(), C.SDL_ScaleMode(mode)))
}

// SetVSync enables or disables presentation synchronized to the display refresh.
func (r *Renderer) SetVSync(enabled bool) error {
	if r == nil {
		return errUnknown
	}
	r.calls++
	value := C.int(0)
	if enabled {
		value = 1
	}
	return errorOr(C.SDL_SetRenderVSync(r.c(), value))
}

// VSync reports whether the renderer currently synchronizes presentation.
func (r *Renderer) VSync() (bool, error) {
	if r == nil {
		return false, errUnknown
	}
	r.calls++
	var value C.int
	if err := errorOr(C.SDL_GetRenderVSync(r.c(), &value)); err != nil {
		return false, err
	}
	return value != 0, nil
}

// SetMaximumFrameLatency limits D3D11's flip-model queue; other renderers ignore it.
func (r *Renderer) SetMaximumFrameLatency(latency int) error {
	if r == nil {
		return errUnknown
	}
	r.calls++
	return errorOr(C.asyncaoSetMaximumFrameLatency(r.c(), C.uint(latency)))
}

func (r *Renderer) wrapTexture(raw *C.SDL_Texture) *Texture {
	t := &Texture{raw: raw, owner: r}
	t.readState()
	return t
}

// CreateTexture creates a w×h texture. On SDL's software renderer a static texture is made streaming, which SDL
// doesn't run-length encode.
func (r *Renderer) CreateTexture(format uint32, access int, w, h int32) (*Texture, error) {
	if r == nil {
		return nil, errUnknown
	}
	raw := C.asyncaoCreateTexture(r.c(), C.SDL_PixelFormat(format), C.SDL_TextureAccess(access), C.int(w), C.int(h))
	r.calls++
	if raw == nil {
		return nil, errorOr(false)
	}
	r.TextureStats.Created++
	return r.wrapTexture(raw), nil
}

// CreateTextureFromSurface uploads a surface into a new texture, streaming on SDL's software renderer as CreateTexture
// makes it.
func (r *Renderer) CreateTextureFromSurface(s *Surface) (*Texture, error) {
	if r == nil {
		return nil, errUnknown
	}
	raw := C.asyncaoCreateTextureFromSurface(r.c(), s.s)
	r.calls++
	if raw == nil {
		return nil, errorOr(false)
	}
	r.TextureStats.Created++
	if s.Pitch > 0 && s.H > 0 {
		r.TextureStats.UploadedBytes += uint64(s.Pitch) * uint64(s.H)
	}
	return r.wrapTexture(raw), nil
}

// Clear fills the target with the draw colour.
func (r *Renderer) Clear() error {
	if r == nil {
		return errUnknown
	}
	r.calls++
	return errorOr(C.SDL_RenderClear(r.c()))
}

// Present shows the frame. It fails when the GPU can no longer present, such as
// after a device loss.
func (r *Renderer) Present() error {
	if r == nil {
		return errUnknown
	}
	r.calls++
	return errorOr(C.SDL_RenderPresent(r.c()))
}

// Flush submits queued draws now.
func (r *Renderer) Flush() error {
	if r == nil {
		return errUnknown
	}
	r.calls++
	return errorOr(C.SDL_FlushRenderer(r.c()))
}

// Copy draws src of t into dst; nil means the whole texture or target.
func (r *Renderer) Copy(t *Texture, src, dst *Rect) error {
	if r == nil {
		return errUnknown
	}
	var s, d C.SDL_FRect
	r.calls++
	return errorOr(C.SDL_RenderTexture(r.c(), t.c(), frect(src, &s), frect(dst, &d)))
}

// CopyEx is Copy with a rotation (degrees, around center or dst's middle when
// nil) and a flip.
func (r *Renderer) CopyEx(t *Texture, src, dst *Rect, angle float64, center *Point, flip RendererFlip) error {
	if r == nil {
		return errUnknown
	}
	var s, d C.SDL_FRect
	var cp *C.SDL_FPoint
	var c C.SDL_FPoint
	if center != nil {
		c = C.SDL_FPoint{x: C.float(center.X), y: C.float(center.Y)}
		cp = &c
	}
	r.calls++
	return errorOr(C.SDL_RenderTextureRotated(r.c(), t.c(), frect(src, &s), frect(dst, &d),
		C.double(angle), cp, C.SDL_FlipMode(flip)))
}

// Geometry draws indexed triangles, optionally textured, through SDL_RenderGeometry.
func (r *Renderer) Geometry(t *Texture, vertices []Vertex, indices []int32) error {
	if r == nil {
		return errUnknown
	}
	if len(vertices) == 0 || len(indices) == 0 {
		return nil
	}
	r.calls++
	return errorOr(C.SDL_RenderGeometry(r.c(), t.c(),
		(*C.SDL_Vertex)(unsafe.Pointer(&vertices[0])), C.int(len(vertices)),
		(*C.int)(unsafe.Pointer(&indices[0])), C.int(len(indices))))
}

// SetDrawColor sets the colour for Clear, lines and rectangles.
func (r *Renderer) SetDrawColor(red, green, blue, alpha uint8) error {
	if r == nil {
		return errUnknown
	}
	col := Color{R: red, G: green, B: blue, A: alpha}
	if r.drawColor == col {
		return nil
	}
	r.calls++
	if err := errorOr(C.SDL_SetRenderDrawColor(r.c(), C.Uint8(red), C.Uint8(green), C.Uint8(blue), C.Uint8(alpha))); err != nil {
		return err
	}
	r.drawColor = col
	return nil
}

// SetDrawBlendMode sets how lines and rectangles blend.
func (r *Renderer) SetDrawBlendMode(bm BlendMode) error {
	if r == nil {
		return errUnknown
	}
	if r.drawBlend == bm {
		return nil
	}
	r.calls++
	if err := errorOr(C.SDL_SetRenderDrawBlendMode(r.c(), C.SDL_BlendMode(bm))); err != nil {
		return err
	}
	r.drawBlend = bm
	return nil
}

// DrawLine draws a line between two pixels, both included.
func (r *Renderer) DrawLine(x1, y1, x2, y2 int32) error {
	if r == nil {
		return errUnknown
	}
	r.calls++
	return errorOr(C.SDL_RenderLine(r.c(), C.float(x1), C.float(y1), C.float(x2), C.float(y2)))
}

// DrawRect outlines rect.
func (r *Renderer) DrawRect(rect *Rect) error {
	if r == nil {
		return errUnknown
	}
	var f C.SDL_FRect
	r.calls++
	return errorOr(C.SDL_RenderRect(r.c(), frect(rect, &f)))
}

// FillRect fills rect; nil fills the target.
func (r *Renderer) FillRect(rect *Rect) error {
	if r == nil {
		return errUnknown
	}
	var f C.SDL_FRect
	r.calls++
	return errorOr(C.SDL_RenderFillRect(r.c(), frect(rect, &f)))
}

// SetClipRect limits drawing to rect; nil removes the limit.
func (r *Renderer) SetClipRect(rect *Rect) error {
	if r == nil {
		return errUnknown
	}
	next := Rect{}
	on := false
	if rect != nil && rect.W > 0 && rect.H > 0 {
		next, on = *rect, true
	}
	if r.clipOn == on && (!on || r.clip == next) {
		return nil
	}
	var cr *C.SDL_Rect
	if rect != nil {
		cr = rect.c()
	}
	r.calls++
	if err := errorOr(C.SDL_SetRenderClipRect(r.c(), cr)); err != nil {
		return err
	}
	r.clip, r.clipOn = next, on
	return nil
}

// GetClipRect returns the clip rectangle (empty when clipping is off).
func (r *Renderer) GetClipRect() Rect {
	if r == nil {
		return Rect{}
	}
	return r.clip
}

// IsClipEnabled reports whether a clip rectangle is set.
func (r *Renderer) IsClipEnabled() bool { return r != nil && r.clipOn }

// SetScale scales every later draw. A viewport set with SetViewport keeps its origin in pixels.
func (r *Renderer) SetScale(x, y float32) error {
	if r == nil {
		return errUnknown
	}
	r.calls++
	return errorOr(C.asyncaoSetScale(r.c(), C.float(x), C.float(y)))
}

// SetViewport moves the origin of every later draw to rect's corner and clips drawing to rect, in render units; nil
// resets it to the whole target. Each render target keeps its own.
func (r *Renderer) SetViewport(rect *Rect) error {
	if r == nil {
		return errUnknown
	}
	var cr *C.SDL_Rect
	if rect != nil {
		cr = rect.c()
	}
	r.calls++
	return errorOr(C.SDL_SetRenderViewport(r.c(), cr))
}

// GetScale returns the draw scale.
func (r *Renderer) GetScale() (x, y float32) {
	if r == nil {
		return 0, 0
	}
	var cx, cy C.float
	r.calls++
	C.SDL_GetRenderScale(r.c(), &cx, &cy)
	return float32(cx), float32(cy)
}

// GetOutputSize returns the window's drawable size in pixels, whatever the
// current target.
func (r *Renderer) GetOutputSize() (w, h int32, err error) {
	if r == nil {
		return 0, 0, errUnknown
	}
	var cw, ch C.int
	r.calls++
	err = errorOr(C.SDL_GetRenderOutputSize(r.c(), &cw, &ch))
	return int32(cw), int32(ch), err
}

// SetRenderTarget draws into t from now on; nil draws into the window.
func (r *Renderer) SetRenderTarget(t *Texture) error {
	if r == nil {
		return errUnknown
	}
	if r.target == t {
		return nil
	}
	r.calls++
	if err := errorOr(C.SDL_SetRenderTarget(r.c(), t.c())); err != nil {
		return err
	}
	r.TextureStats.TargetSwitches++
	r.target = t
	return r.readState()
}

// GetRenderTarget returns the current target (nil = the window). Target changes through this binding keep the same
// wrapper, so its cached texture state stays attached to the target.
func (r *Renderer) GetRenderTarget() *Texture {
	if r == nil {
		return nil
	}
	return r.target
}

// ReadPixels copies rect of the current target (nil = all of it) into pixels,
// converted to format, with the given row pitch.
func (r *Renderer) ReadPixels(rect *Rect, format uint32, pixels unsafe.Pointer, pitch int) error {
	if r == nil {
		return errUnknown
	}
	var cr *C.SDL_Rect
	if rect != nil {
		cr = rect.c()
	}
	r.calls++
	s := C.SDL_RenderReadPixels(r.c(), cr)
	if s == nil {
		return errorOr(false)
	}
	defer C.SDL_DestroySurface(s)
	r.calls++
	return errorOr(C.SDL_ConvertPixels(s.w, s.h, s.format, s.pixels, s.pitch,
		C.SDL_PixelFormat(format), pixels, C.int(pitch)))
}

func (t *Texture) c() *C.SDL_Texture {
	if t == nil {
		return nil
	}
	return t.raw
}

// TextureState is what a draw of a texture depends on.
type TextureState struct {
	W, H       int32
	R, G, B, A uint8
	Blend      BlendMode
	Scale      ScaleMode
	Access     int32
	// ID names the texture for its whole life: SDL never reuses a properties ID.
	ID uint32
	// Version counts the updates of the texture's pixels.
	Version int64
}

func (t *Texture) readState() {
	C.asyncaoTextureState(t.c(), (*C.int)(unsafe.Pointer(&t.state.W)), (*C.int)(unsafe.Pointer(&t.state.H)),
		(*C.Uint8)(&t.state.R), (*C.Uint8)(&t.state.G), (*C.Uint8)(&t.state.B), (*C.Uint8)(&t.state.A),
		(*C.int)(unsafe.Pointer(&t.state.Blend)), (*C.int)(unsafe.Pointer(&t.state.Scale)),
		(*C.int)(unsafe.Pointer(&t.state.Access)), (*C.Uint32)(&t.state.ID), (*C.Sint64)(&t.state.Version))
	t.owner.calls++
}

// State fills out with the texture's cached size, mods, modes, access, ID and version in one copy; out is the caller's,
// so nothing is allocated.
func (t *Texture) State(out *TextureState) { *out = t.state }

// Access reports how the texture was created: TEXTUREACCESS_STATIC, TEXTUREACCESS_STREAMING or TEXTUREACCESS_TARGET.
func (t *Texture) Access() int { return int(t.state.Access) }

// Destroy frees the texture.
func (t *Texture) Destroy() error {
	if t == nil {
		return nil
	}
	owner := t.owner
	wasTarget := owner != nil && owner.target == t
	if owner != nil {
		owner.calls++
		if t.raw != nil {
			owner.TextureStats.Destroyed++
		}
	}
	C.SDL_DestroyTexture(t.c())
	t.raw = nil
	if wasTarget {
		owner.target = nil
		_ = owner.readState()
	}
	return nil
}

// Update replaces rect of the texture (nil = all) with pixels.
func (t *Texture) Update(rect *Rect, pixels unsafe.Pointer, pitch int) error {
	var cr *C.SDL_Rect
	if rect != nil {
		cr = rect.c()
	}
	t.owner.calls++
	if err := errorOr(C.asyncaoUpdateTexture(t.c(), cr, pixels, C.int(pitch))); err != nil {
		return err
	}
	rows := t.state.H
	if rect != nil {
		rows = rect.H
	}
	t.owner.TextureStats.Updated++
	if pitch > 0 && rows > 0 {
		t.owner.TextureStats.UploadedBytes += uint64(pitch) * uint64(rows)
	}
	t.state.Version++
	return nil
}

// SetBlendMode sets how the texture blends when drawn.
func (t *Texture) SetBlendMode(bm BlendMode) error {
	if t.state.Blend == bm {
		return nil
	}
	t.owner.calls++
	if err := errorOr(C.SDL_SetTextureBlendMode(t.c(), C.SDL_BlendMode(bm))); err != nil {
		return err
	}
	t.state.Blend = bm
	return nil
}

// GetBlendMode returns the texture's blend mode.
func (t *Texture) GetBlendMode() (BlendMode, error) { return t.state.Blend, nil }

// SetAlphaMod multiplies the texture's alpha when drawn.
func (t *Texture) SetAlphaMod(alpha uint8) error {
	if t.state.A == alpha {
		return nil
	}
	t.owner.calls++
	if err := errorOr(C.SDL_SetTextureAlphaMod(t.c(), C.Uint8(alpha))); err != nil {
		return err
	}
	t.state.A = alpha
	return nil
}

// GetAlphaMod returns the alpha multiplier.
func (t *Texture) GetAlphaMod() (uint8, error) { return t.state.A, nil }

// SetColorMod multiplies the texture's colour when drawn.
func (t *Texture) SetColorMod(red, green, blue uint8) error {
	if t.state.R == red && t.state.G == green && t.state.B == blue {
		return nil
	}
	t.owner.calls++
	if err := errorOr(C.SDL_SetTextureColorMod(t.c(), C.Uint8(red), C.Uint8(green), C.Uint8(blue))); err != nil {
		return err
	}
	t.state.R, t.state.G, t.state.B = red, green, blue
	return nil
}

// SetScaleMode sets the texture's filter.
func (t *Texture) SetScaleMode(mode ScaleMode) error {
	if t.state.Scale == mode {
		return nil
	}
	t.owner.calls++
	if err := errorOr(C.SDL_SetTextureScaleMode(t.c(), C.SDL_ScaleMode(mode))); err != nil {
		return err
	}
	t.state.Scale = mode
	return nil
}

// GetScaleMode returns the texture's filter.
func (t *Texture) GetScaleMode() (ScaleMode, error) { return t.state.Scale, nil }
