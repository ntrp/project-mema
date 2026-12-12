package animereview

import (
	"maps"
	"net/url"
	"strings"
)

// Evidence compares sets per provider so multiple synonyms from a single
// source cannot create a disagreement on their own.
type Evidence map[string]map[string]bool

func (e Evidence) Add(provider, key string) {
	if provider == "" || key == "" {
		return
	}
	if e[provider] == nil {
		e[provider] = map[string]bool{}
	}
	e[provider][key] = true
}

func (e Evidence) Conflict(field string) bool {
	var first map[string]bool
	for _, values := range e {
		if field == "canonical" {
			// Each provider owns a separate ID namespace.
			if len(values) > 1 {
				return true
			}
			continue
		}
		if first != nil && !maps.Equal(first, values) {
			return true
		}
		first = values
	}
	return false
}

// Artwork paths and query strings can be case-sensitive, unlike host names.
func ArtworkKey(value string) string {
	u, err := url.Parse(strings.TrimSpace(value))
	if err != nil {
		return ""
	}
	u.Host = strings.ToLower(u.Host)
	u.Fragment = ""
	return u.String()
}
