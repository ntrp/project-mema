package episodepath

import (
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

var (
	seasonEpisodePattern = regexp.MustCompile(`(?i)s(\d{1,4})e(\d{1,5})(?:\D|$)`)
	seasonFolderPattern  = regexp.MustCompile(`(?i)^(?:season|s)[ ._-]*(\d{1,4})$`)
	episodeFilePattern   = regexp.MustCompile(`(?i)^(?:episode|ep|e)?[ ._-]*0*(\d{1,5})(?:\D|$)`)
	absolutePattern      = regexp.MustCompile(`(?i)(?:^|[\s._-])((?:episode|ep|e)[\s._-]?)?(\d{1,5})(?:v\d+)?`)
)

// Numbers resolves conventional series paths such as Season 2/03.mkv and S02E03.mkv.
func Numbers(path string) (int32, int32, bool) {
	if match := seasonEpisodePattern.FindStringSubmatch(filepath.Base(path)); len(match) == 3 {
		return numbers(match[1], match[2])
	}

	season, ok := seasonNumber(filepath.Dir(path))
	if !ok {
		return 0, 0, false
	}
	match := episodeFilePattern.FindStringSubmatch(strings.TrimSuffix(filepath.Base(path), filepath.Ext(path)))
	if len(match) != 2 {
		return 0, 0, false
	}
	episode, err := strconv.ParseInt(match[1], 10, 32)
	if err != nil {
		return 0, 0, false
	}
	return season, int32(episode), true
}

func seasonNumber(path string) (int32, bool) {
	for path != "." && path != string(filepath.Separator) {
		name := filepath.Base(path)
		if strings.EqualFold(name, "specials") {
			return 0, true
		}
		if match := seasonFolderPattern.FindStringSubmatch(name); len(match) == 2 {
			value, err := strconv.ParseInt(match[1], 10, 32)
			return int32(value), err == nil
		}
		parent := filepath.Dir(path)
		if parent == path {
			break
		}
		path = parent
	}
	return 0, false
}

func numbers(seasonValue string, episodeValue string) (int32, int32, bool) {
	season, seasonErr := strconv.ParseInt(seasonValue, 10, 32)
	episode, episodeErr := strconv.ParseInt(episodeValue, 10, 32)
	return int32(season), int32(episode), seasonErr == nil && episodeErr == nil
}

// AbsoluteNumber accepts a release title or file path. Explicit episode
// markers disambiguate episode numbers that also look like a year or resolution.
func AbsoluteNumber(titleOrPath string) *int32 {
	_, number := absolutePart(filepath.Base(titleOrPath))
	return number
}

func AbsolutePrefix(title string) string {
	index, _ := absolutePart(title)
	return strings.TrimRight(title[:index], " ._-")
}

func absolutePart(title string) (int, *int32) {
	if seasonEpisodePattern.MatchString(title) {
		return len(title), nil
	}
	index := len(title)
	var number *int32
	var end int
	for _, m := range absolutePattern.FindAllStringSubmatchIndex(title, -1) {
		if m[1] < len(title) && !strings.ContainsRune(" ._-[]()\t", rune(title[m[1]])) {
			continue
		}
		digits := title[m[4]:m[5]]
		parsed, _ := strconv.ParseInt(digits, 10, 32)
		n := int32(parsed)
		if n == 0 {
			continue
		}
		if m[2] >= 0 {
			return m[0], &n
		}
		if (n >= 1900 && n <= 2099) || n == 480 || n == 576 || n == 720 || n == 1080 || n == 2160 || n == 4320 {
			continue
		}
		// In "Mob Psycho 100 - 12" and "86.12" the first number is
		// part of the title. Keep a dashed episode ahead of subtitle digits.
		if number == nil || (strings.Trim(title[end:m[4]], " ._-") == "" &&
			!strings.HasSuffix(strings.TrimSpace(title[:index]), "-")) {
			index, number, end = m[0], &n, m[1]
		}
	}
	return index, number
}
