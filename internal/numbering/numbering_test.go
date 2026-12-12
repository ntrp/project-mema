package numbering_test

import (
	"testing"

	"github.com/google/uuid"

	"media-manager/internal/numbering"
	"media-manager/internal/storage"
)

func TestEffectiveNumbersPrecedenceAndReverseLookup(t *testing.T) {
	season, episode, other := uuid.New(), uuid.New(), uuid.New()
	s, e, a, b := int32(0), int32(1), int32(20), int32(3)
	strategy, primary := "manual", "tvdb"
	item := storage.MediaItem{Type: "serie", ContentKind: "anime", NumberingStrategy: &strategy, ExternalProvider: &primary,
		MediaMetadataSnapshot: storage.MediaMetadataSnapshot{Seasons: []storage.MediaSeason{{
			ID: &season, SeasonNumber: s, Episodes: []storage.MediaEpisode{{ID: &episode, EpisodeNumber: e}, {ID: &other, EpisodeNumber: 2}},
		}}},
		EpisodeNumbering: []storage.MediaEpisodeNumbering{
			{EpisodeID: episode, ProviderName: "tmdb", SeasonNumber: &e, EpisodeNumber: &e},
			{EpisodeID: episode, ProviderName: "tvdb", SeasonNumber: &e, EpisodeNumber: &b},
			{EpisodeID: episode, ProviderName: "anidb", AbsoluteNumber: &a},
		},
	}
	if !item.ManualNumbering() {
		t.Fatal("expected manual series")
	}
	if sid, eid := item.Numbering().LibraryIDs(&s, &e); sid == nil || *sid != season || eid == nil || *eid != episode {
		t.Fatal("missing library episode")
	}
	n := item.Numbering().Resolve(nil, nil, &s, &e)
	if n.Source != "provider" || n.ProviderName != "tvdb" || *n.EpisodeNumber != 3 {
		t.Fatalf("primary fallback %+v", n)
	}
	item.ExternalProvider = nil
	if _, id := item.Numbering().EffectiveIDs(nil, &a); id == nil || *id != episode {
		t.Fatal("expected AniDB fallback")
	}
	item.EpisodeNumberOverrides = []storage.EpisodeNumberOverride{{SeasonID: season, EpisodeID: episode, SeasonNumber: &s, EpisodeNumber: &b}}
	idx := item.Numbering()
	if n := idx.Resolve(&season, &episode, nil, &a); n.Source != "local" || n.SeasonNumber == nil || *n.SeasonNumber != 0 {
		t.Fatalf("expected local special %+v", n)
	}
	if _, id := idx.EffectiveIDs(nil, &a); id != nil {
		t.Fatal("superseded provider number matched")
	}
	if _, id := idx.EffectiveIDs(&s, &b); id == nil || *id != episode {
		t.Fatal("missing local reverse lookup")
	}
	strategy = "anidb_absolute"
	if item.ManualNumbering() || item.Numbering().Resolve(&season, &episode, nil, nil).ProviderName != "anidb" {
		t.Fatal("inactive override affected the provider strategy")
	}
	strategy = "manual"
	item.EpisodeNumberOverrides = append(item.EpisodeNumberOverrides, storage.EpisodeNumberOverride{SeasonID: season, EpisodeID: other, SeasonNumber: &s, EpisodeNumber: &b})
	if _, id := item.Numbering().EffectiveIDs(&s, &b); id != nil {
		t.Fatal("ambiguous number must not select an arbitrary episode")
	}
	item.EpisodeNumberOverrides = nil
	item.EpisodeNumbering = nil
	n = item.Numbering().Resolve(&season, &episode, &b, &a)
	if n.Source != "library" || *n.SeasonNumber != s || *n.EpisodeNumber != e {
		t.Fatal("stored request must not override library fallback")
	}
}

func TestNumberingIgnoresIncompleteAndCrossSeasonFacts(t *testing.T) {
	idx := numbering.New("manual", "")
	sid, wrong, eid := uuid.New(), uuid.New(), uuid.New()
	n := int32(4)
	idx.AddEpisode(&sid, &eid, 1, 1)
	idx.AddFact(&wrong, eid, numbering.Number{Source: "local", AbsoluteNumber: &n})
	idx.AddFact(&sid, eid, numbering.Number{Source: "local", SeasonNumber: &n})
	idx.AddFact(&sid, eid, numbering.Number{Source: "local", AbsoluteNumber: &n, SeasonNumber: &n})
	if _, id := idx.EffectiveIDs(nil, &n); id != nil {
		t.Fatal("invalid provider data became effective")
	}
	if _, id := idx.EffectiveIDs(nil, nil); id != nil {
		t.Fatal("no episode given")
	}
}
