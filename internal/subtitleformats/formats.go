package subtitleformats

import (
	"path/filepath"
	"strings"
)

func Normalize(value string) string {
	switch strings.TrimPrefix(strings.ToLower(strings.TrimSpace(value)), ".") {
	case "", "srt", "subrip":
		return "subrip"
	case "vtt", "webvtt":
		return "vtt"
	case "ass":
		return "ass"
	case "ssa":
		return "ssa"
	case "pgs", "sup", "hdmv_pgs_subtitle":
		return "pgs"
	default:
		return ""
	}
}

func Match(target string, candidate string) bool {
	target = normalizedOrClean(target)
	candidate = normalizedOrClean(candidate)
	return target != "" && target == candidate
}

func AnyMatch(targets []string, candidate string) bool {
	if len(targets) == 0 {
		return true
	}
	for _, target := range targets {
		if Match(target, candidate) {
			return true
		}
	}
	return false
}

func Text(value string) bool {
	switch Normalize(value) {
	case "subrip", "vtt", "ass", "ssa":
		return true
	default:
		return false
	}
}

const BitmapReview = "PGS/SUP bitmap subtitles require OCR, which Mema does not support. Add a text subtitle or allow PGS in the profile."

// Plan describes a matching source, an available text conversion or a manual review.
type Plan struct {
	Format        string
	Convert       bool
	BlockedReason string
}

func Resolve(source string, targets []string) Plan {
	if AnyMatch(targets, source) {
		return Plan{Format: normalizedOrClean(source)}
	}
	if Normalize(source) == "pgs" {
		return Plan{BlockedReason: BitmapReview}
	}
	if !Text(source) {
		return Plan{BlockedReason: "Unsupported subtitle conversion. Add a subtitle in a format allowed by the profile."}
	}
	for _, target := range targets {
		if Text(target) {
			return Plan{Format: Normalize(target), Convert: true}
		}
	}
	return Plan{BlockedReason: "Mema cannot create bitmap subtitles (.pgs or .sup) from text. Supply an existing bitmap track or allow a text format."}
}

// Live probes may supply only a codec, while persisted tracks can have both fields.
func TrackFormat(format, codec *string) string {
	if codec != nil && (format == nil || *format == "" || Normalize(*codec) == "pgs") {
		return *codec
	}
	if format != nil {
		return *format
	}
	return ""
}

func FileFormat(format, path string) string {
	ext := filepath.Ext(path)
	if format == "" || Normalize(ext) == "pgs" {
		return ext
	}
	return format
}

func normalizedOrClean(value string) string {
	if normalized := Normalize(value); normalized != "" {
		return normalized
	}
	return strings.TrimPrefix(strings.ToLower(strings.TrimSpace(value)), ".")
}
