package newznab

import (
	"fmt"
	"net/http/httptest"
	"testing"

	"github.com/Will-Luck/iplayer-arr/internal/bbc"
	"github.com/Will-Luck/iplayer-arr/internal/store"
)

// GitHub #61. iPlayer names each series of Strike by its story and gives
// it no number ("The Running Grave: Episode 1"), so every series went out
// as Series 1, and TheTVDB, which titles them all "Episode N", bore out
// only the real Series 1. The rest were left out as another episode's
// number. The data is iPlayer's and TheTVDB's (319742) of 2026-12-15.

var gh61StrikeTVDB = []TVDBEpisode{
	{Season: 0, Episode: 1, Title: "Cuckoo's Calling: A Look Inside", AirDate: "2018-05-22"},
	{Season: 0, Episode: 2, Title: "The Silkworm: A Look Inside", AirDate: "2018-06-19"},
	{Season: 0, Episode: 3, Title: "Career of Evil: A Look Inside", AirDate: "2018-07-03"},
	{Season: 1, Episode: 1, Title: "Episode 1", AirDate: "2017-08-27"},
	{Season: 1, Episode: 2, Title: "Episode 2", AirDate: "2017-08-28"},
	{Season: 1, Episode: 3, Title: "Episode 3", AirDate: "2017-09-03"},
	{Season: 2, Episode: 1, Title: "Episode 1", AirDate: "2017-09-10"},
	{Season: 2, Episode: 2, Title: "Episode 2", AirDate: "2017-09-17"},
	{Season: 3, Episode: 1, Title: "Episode 1", AirDate: "2018-02-25"},
	{Season: 3, Episode: 2, Title: "Episode 2", AirDate: "2018-03-04"},
	{Season: 4, Episode: 1, Title: "Episode 1", AirDate: "2020-08-30"},
	{Season: 4, Episode: 2, Title: "Episode 2", AirDate: "2020-08-31"},
	{Season: 4, Episode: 3, Title: "Episode 3", AirDate: "2020-09-06"},
	{Season: 4, Episode: 4, Title: "Episode 4", AirDate: "2020-09-13"},
	{Season: 5, Episode: 1, Title: "Episode 1", AirDate: "2022-12-11"},
	{Season: 5, Episode: 2, Title: "Episode 2", AirDate: "2022-12-12"},
	{Season: 5, Episode: 3, Title: "Episode 3", AirDate: "2022-12-18"},
	{Season: 5, Episode: 4, Title: "Episode 4", AirDate: "2022-12-19"},
	{Season: 6, Episode: 1, Title: "Episode 1", AirDate: "2024-12-16"},
	{Season: 6, Episode: 2, Title: "Episode 2", AirDate: "2024-12-17"},
	{Season: 6, Episode: 3, Title: "Episode 3", AirDate: "2024-12-23"},
	{Season: 6, Episode: 4, Title: "Episode 4", AirDate: "2024-12-24"},
	{Season: 7, Episode: 1, Title: "Episode 1", AirDate: "2026-12-06"},
	{Season: 7, Episode: 2, Title: "Episode 2", AirDate: "2026-12-07"},
	{Season: 7, Episode: 3, Title: "Episode 3", AirDate: "2026-12-13"},
	{Season: 7, Episode: 4, Title: "Episode 4", AirDate: "2026-12-14"},
	{Season: 7, Episode: 5, Title: "Episode 5", AirDate: "2026-12-15"},
}

