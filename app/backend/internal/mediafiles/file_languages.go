package mediafiles

// FileLanguages is what language trait tests read for a File in the
// Library: its audio track languages, else the Version's audio languages;
// nil when neither is known (the tests then read the name).
func FileLanguages(mediaInfo map[string]any, version []string) []string {
	var out []string
	if list, ok := mediaInfo["audio_languages"].([]any); ok {
		for _, v := range list {
			if s, ok := v.(string); ok && s != "" {
				out = append(out, s)
			}
		}
	}
	if len(out) == 0 && len(version) > 0 {
		out = version
	}
	return out
}

// FileSubtitles is what subtitle trait tests read for a File in the
// Library: the subtitle languages in its media info (built in, or added
// beside the video by the Subtitles module). nil when the file has not
// been inspected, so a test cannot tell; an empty list when it is known to
// have none.
func FileSubtitles(mediaInfo map[string]any) []string {
	out := []string{}
	switch list := mediaInfo["subtitle_languages"].(type) {
	case []string:
		for _, s := range list {
			if s != "" {
				out = append(out, s)
			}
		}
	case []any:
		for _, v := range list {
			if s, ok := v.(string); ok && s != "" {
				out = append(out, s)
			}
		}
	default:
		return nil
	}
	return out
}
