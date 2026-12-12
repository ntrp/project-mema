---
title: Subtitles, Audio, And Tracks
description: Understand profile status, subtitle search, and track actions.
---

Media Manager inspects media files after import so you can see what each file
contains. The file detail area shows backend-computed video, audio, and subtitle
summary states, plus tracks, chapters, sidecar files, and compact status badges.

Those badges are compared against the selected profile. If a profile wants
German audio and English subtitles, the file status is judged against those
targets rather than against a generic idea of what a “good” file is.

## Audio Status

Audio status is computed on the backend by checking the profile’s audio targets
against the tracks in the file. Language is the most important part. Codec,
channels, and bitrate matter when you configured them.

If audio is marked partial or missing, open the file detail area and compare the
detected tracks with the selected profile. The file may be perfectly playable
but still not satisfy the profile you chose. Missing required audio languages
appear as placeholder rows in the track table, next to the detected audio
tracks. Audio rows that miss codec, channel, or bitrate targets are marked
partial and list the failed requirement in their hover details.

## Subtitle Status

Subtitle status is computed on the backend from wanted subtitle languages,
formats, sidecars, embedded tracks, and the subtitle mode from the profile:
Embedded, External, or Mixed.
Language aliases are normalized to ISO-style match keys, so `eng`, `en`, and
`English` are treated as the same language during matching.

When subtitles are missing, use subtitle search from the media page. If a
subtitle provider is configured, the app can search candidates and attach the
selected subtitle to the media item.

In External mode, an embedded subtitle can need extraction. In Embedded mode,
a separate subtitle file can need embedding. Mema offers **Convert subtitle**
for supported text formats, including SubRip, WebVTT, ASS, and SSA.

PGS tracks and SUP files contain images. If a profile requires text, the row
shows **Manual review** because Mema cannot read the images with OCR. Search
for a text subtitle in the same language or add a matching sidecar file and
rescan. If your player supports PGS, you can also allow it in the profile.
Existing PGS tracks count toward compatible targets. Mema cannot generate
PGS from text, and the browser preview skips bitmap subtitles.

## Subtitle Providers

Open **Settings → Subtitles → Add subtitle provider**. The **Supported**
badge means Mema can test a configuration, search and download subtitles.
Check requirements such as account membership, session cookies or media
identifiers. The provider may still be offline or have a rate limit.

Use **Test configuration** before saving. If a test fails, check the endpoint,
credentials and account quota. Enter keys and cookies in their dedicated fields.
Keep credentials out of names and URLs.

In development, **Catalog only** entries explain why they are unavailable.
Whisper needs an audio extraction integration and Subs4Free has an unreliable
upstream download flow. Neither can be configured or enabled. The **Mock**
provider supplies predictable local test results in development only.

## Track Actions

The media file detail page can show actions for audio tracks, subtitle tracks,
chapters, and sidecar files. Sidecar rows show type and subtype, such as SubRip,
poster, fanart, backdrop, or NFO. Available actions depend on the file and
installed media tools.

Deleting a track changes the media file. Use the profile status and track list
to confirm you are removing the right thing. If you often remove the same
unwanted tracks, consider expressing that in the profile so the file status
makes the problem obvious before you act.

## Preview And Inspection

Preview helps confirm that the file plays and that the detected audio and
subtitle choices make sense. Inspection details are especially useful after
manual imports, subtitle downloads, or track edits.

When a status badge looks surprising, trust the detailed track list first. It
shows what the app detected and gives you the clues needed to adjust the file,
profile, or language aliases.