// gh61StrikeIBL is iPlayer's listing of the Strike brand (b093ypxy), in
// iBL's order. iPlayer dates a box set by its release, so the later
// episodes of a series are dated before TheTVDB's broadcast dates.
var gh61StrikeIBL = []struct {
	pid, subtitle string
	n             int
	airDate, want string
}{
	{"m0032w3w", "The Running Grave: Episode 5", 5, "2026-12-13", "S07E05"},
	{"m0032w3v", "The Running Grave: Episode 4", 4, "2026-12-13", "S07E04"},
	{"m0032w3s", "The Running Grave: Episode 3", 3, "2026-12-13", "S07E03"},
	{"m0032w3q", "The Running Grave: Episode 2", 2, "2026-12-06", "S07E02"},
	{"m0032w3k", "The Running Grave: Episode 1", 1, "2026-12-06", "S07E01"},
	{"m0025yds", "The Ink Black Heart: Episode 4", 4, "2024-12-16", "S06E04"},
	{"m0025ydp", "The Ink Black Heart: Episode 3", 3, "2024-12-16", "S06E03"},
	{"m0025ydn", "The Ink Black Heart: Episode 2", 2, "2024-12-16", "S06E02"},
	{"m0025ydg", "The Ink Black Heart: Episode 1", 1, "2024-12-16", "S06E01"},
	{"p0dgscjt", "Troubled Blood: Episode 4", 4, "2022-12-11", "S05E04"},
	{"p0dgsc67", "Troubled Blood: Episode 3", 3, "2022-12-11", "S05E03"},
	{"p0dgsbdl", "Troubled Blood: Episode 2", 2, "2022-12-11", "S05E02"},
	{"p0dgs8y7", "Troubled Blood: Episode 1", 1, "2022-12-11", "S05E01"},
	{"m000mn4q", "Lethal White: Episode 4", 4, "2020-09-13", "S04E04"},
	{"m000mg1h", "Lethal White: Episode 3", 3, "2020-09-06", "S04E03"},
	{"m000m7wn", "Lethal White: Episode 2", 2, "2020-08-31", "S04E02"},
	{"m000m82m", "Lethal White: Episode 1", 1, "2020-08-30", "S04E01"},
	{"b09vg9xb", "Career of Evil: Episode 2", 2, "2018-03-04", "S03E02"},
	{"b09trvpn", "Career of Evil: Episode 1", 1, "2018-02-25", "S03E01"},
	{"b09608pv", "The Silkworm: Episode 2", 2, "2017-09-17", "S02E02"},
	{"b0959ppk", "The Silkworm: Episode 1", 1, "2017-09-10", "S02E01"},
	{"b094kxgj", "The Cuckoo's Calling: Episode 3", 3, "2017-09-03", "S01E03"},
	{"b093vg07", "The Cuckoo's Calling: Episode 2", 2, "2017-08-28", "S01E02"},
	{"b093vftv", "The Cuckoo's Calling: Episode 1", 1, "2017-08-27", "S01E01"},
}

func gh61StrikeResults() []bbc.IBLResult {
	var out []bbc.IBLResult
	for _, e := range gh61StrikeIBL {
		out = append(out, bbc.IBLResult{PID: e.pid, Title: "Strike", Subtitle: e.subtitle, EpisodeNum: e.n, Position: e.n, AirDate: e.airDate})
	}
	return out
}

// gh61Number is the number p goes out with after numberFromTVDB: its
// SxxEyy, or "out" when it is left out as contradicted.
func gh61Number(p *store.Programme) string {
	if p.TVDBContradicted {
		return "out"
	}
	return fmt.Sprintf("S%02dE%02d", p.Series, p.EpisodeNum)
}

func TestGH61_TitledSeriesTakeTheirTVDBSeason(t *testing.T) {
	all := func(*store.Programme) bool { return true }
	var progs []*store.Programme
	for _, r := range gh61StrikeResults() {
		progs = append(progs, IBLResultToProgramme(r))
	}
	newTVDBIndex(gh61StrikeTVDB).numberFromTVDB(progs, all, all)
	for i, e := range gh61StrikeIBL {
		if got := gh61Number(progs[i]); got != e.want {
			t.Errorf("%s %q: %s, want %s", e.pid, e.subtitle, got, e.want)
		}
	}
}

