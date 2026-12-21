package mediafiles

import (
	"strings"
)

// fileExtensions are what a blocklist or an indexer may leave on a release
// name that the other writes without (a file name against a torrent title).
var fileExtensions = []string{".mkv", ".mp4", ".m4v", ".avi", ".ts", ".wmv", ".nzb", ".torrent"}

// withoutExtension drops a trailing video, NZB or torrent extension.
func withoutExtension(name string) string {
	lower := strings.ToLower(name)
	for _, e := range fileExtensions {
		if strings.HasSuffix(lower, e) {
			return name[:len(name)-len(e)]
		}
	}
	return name
}

// turnedDownBefore says a Release is one the Slot was turned down for. The
// list holds names and info hashes. A name counts as the same when only its
// case, separators or a file extension differ: another indexer posts one
// release under a title written with dots or spaces, and the old apps keep
// the name of the file they grabbed. An info hash is the same whatever its case.
func turnedDownBefore(turnedDown []string, name, infoHash string) bool {
	key := releaseKey(withoutExtension(name))
	for _, t := range turnedDown {
		if t == name || infoHash != "" && strings.EqualFold(t, infoHash) {
			return true
		}
		if key != "" && releaseKey(withoutExtension(t)) == key {
			return true
		}
	}
	return false
}
