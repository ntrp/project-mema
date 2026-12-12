package episodepath

import "testing"

func TestNumbersTreatsSeriesChildrenAsSeasonsAndEpisodes(t *testing.T) {
	tests := []struct {
		path            string
		season, episode int32
		ok              bool
	}{
		{"Show/Season 2/03.mkv", 2, 3, true},
		{"Show/S03/Episode 004 - Title.mkv", 3, 4, true},
		{"Show/Specials/01.mkv", 0, 1, true},
		{"Show/Extras/01.mkv", 0, 0, false},
		{"Show/Season 2/trailer.mkv", 0, 0, false},
		{"Show/Nested/Show.S04E005.mkv", 4, 5, true},
	}
	for _, test := range tests {
		t.Run(test.path, func(t *testing.T) {
			season, episode, ok := Numbers(test.path)
			if season != test.season || episode != test.episode || ok != test.ok {
				t.Fatalf("Numbers(%q) = S%dE%d, %v; want S%dE%d, %v", test.path, season, episode, ok, test.season, test.episode, test.ok)
			}
		})
	}
}

func TestAnimeAbsoluteNumbersAndSpecials(t *testing.T) {
	for title, want := range map[string]int32{
		"Show 12": 12, "Show - 1234.1080p.WEBDL": 1234, "Show.EP-007v2.mkv": 7, "Show 2024 - E1080.mkv": 1080, "Show - 12v2": 12,
		"Show - Episode 99999": 99999, "Show 0": 0, "Show.1080p.HEVC": 0, "Show 2024": 0, "Show 720": 0, "Show 100000": 0, "Show S00E02": 0,
	} {
		got := AbsoluteNumber(title)
		if (want == 0 && got != nil) || (want != 0 && (got == nil || *got != want)) {
			t.Errorf("%q number %v, want %d", title, got, want)
		}
	}
	if prefix := AbsolutePrefix("Show - 1234.1080p.WEBDL"); prefix != "Show" {
		t.Fatalf("prefix %q", prefix)
	}
	if s, e, ok := Numbers("Show.S0000E12345.mkv"); !ok || s != 0 || e != 12345 {
		t.Fatalf("special %d %d %v", s, e, ok)
	}
	if _, _, ok := Numbers("Show.S10E123456.mkv"); ok {
		t.Fatal("truncated an oversized number")
	}
}

func TestAbsoluteNumberWithNumericSeriesTitle(t *testing.T) {
	for title, want := range map[string]string{
		"Mob Psycho 100 - 12.1080p.WEBDL": "Mob Psycho 100",
		"86.12.1080p":                     "86",
		"Mob Psycho 100 12v2.mkv":         "Mob Psycho 100",
		"Show - 12 - Part 2":              "Show",
	} {
		if got := AbsoluteNumber(title); got == nil || *got != 12 || AbsolutePrefix(title) != want {
			t.Errorf("%q: got prefix %q and number %v, want %q and 12", title, AbsolutePrefix(title), got, want)
		}
	}
}
