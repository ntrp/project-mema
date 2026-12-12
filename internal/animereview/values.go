// Package animereview isolates the provider fields that may become library metadata.
package animereview

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Values projects known fields only. Older mappings can carry a provider payload
// under raw but no snapshot. Never expose the payload itself or modify it.
func Values(facts map[string]string, source map[string]any) map[string]string {
	raw, _ := source["raw"].(map[string]any)
	out := make(map[string]string)
	for _, field := range []string{"title", "year", "releaseDate", "firstAirDate", "posterPath", "backdropPath"} {
		for _, candidate := range []string{facts[field], legacyValue(source, field), legacyValue(raw, field)} {
			if value := validated(field, strings.TrimSpace(candidate)); value != "" {
				out[field] = value
				break
			}
		}
	}
	return out
}

func legacyValue(raw map[string]any, field string) string {
	if len(raw) == 0 {
		return ""
	}
	if v := scalar(raw[field]); v != "" {
		return v
	}
	switch field {
	case "title":
		title, _ := raw["title"].(map[string]any)
		if value := first(title, "english", "romaji", "native", "userPreferred"); value != "" {
			return value
		}
		return first(raw, "name", "original_title", "original_name")
	case "year":
		start, _ := raw["startDate"].(map[string]any)
		return scalar(start["year"])
	case "releaseDate", "firstAirDate":
		if field == "firstAirDate" {
			return first(raw, "first_air_date", "firstAired")
		}
		if date := first(raw, "release_date", "startDate"); date != "" {
			return date
		}
		start, _ := raw["startDate"].(map[string]any)
		if start != nil {
			return fmt.Sprintf("%04s-%02s-%02s", scalar(start["year"]), scalar(start["month"]), scalar(start["day"]))
		}
	case "posterPath":
		if value := first(raw, "poster_path", "poster", "image", "artwork"); value != "" {
			return value
		}
		cover, _ := raw["coverImage"].(map[string]any)
		return first(cover, "extraLarge", "large")
	case "backdropPath":
		return first(raw, "backdrop_path", "backdrop", "bannerImage")
	}
	return ""
}

func first(fields map[string]any, names ...string) string {
	for _, name := range names {
		if text := scalar(fields[name]); text != "" {
			return text
		}
	}
	return ""
}

func scalar(value any) string {
	switch v := value.(type) {
	case string:
		return strings.TrimSpace(v)
	case int, int32, int64, float64:
		return fmt.Sprint(v)
	}
	return ""
}

func validated(field, value string) string {
	if value == "" || strings.ContainsRune(value, 0) {
		return ""
	}
	switch field {
	case "year":
		n, err := strconv.Atoi(value)
		if err != nil || n < 1 || n > 9999 {
			return ""
		}
		return strconv.Itoa(n)
	case "releaseDate", "firstAirDate":
		for _, layout := range []string{"2006-1-2", time.RFC3339} {
			if date, err := time.Parse(layout, value); err == nil && date.Year() > 0 {
				return date.Format(time.DateOnly)
			}
		}
		return ""
	case "posterPath", "backdropPath":
		u, err := url.Parse(value)
		if err != nil || u.User != nil || (u.IsAbs() && (u.Host == "" || (u.Scheme != "http" && u.Scheme != "https"))) ||
			(!u.IsAbs() && (u.Host != "" || strings.Contains(value, "\\"))) {
			return ""
		}
	}
	return value
}
