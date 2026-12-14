package config

// Where the popups open: inside AsyncAO or in windows of their own. One setting decides for all, and each popup can be
// switched to the other way.

// popupCap bounds the popups remembered (hard rule 4).
const popupCap = 32

// PopupPref is what is remembered about one popup.
type PopupPref struct {
	// Switched says that it opens the other way than PopupsInWindows.
	Switched bool `json:"switched,omitempty"`
	// HasPlace says that its window was moved or resized; X and Y are on the desktop, W and H are the size of the popup
	// itself and 0 when that is not up to the user.
	HasPlace bool `json:"hasPlace,omitempty"`
	X        int  `json:"x,omitempty"`
	Y        int  `json:"y,omitempty"`
	W        int  `json:"w,omitempty"`
	H        int  `json:"h,omitempty"`
}

// PopupInWindow reports whether a popup opens in a window of its own.
func (s *Settings) PopupInWindow(name string) bool {
	return s.PopupsInWindows != s.Popups[name].Switched
}

// SetPopupsInWindows decides for all popups, also for those that were switched.
func (s *Settings) SetPopupsInWindows(on bool) {
	s.PopupsInWindows = on
	for name, popup := range s.Popups {
		popup.Switched = false
		s.Popups[name] = popup
	}
}

// ChangePopup changes what is remembered about one popup.
func (s *Settings) ChangePopup(name string, change func(*PopupPref)) {
	popup, known := s.Popups[name]
	if !known && len(s.Popups) >= popupCap {
		return
	}
	if s.Popups == nil {
		s.Popups = map[string]PopupPref{}
	}
	change(&popup)
	s.Popups[name] = popup
}
