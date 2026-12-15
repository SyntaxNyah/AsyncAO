package courtroom

// IsDirectMusicURL wraps isMusicURL. Direct links get no sidecar lookup, as in aomusicplayer.cpp and DRO
// (draudiotrackmetadata.cpp:98-109). Pass the raw wire name: a resolved URL also starts with http(s).
func IsDirectMusicURL(url string) bool {
	return isMusicURL(url)
}