// The RSS feed carries a new episode on its own, without the rest of its
// series.
func TestGH61_LoneEpisodeOfATitledSeries(t *testing.T) {
	all := func(*store.Programme) bool { return true }
	p := IBLResultToProgramme(bbc.IBLResult{PID: "m0032w3k", Title: "Strike", Subtitle: "The Running Grave: Episode 1", EpisodeNum: 1, Position: 1, AirDate: "2026-12-06"})
	newTVDBIndex(gh61StrikeTVDB).numberFromTVDB([]*store.Programme{p}, all, all)
	if got := gh61Number(p); got != "S07E01" {
		t.Errorf("numbered %s, want S07E01", got)
	}
}

func TestGH61_TitledSeriesNotGuessed(t *testing.T) {
	all := func(*store.Programme) bool { return true }
	prog := func(pid, subtitle string, n int, airDate string) *store.Programme {
		return IBLResultToProgramme(bbc.IBLResult{PID: pid, Title: "Show", Subtitle: subtitle, EpisodeNum: n, Position: n, AirDate: airDate})
	}
	cases := []struct {
		name  string
		eps   []TVDBEpisode
		progs []*store.Programme
		want  []string
	}{
		{
			// A repeat, or another show of the name: no season was on air.
			"no season near its dates",
			gh61StrikeTVDB,
			[]*store.Programme{prog("x0000061", "The Hallmarked Man: Episode 1", 1, "2028-12-03")},
			[]string{"out"},
		},
		{
			// A story within a season is numbered from 1 too. Its episodes
			// fall on other dates than the season's first ones.
			"a story in the middle of a season",
			[]TVDBEpisode{
				{Season: 1, Episode: 1, Title: "Gas", AirDate: "1986-09-06"},
				{Season: 1, Episode: 2, Title: "Hide and Seek", AirDate: "1986-09-13"},
				{Season: 40, Episode: 1, Title: "Episode 1", AirDate: "2025-12-27"},
				{Season: 40, Episode: 2, Title: "Episode 2", AirDate: "2026-01-03"},
				{Season: 40, Episode: 17, Title: "Episode 17", AirDate: "2026-04-25"},
				{Season: 40, Episode: 18, Title: "Episode 18", AirDate: "2026-05-02"},
			},
			[]*store.Programme{
				prog("m002vqlh", "Lethal Legacy: Episode 1", 1, "2026-04-25"),
				prog("x0000062", "Lethal Legacy: Episode 2", 2, "2026-05-02"),
			},
			[]string{"out", "out"},
		},
		{
			// Hey Duggee's Squirrel Club is a spin-off, released in one go
			// while Series 5 was on air. None of it is dated near the
			// Series 5 episode of its number. (TheTVDB 289541; the first
			// date is the season's first on TheTVDB.)
			"a spin-off released during a season",
			[]TVDBEpisode{
				{Season: 1, Episode: 11, Title: "The Rescue Badge", AirDate: "2015-01-26"},
				{Season: 1, Episode: 12, Title: "The Super Squirrel Badge", AirDate: "2015-01-27"},
				{Season: 5, Episode: 1, Title: "The Friendship Badge", AirDate: "2025-03-03"},
				{Season: 5, Episode: 11, Title: "The Cheerleading Badge", AirDate: "2025-09-15"},
				{Season: 5, Episode: 12, Title: "The Waiting Badge", AirDate: "2025-09-16"},
			},
			[]*store.Programme{
				prog("m002c63x", "Hey Duggee's Squirrel Club: 11. Stick Time", 11, "2025-05-12"),
				prog("m002c68y", "Hey Duggee's Squirrel Club: 12. Calm Down", 12, "2025-05-12"),
			},
			[]string{"out", "out"},
		},
		{
			// One Piece's East Blue episodes are Season 1 by their titles.
			// iPlayer released them while Season 22 was on air, one on the
			// day of the Season 22 episode of its number. It takes Season
			// 1 by its title, and the rest of the label does not ride to
			// Season 22 with it.
			"a titled series its titles put in another season",
			[]TVDBEpisode{
				{Season: 1, Episode: 30, Title: "Set Sail! The Seafaring Cook Sets off With Luffy!", AirDate: "2000-07-12"},
				{Season: 1, Episode: 55, Title: "A Wondrous Creature! Apis's Secret and the Legendary Island", AirDate: "2001-01-24"},
				{Season: 22, Episode: 1, Title: "A New Emperor! Buggy the Star Clown!", AirDate: "2024-01-07"},
				{Season: 22, Episode: 30, Title: "The Secret of the Egghead", AirDate: "2024-09-01"},
				{Season: 22, Episode: 55, Title: "An Admired Hero - The Warrior of Liberation Who Saves Bonney", AirDate: "2025-08-17"},
			},
			[]*store.Programme{
				prog("x0000069", "East Blue (1-61): 30. Set Sail! The Seafaring Cook Sets off With Luffy!", 30, "2024-09-01"),
				prog("m0021y6d", "East Blue (1-61): 55. Miraculous Creature! Api's Secret and the Legendary Island!", 55, "2024-09-01"),
			},
			[]string{"S01E30", "out"},
		},
		{
			// A repeat is dated after the season's episode of its number.
			"dated after its episode",
			gh61StrikeTVDB,
			[]*store.Programme{prog("x0000067", "Lethal White: Episode 1", 1, "2020-09-02")},
			[]string{"out"},
		},
		{
			// An episode of a special is not an episode of a season.
			"a special",
			gh61StrikeTVDB,
			[]*store.Programme{prog("x0000068", "Christmas Special: Episode 1", 1, "2026-12-06")},
			[]string{"out"},
		},
		{
			// Two seasons that start in the same days both fit.
			"two seasons fit",
			[]TVDBEpisode{
				{Season: 1, Episode: 1, Title: "Episode 1", AirDate: "2010-01-01"},
				{Season: 2, Episode: 1, Title: "Episode 1", AirDate: "2020-03-01"},
				{Season: 2, Episode: 2, Title: "Episode 2", AirDate: "2020-03-08"},
				{Season: 3, Episode: 1, Title: "Episode 1", AirDate: "2020-03-03"},
			},
			[]*store.Programme{
				prog("x0000063", "The Sequel: Episode 1", 1, "2020-03-02"),
				prog("x0000070", "The Sequel: Episode 2", 2, "2020-03-08"),
			},
			[]string{"out", "S01E02"},
		},
		{
			// TheTVDB does not list the newest episode yet. The others
			// take the season; it keeps the number it had.
			"the season has fewer episodes",
			[]TVDBEpisode{
				{Season: 1, Episode: 1, Title: "Episode 1", AirDate: "2010-01-01"},
				{Season: 2, Episode: 1, Title: "Episode 1", AirDate: "2020-03-01"},
				{Season: 2, Episode: 2, Title: "Episode 2", AirDate: "2020-03-08"},
			},
			[]*store.Programme{
				prog("x0000064", "The Sequel: Episode 1", 1, "2020-03-01"),
				prog("x0000065", "The Sequel: Episode 2", 2, "2020-03-08"),
				prog("x0000066", "The Sequel: Episode 3", 3, "2020-03-15"),
			},
			[]string{"S02E01", "S02E02", "S01E03"},
		},
	}
	for _, c := range cases {
		newTVDBIndex(c.eps).numberFromTVDB(c.progs, all, all)
		for i, p := range c.progs {
			if got := gh61Number(p); got != c.want[i] {
				t.Errorf("%s: %s %q: %s, want %s", c.name, p.PID, p.Episode, got, c.want[i])
			}
		}
	}
}

