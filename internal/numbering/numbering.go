// Package numbering resolves release coordinates without changing library identities.
package numbering

import "github.com/google/uuid"

type Number struct {
	SeasonNumber, EpisodeNumber, AbsoluteNumber *int32
	Source, ProviderName                        string
}

type address struct {
	season, episode int32
	absolute        bool
}

type entry struct {
	seasonID, episodeID *uuid.UUID
	value               Number
	priority            int
}

type Index struct {
	strategy, primary string
	library           map[address]*entry
	episodes          map[uuid.UUID]*entry
	effective         map[address]*entry
}

func New(strategy, primary string) *Index {
	return &Index{strategy: strategy, primary: primary, library: map[address]*entry{}, episodes: map[uuid.UUID]*entry{}}
}

func (idx *Index) AddEpisode(seasonID, episodeID *uuid.UUID, season, episode int32) {
	if episodeID == nil {
		return
	}
	e := &entry{seasonID: seasonID, episodeID: episodeID, value: Number{SeasonNumber: &season, EpisodeNumber: &episode, Source: "library"}}
	idx.library[address{season: season, episode: episode}] = e
	idx.episodes[*episodeID] = e
	idx.effective = nil
}

// A manual series can have more than one provider, but never combines
// coordinates from different records. Prefer its primary provider, then
// AniDB absolute numbering, TMDB and TVDB in that order.
func (idx *Index) AddFact(seasonID *uuid.UUID, episodeID uuid.UUID, n Number) {
	if n.AbsoluteNumber != nil {
		if *n.AbsoluteNumber <= 0 || n.SeasonNumber != nil || n.EpisodeNumber != nil {
			return
		}
	} else if n.SeasonNumber == nil || *n.SeasonNumber < 0 || n.EpisodeNumber == nil || *n.EpisodeNumber <= 0 {
		return
	}
	rank := idx.priority(n)
	if rank == 0 {
		return
	}
	e := idx.episodes[episodeID]
	if e == nil {
		e = &entry{seasonID: seasonID, episodeID: &episodeID}
		idx.episodes[episodeID] = e
	}
	if e.seasonID != nil && seasonID != nil && *e.seasonID != *seasonID {
		return
	}
	if rank > e.priority {
		e.value, e.priority = n, rank
		idx.effective = nil
	}
}

func (idx *Index) priority(n Number) int {
	if n.Source == "local" {
		if idx.strategy == "manual" {
			return 10
		}
		return 0
	}
	scheme := "season_episode"
	if n.AbsoluteNumber != nil {
		scheme = "absolute"
	}
	if idx.strategy != "manual" {
		if idx.strategy == n.ProviderName+"_"+scheme {
			return 1
		}
		return 0
	}
	rank := 1
	switch n.ProviderName + "_" + scheme {
	case "anidb_absolute":
		rank = 4
	case "tmdb_season_episode":
		rank = 3
	case "tvdb_season_episode":
		rank = 2
	}
	if n.ProviderName == idx.primary {
		rank += 4
	}
	return rank
}

func (idx *Index) Resolve(seasonID, episodeID *uuid.UUID, season, episode *int32) Number {
	if episodeID == nil {
		_, episodeID = idx.LibraryIDs(season, episode)
	}
	if episodeID != nil {
		e := idx.episodes[*episodeID]
		if e != nil && (seasonID == nil || e.seasonID == nil || *seasonID == *e.seasonID) {
			return e.value
		}
	}
	return Number{SeasonNumber: season, EpisodeNumber: episode, Source: "library"}
}

func (idx *Index) LibraryIDs(season, episode *int32) (*uuid.UUID, *uuid.UUID) {
	if season != nil && episode != nil {
		if e := idx.library[address{season: *season, episode: *episode}]; e != nil {
			return e.seasonID, e.episodeID
		}
	}
	return nil, nil
}

// EffectiveIDs resolves a file or release back to an episode. A deliberate
// override beats a fallback at the same address. Never guess on a tied match.
func (idx *Index) EffectiveIDs(season, episode *int32) (*uuid.UUID, *uuid.UUID) {
	if episode == nil {
		return nil, nil
	}
	if idx.effective == nil {
		idx.effective = map[address]*entry{}
		for _, e := range idx.episodes {
			n := e.value
			key := address{absolute: n.AbsoluteNumber != nil}
			if key.absolute {
				key.episode = *n.AbsoluteNumber
			} else {
				key.season, key.episode = *n.SeasonNumber, *n.EpisodeNumber
			}
			old := idx.effective[key]
			if old == nil || old.priority < e.priority {
				idx.effective[key] = e
			} else if old.priority == e.priority {
				idx.effective[key] = &entry{priority: e.priority}
			}
		}
	}
	key := address{absolute: season == nil, episode: *episode}
	if season != nil {
		key.season = *season
	}
	if e := idx.effective[key]; e != nil {
		return e.seasonID, e.episodeID
	}
	return nil, nil
}
