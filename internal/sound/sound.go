package sound

// Sound is one handed over ahead of its time, so that it sounds then whatever the frame loop does.
type Sound interface {
	// Stop drops what has not sounded yet.
	Stop()
}

type NopSound struct{}

func (NopSound) Stop() {}