// The reporter's search: Sonarr asks for Strike S07E01 by tvdbid.
func TestGH61_SearchFindsTheTitledSeries(t *testing.T) {
	h := NewHandler(nil, newTestStore(t), nil, nil)
	h.SetEpisodeSource(fixedEpisodes(gh61StrikeTVDB))
	search := func(season, ep int) map[string]string {
		req := httptest.NewRequest("GET", "/newznab/api?t=tvsearch", nil)
		w := httptest.NewRecorder()
		h.writeResultsRSS(w, req, gh61StrikeResults(), []string{"Strike"}, season, ep, "", "Strike", 2017, "319742", "Strike", false, 0)
		return gh60Numbers(t, gh58ParseItems(t, w.Body.Bytes()))
	}
	gh60Check(t, search(7, 1), map[string]string{"m0032w3k": "S07E01"})
	gh60Check(t, search(1, 1), map[string]string{"b093vftv": "S01E01"})
	gh60Check(t, search(5, 0), map[string]string{
		"p0dgs8y7": "S05E01", "p0dgsbdl": "S05E02", "p0dgsc67": "S05E03", "p0dgscjt": "S05E04",
	})
	want := map[string]string{}
	for _, e := range gh61StrikeIBL {
		want[e.pid] = e.want
	}
	gh60Check(t, search(noSeasonFilter, 0), want)
}

