package jobs

import (
	"strings"
	"testing"
)

func TestConvertSubtitleContentConvertsTextFormats(t *testing.T) {
	content := []byte("1\n00:00:01,000 --> 00:00:02,000\nHello\n")

	converted, format, err := convertSubtitleContent(content, "webvtt")

	if err != nil {
		t.Fatalf("convert subtitle: %v", err)
	}
	if format != "vtt" {
		t.Fatalf("format = %q", format)
	}
	if !strings.HasPrefix(string(converted), "WEBVTT") {
		t.Fatalf("converted = %q", converted)
	}
}

func TestConvertSubtitleContentRejectsBitmapTarget(t *testing.T) {
	_, _, err := convertSubtitleContent([]byte("1\n00:00:01,000 --> 00:00:02,000\nHello\n"), "sup")

	if err == nil || !strings.Contains(err.Error(), "pgs requires bitmap subtitle extraction") {
		t.Fatalf("err = %v", err)
	}
}

func TestSubtitleTextConversionAlternatives(t *testing.T) {
	content := []byte("1\r\n00:00:01,000 --> 00:00:02,500\r\nHello\r\nworld\r\n")
	for _, format := range []string{"ass", "ssa"} {
		converted, got, err := convertSubtitleContent(content, format)
		if err != nil || got != format || !strings.Contains(string(converted), `Dialogue: 00:00:01.00,00:00:02.50,Default,Hello\Nworld`) {
			t.Fatalf("%s output %q, %v", format, converted, err)
		}
		roundtrip, _, err := convertSubtitleContent(converted, format)
		if err != nil || string(roundtrip) != string(converted) {
			t.Fatalf("%s changed on pass through: %q, %v", format, roundtrip, err)
		}
	}
}
