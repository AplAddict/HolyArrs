package releasename

import (
	"regexp"
	"strings"
)

// reCreditTail matches the tags in a last bracket or parenthesis with the
// group after a spaced hyphen: "(2160p WEB-DL H265 English - HONE)".
var reCreditTail = regexp.MustCompile(`[(\[]([^()\[\]]*?)\s+-\s+([^()\[\]]+?)\s*[)\]]\s*$`)

// creditGroup reads the group out of a last bracket that lists the tags and
// ends with " - GROUP". It returns the group and where the " - GROUP" part
// starts, or "" when the bracket is not such a list. Several words after the
// hyphen credit an encoder before the group ("DarQ HONE"); the last word is
// the group. The tags before the hyphen must be many enough to tell this
// from a title such as "(Part 1 - Finale)".
func creditGroup(s string) (group string, at int) {
	m := reCreditTail.FindStringSubmatchIndex(s)
	if m == nil {
		return "", 0
	}
	tags := 0
	for _, w := range reSeparators.Split(s[m[2]:m[3]], -1) {
		if isTag(w) {
			tags++
		}
	}
	words := strings.Fields(s[m[4]:m[5]])
	if tags < 3 || len(words) == 0 || len(words) > 3 {
		return "", 0
	}
	last := words[len(words)-1]
	if isTag(last) || reNumber(last) || strings.ContainsAny(last, ".") {
		return "", 0
	}
	return last, m[3]
}