// The RSS feed, which Sonarr grabs new episodes from, numbers them from
// the series Sonarr has searched before. Episode 5 is dated with the box
// set's second release, two days before TheTVDB's date for it.
func TestGH61_BrowseFeedNumbersTheTitledSeries(t *testing.T) {
	ibl := gh60BrowseIBL(t, nil,
		`{"id":"m0032w3w","type":"episode","title":"Strike","subtitle":"The Running Grave: Episode 5","release_date":"13 Dec 2026","parent_position":5}`,
	)
	st := newTestStore(t)
	if err := st.PutSeriesMapping(&store.SeriesMapping{TVDBId: "319742", ShowName: "Strike", Year: 2017}); err != nil {
		t.Fatal(err)
	}
	h := NewHandler(ibl, st, nil, nil)
	h.SetEpisodeSource(episodesByID{"319742": gh61StrikeTVDB})
	gh60CheckItems(t, gh58Serve(t, h, "t=tvsearch"), map[string]gh60Want{
		"m0032w3w": {"Strike.S07E05.", "319742"},
	})
}

func gh61Prog(pid, subtitle string, n int, airDate string) *store.Programme {
	return IBLResultToProgramme(bbc.IBLResult{PID: pid, Title: "Strike", Subtitle: subtitle, EpisodeNum: n, Position: n, AirDate: airDate})
}

func gh61Check(t *testing.T, name string, eps []TVDBEpisode, progs []*store.Programme, want []string) {
	t.Helper()
	all := func(*store.Programme) bool { return true }
	newTVDBIndex(eps).numberFromTVDB(progs, all, all)
	for i, p := range progs {
		if got := gh61Number(p); got != want[i] {
			t.Errorf("%s: %s %q: %s, want %s", name, p.PID, p.Episode, got, want[i])
		}
	}
}

// One label whose episodes are anchored in two seasons has no season.
func TestGH61_LabelInTwoSeasons(t *testing.T) {
	gh61Check(t, "label in two seasons", gh61StrikeTVDB, []*store.Programme{
		gh61Prog("x0000071", "Highlights: Episode 1", 1, "2017-09-10"),
		gh61Prog("x0000072", "Highlights: Episode 2", 2, "2018-03-04"),
	}, []string{"out", "out"})
}

// Two stories released as one box set on the season's first
// date. Neither knows which half of the season it is.
func TestGH61_TwoStoriesOneSeason(t *testing.T) {
	eps := []TVDBEpisode{
		{Season: 1, Episode: 1, Title: "Episode 1", AirDate: "2015-01-04"},
		{Season: 1, Episode: 2, Title: "Episode 2", AirDate: "2015-01-11"},
		{Season: 2, Episode: 1, Title: "Episode 1", AirDate: "2020-03-01"},
		{Season: 2, Episode: 2, Title: "Episode 2", AirDate: "2020-03-08"},
		{Season: 2, Episode: 3, Title: "Episode 3", AirDate: "2020-03-15"},
		{Season: 2, Episode: 4, Title: "Episode 4", AirDate: "2020-03-22"},
	}
	gh61Check(t, "two stories", eps, []*store.Programme{
		gh61Prog("x0000073", "The First Story: Episode 1", 1, "2020-03-01"),
		gh61Prog("x0000074", "The First Story: Episode 2", 2, "2020-03-01"),
		gh61Prog("x0000075", "The Second Story: Episode 1", 1, "2020-03-01"),
		gh61Prog("x0000076", "The Second Story: Episode 2", 2, "2020-03-01"),
	}, []string{"out", "out", "out", "out"})
}

