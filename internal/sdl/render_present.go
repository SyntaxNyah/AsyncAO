package sdl

/*
#include <stdbool.h>
#ifdef _WIN32
#define COBJMACROS
#include <windows.h>
#include <dxgi1_2.h>
#include <SDL3/SDL.h>
#endif

#ifdef _WIN32
// SDL exposes the current swap chain as IDXGISwapChain1 and may replace it on resize, so every wait reads it again.
// The output keeps its own reference until the wait ends, so renderer destruction cannot invalidate an outstanding wait.
static void *asyncaoVBlankOutput(void *renderer) {
	IDXGISwapChain1 *swapChain = SDL_GetPointerProperty(SDL_GetRendererProperties((SDL_Renderer *)renderer),
		SDL_PROP_RENDERER_D3D11_SWAPCHAIN_POINTER, NULL);
	IDXGIOutput *output = NULL;
	if (!swapChain || FAILED(IDXGISwapChain1_GetContainingOutput(swapChain, &output))) {
		return NULL;
	}
	return output;
}

static bool asyncaoWaitForVBlank(void *output) {
	IDXGIOutput *out = (IDXGIOutput *)output;
	HRESULT hr = IDXGIOutput_WaitForVBlank(out);
	IDXGIOutput_Release(out);
	return SUCCEEDED(hr);
}
#else
static void *asyncaoVBlankOutput(void *renderer) {
	(void)renderer;
	return NULL;
}
static bool asyncaoWaitForVBlank(void *output) {
	(void)output;
	return false;
}
#endif
*/
import "C"

import (
	"errors"
	"time"
	"unsafe"
)

// WaitForVBlank waits for the containing output's next vertical blank; since IDXGIOutput has no timed wait, one native
// wait runs at a time and the Go caller stops waiting at timeout, with its result buffered for the next call.
func (r *Renderer) WaitForVBlank(timeout time.Duration) (bool, error) {
	if r == nil {
		return false, errors.New("sdl: nil renderer")
	}
	r.calls++
	if r.vblankResult == nil {
		output := C.asyncaoVBlankOutput(unsafe.Pointer(r.raw))
		if output == nil {
			return false, nil
		}
		result := make(chan error, 1)
		r.vblankResult = result
		go func() {
			if C.asyncaoWaitForVBlank(output) {
				result <- nil
			} else {
				result <- errors.New("sdl: vertical-blank wait failed")
			}
		}()
	}
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case err := <-r.vblankResult:
		r.vblankResult = nil
		return true, err
	case <-timer.C:
		return true, errors.New("sdl: vertical-blank wait timed out")
	}
}
