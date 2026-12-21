package ui

import (
	"bytes"
	"context"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/assets"
	"github.com/SyntaxNyah/AsyncAO/internal/theme"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

const (
	// bgDesignCap bounds the design.ini files kept; a full table starts over.
	bgDesignCap = 64
	// bgDesignReads bounds the design.ini reads in flight.
	bgDesignReads = 4
	// bgDesignTimeout bounds one read.
	bgDesignTimeout = 10 * time.Second
)

// bgDesignRead is one finished design.ini read, posted from its goroutine.
type bgDesignRead struct {
	url    string
	design *theme.INI
}

// backgroundDesign answers from the files read and starts one read on a miss; ok is false until it lands, and a
// missing or unreadable file settles as nil, so a background is asked once. Render thread only.
func (a *App) backgroundDesign(url string) (*theme.INI, bool) {
	if design, ok := a.bgDesigns[url]; ok {
		return design, true
	}
	if _, reading := a.bgDesignRes[url]; reading || len(a.bgDesignRes) >= bgDesignReads || a.d.Media == nil {
		return nil, false
	}
	if a.bgDesignRes == nil {
		a.bgDesignRes = make(map[string]*uikit.AsyncResult[bgDesignRead], bgDesignReads)
	}
	mgr := a.d.Media
	result := uikit.NewAsyncResult[bgDesignRead](a.async, a.asyncWake)
	a.bgDesignRes[url] = result
	result.Start("background design read", func(ctx context.Context) (bgDesignRead, error) {
		ctx, cancel := context.WithTimeout(ctx, bgDesignTimeout)
		defer cancel()
		var design *theme.INI
		// Layered: a pack in the user's own folders ships its design.ini beside its art.
		if data, err := assets.Raw(ctx, mgr, url); err == nil {
			design, _ = theme.ParseINI(bytes.NewReader(data))
		}
		return bgDesignRead{url, design}, nil
	})
	return nil, false
}

// pollBackgroundDesigns takes the finished design.ini reads.
func (a *App) pollBackgroundDesigns() {
	for url, result := range a.bgDesignRes {
		r, _, ok := result.Take()
		if !ok {
			continue
		}
		delete(a.bgDesignRes, url)
		if a.bgDesigns == nil || len(a.bgDesigns) >= bgDesignCap {
			a.bgDesigns = make(map[string]*theme.INI, bgDesignCap)
		}
		a.bgDesigns[r.url] = r.design
	}
}