// A titled extra shown on the day of the special of its number.
func TestGH61_NotASpecialByNumber(t *testing.T) {
	gh61Check(t, "S00 by number", gh61StrikeTVDB, []*store.Programme{
		gh61Prog("x0000077", "Behind the Story: Episode 3", 3, "2018-07-03"),
	}, []string{"out"})
}

// The box set goes up the evening before the first broadcast.
func TestGH61_BoxSetTheDayBefore(t *testing.T) {
	gh61Check(t, "day before", gh61StrikeTVDB, []*store.Programme{
		gh61Prog("m0032w3k", "The Running Grave: Episode 1", 1, "2026-12-05"),
		gh61Prog("m0032w3q", "The Running Grave: Episode 2", 2, "2026-12-05"),
	}, []string{"S07E01", "S07E02"})
}

// A part of a story under a further label has no titled series.
func TestGH61_FurtherLabel(t *testing.T) {
	gh61Check(t, "further label", gh61StrikeTVDB, []*store.Programme{
		gh61Prog("x0000078", "Extras: Career of Evil: Episode 1", 1, "2018-02-25"),
	}, []string{"out"})
}

// A signed version listed on its own is left to the version it is of.
func TestGH61_SignedAlone(t *testing.T) {
	gh61Check(t, "signed alone", gh61StrikeTVDB, []*store.Programme{
		gh61Prog("x0000079", "The Running Grave: Episode 1 - Signed", 1, "2026-12-06"),
	}, []string{"out"})
}

// The own number stands only when the titled season is the programme's own: Series 2
// starts two days after Series 1's second episode.
func TestGH61_NearOwnNumberOtherSeason(t *testing.T) {
	eps := []TVDBEpisode{
		{Season: 1, Episode: 1, Title: "Episode 1", AirDate: "2020-01-01"},
		{Season: 1, Episode: 2, Title: "Episode 2", AirDate: "2020-01-08"},
		{Season: 2, Episode: 1, Title: "Episode 1", AirDate: "2020-01-10"},
		{Season: 2, Episode: 2, Title: "Episode 2", AirDate: "2020-01-17"},
	}
	gh61Check(t, "near own", eps, []*store.Programme{
		gh61Prog("x0000080", "The Sequel: Episode 1", 1, "2020-01-10"),
		gh61Prog("x0000081", "The Sequel: Episode 2", 2, "2020-01-10"),
	}, []string{"S02E01", "S02E02"})
}

// A near own number is not renumbered (TVDBNumbered stays false).
func TestGH61_NearOwnNumberNotTVDBNumbered(t *testing.T) {
	all := func(*store.Programme) bool { return true }
	p := &store.Programme{PID: "x0000040", Name: "Show", Episode: "Learning Curve: Episode 3", Series: 1, SeriesAssumed: true, EpisodeNum: 3, AirDate: "1986-09-14"}
	newTVDBIndex([]TVDBEpisode{
		{Season: 1, Episode: 1, Title: "Gas", AirDate: "1986-09-06"},
		{Season: 1, Episode: 3, Title: "Episode 3", AirDate: "1986-09-20"},
	}).numberFromTVDB([]*store.Programme{p}, all, all)
	if got := gitea104Outcome(p); got != "" {
		t.Errorf("gave %q, want \"\"", got)
	}
}

