package newznab

import (
	"testing"

	"github.com/Will-Luck/iplayer-arr/internal/store"
)

// Gitea #99. MasterChef is a show the BBC numbers ("Series 18: Episode
// 1"). iBL lists its Christmas special m002p0s1 directly under the brand,
// with no series and a parent_position of 23, so GenerateTitle's Tier 2
// guessed S01E23 for it and a cold title search for season 1 (or season 1
// episode 23) returned it under that number. It is none of the show's
// episodes there: TheTVDB has it as S00E02. A Tier 2 guess, Series 1 and
// the position, answers no season or episode search of a numbered show.
const gitea99MasterChefPayload = `{"new_search":{"results":[
	{"id":"m001e1","type":"episode","title":"MasterChef","subtitle":"Series 18: Episode 1","release_date":"5 Jan 2022","parent_position":1},
	{"id":"m001e2","type":"episode","title":"MasterChef","subtitle":"Series 18: Episode 2","release_date":"6 Jan 2022","parent_position":2},
	{"id":"m002p0s1","type":"episode","title":"MasterChef","subtitle":"Festive Extravaganza: Champion of Champions","release_date":"22 Dec 2025","parent_position":23}
]}}`

var gitea99Special = map[string]bool{"m002p0s1": true}

const gitea99SpecialTitle = "MasterChef.S01E23.Festive.Extravaganza.Champion.of.Champions.720p.WEB-DL.AAC.H264-iParr"

func TestGitea99_GuessedNumberAnswersNoSeasonOrEpisodeSearchOfANumberedShow(t *testing.T) {
	h := newHandlerWithBBC(t, gitea99MasterChefPayload)
	for _, q := range []string{
		"t=tvsearch&q=MasterChef&season=1",
		"t=tvsearch&q=MasterChef&season=1&ep=23",
	} {
		gh58AssertNone(t, gh58Serve(t, h, q), gitea99Special, "guessed-number "+q)
	}
}

func TestGitea99_NumberedEpisodeStillAnswers(t *testing.T) {
	h := newHandlerWithBBC(t, gitea99MasterChefPayload)
	items := gh58Serve(t, h, "t=tvsearch&q=MasterChef&season=18&ep=2")
	gh58AssertTitle(t, items, "m001e2",
		"MasterChef.S18E02.Series.18.Episode.2.720p.WEB-DL.AAC.H264-iParr")
	gh58AssertNone(t, items, gitea99Special, "guessed-number")
}

// Searches that ask no number still find the special, under the title
// they gave it before.
func TestGitea99_WholeShowSearchStillReturnsTheSpecial(t *testing.T) {
	h := newHandlerWithBBC(t, gitea99MasterChefPayload)
	for _, q := range []string{
		"t=tvsearch&q=MasterChef",
		"t=search&q=MasterChef",
	} {
		gh58AssertTitle(t, gh58Serve(t, h, q), "m002p0s1", gitea99SpecialTitle)
	}
}

// GitHub #32. A show nothing of which the BBC or TheTVDB numbers keeps its
// position-numbered programmes: S01E<position> is all it has.
func TestGitea99_ShowWithNoNumberedEpisodeKeepsPositionNumbers(t *testing.T) {
	const payload = `{"new_search":{"results":[
		{"id":"pos1","type":"episode","title":"Slow Show","subtitle":"The Beginning","release_date":"1 Mar 2024","parent_position":1},
		{"id":"pos2","type":"episode","title":"Slow Show","subtitle":"The Middle","release_date":"8 Mar 2024","parent_position":2}
	]}}`
	h := newHandlerWithBBC(t, payload)
	gh58AssertTitle(t, gh58Serve(t, h, "t=tvsearch&q=Slow+Show&season=1&ep=2"), "pos2",
		"Slow.Show.S01E02.The.Middle.720p.WEB-DL.AAC.H264-iParr")
}

// A show whose override sets the numbering a position guess carries keeps
// its guessed numbers: the user chose them. Force Position numbers the
// show by position, and Force Series Number is the series the guess goes
// out under.
func TestGitea99_OverrideNumberingKeepsTheGuessedNumber(t *testing.T) {
	for _, tc := range []struct {
		name     string
		override store.ShowOverride
		query    string
		title    string
	}{
		{"ForcePosition", store.ShowOverride{ShowName: "MasterChef", ForcePosition: true},
			"t=tvsearch&q=MasterChef&season=1&ep=23", gitea99SpecialTitle},
		{"ForceSeriesNum", store.ShowOverride{ShowName: "MasterChef", ForceSeriesNum: 3},
			"t=tvsearch&q=MasterChef&season=3&ep=23",
			"MasterChef.S03E23.Festive.Extravaganza.Champion.of.Champions.720p.WEB-DL.AAC.H264-iParr"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h, st := newHandlerWithBBCAndStore(t, gitea99MasterChefPayload)
			if err := st.PutOverride(&tc.override); err != nil {
				t.Fatal(err)
			}
			gh58AssertTitle(t, gh58Serve(t, h, tc.query), "m002p0s1", tc.title)
		})
	}
}

// A Series or Episode Offset shifts the BBC's numbers, and a position
// guess has none: the special still goes out as S01E23, which is no more
// the show's episode with the override than without it.
func TestGitea99_OffsetOverrideKeepsNoGuessedNumber(t *testing.T) {
	for _, tc := range []struct {
		name     string
		override store.ShowOverride
	}{
		{"SeriesOffset", store.ShowOverride{ShowName: "MasterChef", SeriesOffset: 1}},
		{"EpisodeOffset", store.ShowOverride{ShowName: "MasterChef", EpisodeOffset: 1}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h, st := newHandlerWithBBCAndStore(t, gitea99MasterChefPayload)
			if err := st.PutOverride(&tc.override); err != nil {
				t.Fatal(err)
			}
			for _, q := range []string{
				"t=tvsearch&q=MasterChef&season=1",
				"t=tvsearch&q=MasterChef&season=1&ep=23",
			} {
				gh58AssertNone(t, gh58Serve(t, h, q), gitea99Special, tc.name+" "+q)
			}
		})
	}
}

// A special's S00E<position> guess is not Tier 2's: it stays in a numbered
// show, where it often matches TheTVDB's own number. A keep-pin, not a
// red test: the base behaviour already answers it.
func TestGitea99_SpecialsGuessedNumberStillAnswers(t *testing.T) {
	const payload = `{"new_search":{"results":[
		{"id":"m001e1","type":"episode","title":"MasterChef","subtitle":"Series 18: Episode 1","release_date":"5 Jan 2022","parent_position":1},
		{"id":"sp1","type":"episode","title":"MasterChef","subtitle":"Christmas Special","release_date":"25 Dec 2023","parent_position":2}
	]}}`
	h := newHandlerWithBBC(t, payload)
	gh58AssertTitle(t, gh58Serve(t, h, "t=tvsearch&q=MasterChef&season=0&ep=2"), "sp1",
		"MasterChef.S00E02.Christmas.Special.720p.WEB-DL.AAC.H264-iParr")
}
