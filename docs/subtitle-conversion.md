# Subtitle conversion in the self-hosted preview

Open the media item's file details and check the subtitle rows. A **Manual review**
badge means the available subtitle cannot be converted to the profile's target.
Hover over the badge for the reason. Mema leaves the source in place.

| Available subtitle | Profile allows | Result |
| --- | --- | --- |
| SubRip (`.srt`) | WebVTT (`.vtt`), ASS or SSA | Text conversion is available. Formatting can change. |
| Embedded text track | Another supported text format | FFmpeg can extract and convert the track when it supports both codecs. |
| PGS track or `.sup` / `.pgs` file | PGS, or any format | A matching language and location satisfy the target. External mode can copy an embedded PGS stream to a `.sup` file. |
| PGS track or file | Only SubRip, WebVTT, ASS or SSA | Manual review. Mema has no optical character recognition (OCR) for subtitle images. |
| Text subtitle | Only PGS | Manual review. Mema cannot generate PGS images from text. |

If a target allows multiple formats, an existing matching track takes precedence
over converting another track. Browser preview uses WebVTT and skips PGS.

## Resolve a bitmap mismatch

1. Use subtitle search to find a text version in the target language, or supply
   a sidecar next to the video. For example, put `Movie.en.srt` beside `Movie.mkv`.
2. Rescan the media files and check the subtitle row. If the profile requires
   embedded subtitles, use **Embed subtitle** for the compatible text file.
3. If you want to keep only the bitmap track and your player supports it, allow
   PGS for that language in the profile.

Mema does not schedule an OCR job. A rejected bitmap conversion produces no text
file. If an extraction fails, Mema discards the temporary output and leaves an
existing destination file intact.