// Real data: One Piece (TheTVDB 81797). The arc label numbers episodes
// absolutely; East Blue 55's title differs from TheTVDB's by "Api's" /
// "Apis's", so only the titled-season fallback can claim it, and it must
// not take S22E55 from Egghead 1140, whose title TheTVDB has at S22E55.
func TestGH61_OnePieceArcLabelDoesNotStealAByTitleNumber(t *testing.T) {
	eps := []TVDBEpisode{
		{Season: 4, Episode: 8, Title: "Miraculous Creature! Apis's Secret and the Legendary Island!", AirDate: "2001-01-24"},
		{Season: 4, Episode: 9, Title: "Eric Attacks! Great Escape from Warship Island!", AirDate: "2001-01-31"},
		{Season: 22, Episode: 1, Title: "A New Emperor! Buggy the Genius Jester!", AirDate: "2023-12-03"},
		{Season: 22, Episode: 31, Title: "Let's Go Get It! Buggy's Big Declaration", AirDate: "2024-08-18"},
		{Season: 22, Episode: 55, Title: "An Admired Hero - The Warrior of Liberation Who Saves Bonney", AirDate: "2025-08-17"},
		{Season: 22, Episode: 56, Title: "Reliable Reinforcements! Dorry and Brogy Arrive!", AirDate: "2025-08-24"},
		{Season: 22, Episode: 68, Title: "The Upheaval of an Era! The Color of the Supreme King That Leads Luffy", AirDate: "2025-12-14"},
	}
	all := func(*store.Programme) bool { return true }
	mk := func(pid, sub string, n int, d string) *store.Programme {
		return IBLResultToProgramme(bbc.IBLResult{PID: pid, Title: "One Piece", Subtitle: sub, EpisodeNum: n, Position: n, AirDate: d})
	}
	progs := []*store.Programme{
		mk("m0021y6d", "East Blue (1-61): 55. Miraculous Creature! Api's Secret and the Legendary Island! ", 55, "2024-09-01"),
		mk("m0021y6c", "East Blue (1-61): 56. Eric Attacks! Great Escape From Warship Island! ", 56, "2024-09-01"),
		mk("m002z9tk", "Egghead (1089-1155): 1140. An Admired Hero - The Warrior of Liberation Who Saves Bonney", 1140, "2025-12-15"),
		mk("m002z9tn", "Egghead (1089-1155): 1141. Reliable Reinforcements! Dorry and Brogy Arrive!", 1141, "2025-12-15"),
		mk("m002z9vf", "Egghead (1089-1155): 1153. The Upheaval of an Era! The Color of the Supreme King That Leads Luffy", 1153, "2025-12-15"),
	}
	newTVDBIndex(eps).numberFromTVDB(progs, all, all)
	if got := gh61Number(progs[2]); got != "S22E55" {
		t.Errorf("Egghead 1140: %s, want S22E55", got)
	}
	if got := gh61Number(progs[0]); got == "S22E55" {
		t.Errorf("East Blue 55 took S22E55")
	}
}

// Real data: Hey Duggee (TheTVDB 289541). Three of the 26 "Squirrel Club"
// episodes fall in Season 5's run by date; their specific titles are not
// TheTVDB's at those numbers.
func TestGH61_HeyDuggeeSquirrelClub(t *testing.T) {
	var eps []TVDBEpisode
	s5 := []string{"2024-06-28", "2024-06-29", "2024-07-01", "2024-07-02", "2024-07-03", "2024-07-04", "2024-07-05", "2024-07-08", "2024-07-09", "2024-07-10",
		"2025-09-15", "2025-09-16", "2025-09-17", "2025-09-18", "2025-09-19", "2025-09-22", "2025-09-23", "2025-09-24", "2025-09-25", "2025-09-26"}
	for i, d := range s5 {
		eps = append(eps, TVDBEpisode{Season: 5, Episode: i + 1, Title: "The Badge " + d, AirDate: d})
	}
	eps[10].Title, eps[11].Title, eps[12].Title = "The Cheerleading Badge", "The Waiting Badge", "The Good Choices Badge"
	eps = append(eps, TVDBEpisode{Season: 1, Episode: 1, Title: "The Stick Badge", AirDate: "2014-12-17"})
	all := func(*store.Programme) bool { return true }
	mk := func(pid, sub string, n int, d string) *store.Programme {
		return IBLResultToProgramme(bbc.IBLResult{PID: pid, Title: "Hey Duggee", Subtitle: sub, EpisodeNum: n, Position: n, AirDate: d})
	}
	progs := []*store.Programme{
		mk("m002blng", "Hey Duggee's Squirrel Club: 1. Cool, Man", 1, "2025-04-28"),
		mk("m002bwlp", "Hey Duggee's Squirrel Club: 10. Campfire Choir", 10, "2025-05-05"),
		mk("m002c63x", "Hey Duggee's Squirrel Club: 11. Stick Time", 11, "2025-05-12"),
		mk("m002c68y", "Hey Duggee's Squirrel Club: 12. Calm Down", 12, "2025-05-12"),
		mk("m002c6fq", "Hey Duggee's Squirrel Club: 13. Master of Puppets", 13, "2025-05-12"),
		mk("m002v2tv", "Hey Duggee's Squirrel Club: 14. Night and Day", 14, "2026-04-13"),
	}
	newTVDBIndex(eps).numberFromTVDB(progs, all, all)
	for _, p := range progs[2:5] {
		if p.TVDBNumbered && p.Series == 5 {
			t.Errorf("%s %q numbered S05E%02d, TheTVDB's is another episode", p.PID, p.Episode, p.EpisodeNum)
		}
	}
}

