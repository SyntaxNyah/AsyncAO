package assets

import (
	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/media"
)

// imageFormat decodes on the Compute worker that holds the request; an animation's opening frames go to the render
// thread as early pages, and the last page is the result.
type imageFormat struct {
	prefs   *config.AssetPreferences
	decoder *Decoder
	folders *Folders
}

var _ media.Measurer = imageFormat{}

func (f imageFormat) OnMainThread() bool { return true }

// Measure claims the decoded size, so background decodes wait while the render thread is behind on uploads.
func (f imageFormat) Measure(data []byte) int64 {
	return decodeClaim(data, f.prefs.Load().PreferAnimated)
}

func (f imageFormat) Decode(k media.Key, hit media.Hit, data []byte, page func(any)) (any, error) {
	t := AssetType(k.Tag)
	var last DecodedAsset
	f.decoder.Decode(DecodeRequest{
		URL:            string(hit.File),
		Data:           data,
		Type:           t,
		PlayAnimations: f.prefs.Load().PreferAnimated,
		OnDone: func(doneURL string, d *Decoded, err error) {
			decoded := DecodedAsset{URL: doneURL, Base: k.Path, Type: t, Asset: d, Err: err, FromPack: hit.Source == f.folders}
			if d != nil && d.Partial {
				page(decoded)
				return
			}
			last = decoded
		},
	})
	return last, nil
}

// soundFormat hands the bytes to the audio side, which decodes them itself.
type soundFormat struct {
	results *Results
	folders *Folders
}

func (f soundFormat) OnMainThread() bool { return false }

func (f soundFormat) Decode(k media.Key, hit media.Hit, data []byte, _ func(any)) (any, error) {
	f.results.audio <- AudioAsset{URL: string(hit.File), Base: k.Path, Type: AssetType(k.Tag), Data: data, FromPack: hit.Source == f.folders}
	f.results.wake()
	return nil, nil
}
