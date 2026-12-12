package subtitleformats

import "testing"

func TestNormalizeSubtitleFormatAliases(t *testing.T) {
	cases := map[string]string{
		"subrip": "subrip",
		".srt":   "subrip",
		"webvtt": "vtt",
		"sup":    "pgs",
	}
	for value, want := range cases {
		if got := Normalize(value); got != want {
			t.Fatalf("Normalize(%q) = %q, want %q", value, got, want)
		}
	}
}

func TestAnyMatchUsesAliases(t *testing.T) {
	if !AnyMatch([]string{"srt"}, "subrip") {
		t.Fatalf("expected subrip to match srt")
	}
	if !AnyMatch([]string{"webvtt"}, "vtt") {
		t.Fatalf("expected vtt to match webvtt")
	}
}

func TestTextFormatsExcludeBitmapSubtitles(t *testing.T) {
	if !Text("subrip") || !Text("srt") || !Text("webvtt") || !Text("ass") || !Text("ssa") {
		t.Fatalf("expected text formats")
	}
	if Text("pgs") || Text("sup") {
		t.Fatalf("expected bitmap formats to be non-text")
	}
}

func TestSubtitlePlansRespectBitmapAndTextBoundaries(t *testing.T) {
	for _, source := range []string{"sup", ".PGS", "hdmv_pgs_subtitle"} {
		for _, targets := range [][]string{nil, {"pgs"}, {"vtt", "sup"}} {
			if got := Resolve(source, targets); got != (Plan{Format: "pgs"}) {
				t.Fatalf("source %q, targets %v: %#v", source, targets, got)
			}
		}
		for _, target := range []string{"subrip", "ass", "ssa", "webvtt"} {
			if got := Resolve(source, []string{target}); got != (Plan{BlockedReason: BitmapReview}) {
				t.Fatalf("source %q, target %q: %#v", source, target, got)
			}
		}
	}
	if got := Resolve("srt", []string{"pgs", "webvtt"}); got != (Plan{Format: "vtt", Convert: true}) {
		t.Fatalf("expected only the available text target, got %#v", got)
	}
	if Resolve("vtt", []string{"pgs"}).BlockedReason == "" || Resolve("unknown", []string{"vtt"}).BlockedReason == "" {
		t.Fatal("an unsupported conversion needs manual review")
	}
}

func TestBitmapSourceDetection(t *testing.T) {
	codec, format := "hdmv_pgs_subtitle", "subrip"
	if TrackFormat(nil, &codec) != codec || TrackFormat(&format, &codec) != codec || TrackFormat(&format, nil) != format || TrackFormat(nil, nil) != "" {
		t.Fatal("expected codec to identify live or mislabelled bitmap tracks")
	}
	if FileFormat("subrip", "movie.en.sup") != ".sup" || FileFormat("pgs", "movie.en") != "pgs" {
		t.Fatal("expected metadata or file extension to identify bitmap sidecars")
	}
}