// TheTVDB has not listed the newest episodes yet (Skyhook lags a day).
func TestGH61_StrikeTVDBLagsTwoEpisodes(t *testing.T) {
	var eps []TVDBEpisode
	for _, e := range gh61StrikeTVDB {
		if e.Season == 7 && e.Episode >= 4 {
			continue
		}
		eps = append(eps, e)
	}
	gh61Check(t, "tvdb lags", eps, []*store.Programme{
		gh61Prog("m0032w3w", "The Running Grave: Episode 5", 5, "2026-12-13"),
		gh61Prog("m0032w3v", "The Running Grave: Episode 4", 4, "2026-12-13"),
		gh61Prog("m0032w3s", "The Running Grave: Episode 3", 3, "2026-12-13"),
		gh61Prog("m0032w3q", "The Running Grave: Episode 2", 2, "2026-12-06"),
		gh61Prog("m0032w3k", "The Running Grave: Episode 1", 1, "2026-12-06"),
	}, []string{"S01E05", "S01E04", "S07E03", "S07E02", "S07E01"})
}

// A number another programme has by its title, even one matched outside
// the window, is not taken by a titled series' episode of that number.
func TestGH61_TitleClaimKeepsItsNumber(t *testing.T) {
	eps := []TVDBEpisode{
		{Season: 1, Episode: 1, Title: "The Start", AirDate: "2015-01-04"},
		{Season: 2, Episode: 1, Title: "The Return", AirDate: "2020-03-01"},
	}
	gh61Check(t, "title claim", eps, []*store.Programme{
		gh61Prog("x0000082", "The Sequel: Episode 1", 1, "2020-03-01"),
		gh61Prog("x0000083", "Arc Two (5-9): 5. The Return", 5, "2021-06-01"),
		IBLResultToProgramme(bbc.IBLResult{PID: "x0000084", Title: "Strike", Subtitle: "Series 1: 1. The Start", Series: 1, EpisodeNum: 1, Position: 1, AirDate: "2015-01-04"}),
	}, []string{"out", "S02E01", "S01E01"})
}

// Nor is a number another programme goes out with, when TheTVDB bears it
// out: a companion under the brand, shown the day after the episode.
func TestGH61_BorneOutNumberIsNotTaken(t *testing.T) {
	eps := []TVDBEpisode{
		{Season: 1, Episode: 1, Title: "Episode 1", AirDate: "2015-01-04"},
		{Season: 2, Episode: 1, Title: "Episode 1", AirDate: "2020-03-01"},
	}
	gh61Check(t, "borne out", eps, []*store.Programme{
		IBLResultToProgramme(bbc.IBLResult{PID: "x0000085", Title: "Strike", Subtitle: "Series 2: Episode 1", Series: 2, EpisodeNum: 1, Position: 1, AirDate: "2020-03-01"}),
		gh61Prog("x0000086", "Extra Time: Episode 1", 1, "2020-03-02"),
	}, []string{"S02E01", "out"})
}
