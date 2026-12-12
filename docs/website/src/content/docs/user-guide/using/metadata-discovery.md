---
title: Metadata And Discovery
description: Configure metadata providers and use them to find media.
---

Metadata is what turns a file name or search term into a real media item with a
title, year, poster, overview, seasons, episodes, cast, crew, and related media.

Media Manager currently exposes TMDB and TVDB as the main metadata providers in
Settings. You can enable either one or both. Provider priority decides which
provider is preferred when more than one can answer a request.

## Choosing Providers

TMDB is a good default for movies, collections, people, posters, and general
discovery. TVDB is useful when you care about series and episode structure.

For most setups, enable both. Keep the base URLs at their defaults unless you
use a proxy or a compatible hosted endpoint. Add the credentials each provider
requires, save, and test from the provider card.

If a provider test fails, fix that before continuing. A broken metadata provider
can make search, discovery, metadata refresh, and library matching feel broken
even when the rest of the app is healthy.

## Discovery

Discovery is the browsing area for finding new media. It uses enabled metadata
providers to show results, details, cast, crew, related media, recommendations,
collections, seasons, and episodes.

When you add something from discovery, you choose the library destination,
profile, monitoring behavior, and other media settings. That choice creates the
local media item that later search, downloads, imports, and profile checks work
against.

## Refreshing Metadata

Metadata can change after an item is added. Posters may be updated, episode
lists may be corrected, or a title may receive better translations. Use metadata
refresh from the media item when the local details look stale.

Refreshing metadata updates the descriptive information. It does not replace
your local file by itself and it does not change your library folders or profile
choices unless you edit those media settings.

## Managing Anime Aliases

Open an anime movie or series and find **Anime aliases** below the overview.
Everyone with access to the item can see each title, its kind, language, source,
and whether it is enabled. Administrators can change aliases for the whole library.

Use **Add alias** when releases use another name for the same title. Enter the
title, choose a kind such as **Release title**, optionally enter a language, and
select **Save alias**. A title needs at least one letter or number. Local titles
that differ only in case, spaces, or punctuation count as duplicates on that item.
You can edit a local alias or delete it after confirming in the dialog.

Use **Disable** to keep an alias visible while excluding it from release queries
and candidate matching. **Enable** restores it. The primary media title remains
available for searches. Provider titles are read-only, so you can disable an
inaccurate title and add a local correction. Both choices survive a metadata refresh.

## Reviewing Anime Providers

Open an anime movie or series and choose **Provider review**. The numbers next
to **Identity**, **Aliases** and **Episodes** count fields where stored sources
disagree. A missing value or a difference in title punctuation alone does not
count as a conflict. Each provider has its own ID system, so two different IDs
are only a conflict when they belong to the same provider.

Under **Identity**, compare the title, dates, year and artwork. An administrator
can choose **Use source** and confirm the change. For example, you can keep TMDB
as the primary provider and choose AniList for the year. **Library choice**
marks the saved source. A refresh keeps that choice and can pick up updates
from the chosen source. The original provider values remain available for review.

**Aliases** compares enabled provider titles of the same kind and language.
Use **Anime aliases** on the item page to change which titles participate.

For a series, **Episodes** lists stored numbers for each linked episode.
Choose a **Numbering strategy** and confirm **Apply strategy** to change the
series-wide setting.

## Overriding Anime Episode Numbers

On an anime series page, expand the season under **Files**. Each episode shows
the number Mema uses alongside the stored provider numbers. Administrators can
choose **Add override** or **Edit override** and save one of two formats.

- Use **Season and episode** for a split season or special. Season zero is
  valid and the episode number starts at one.
- Use **Absolute number** for releases numbered continuously across seasons.
  For instance, an episode listed as S02E01 in your library might be released
  as E013. Enter 13 as its absolute number and add an optional note.

Select **Save override**. To use the saved numbers, open **Provider review**,
go to **Episodes** and set the series strategy to **Manual numbering**.
You can prepare overrides before activating them. Changing strategies keeps
your saved overrides.

With manual numbering active, release searches, matching and imports use the
local number first. If an episode has no override, Mema looks for a number
from the primary provider, then considers AniDB absolute numbering and seasonal
numbers from TMDB or TVDB. The library number is the fallback when no provider
has a usable number. The episode stays linked to its original place in the library.

Choose **Clear override** and confirm to remove a saved number and its note.
Provider facts stay intact, and metadata refreshes preserve your local choices.

## Search And Matching

Search uses metadata providers to turn a title query into selectable media
results. Library import also uses metadata when it needs help matching a file to
a known title.

If searches return the wrong title, check the provider choice, year, media type,
and language aliases. If searches return no results, test the provider first,
then try a simpler title.
