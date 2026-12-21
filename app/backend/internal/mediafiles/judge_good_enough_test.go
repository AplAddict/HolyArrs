package mediafiles

import (
	"testing"
)

func TestReachesGoodEnough(t *testing.T) {
	r := GoodEveryday()
	cases := map[string]bool{
		"Dune.Part.Two.2024.1080p.WEB-DL.DDP5.1.H.264-GRP": true,
		"Dune.Part.Two.2024.720p.WEB-DL.DDP5.1.H.264-GRP":  false,
		"Dune.Part.Two.2024.1080p.BluRay.x264-GRP":         true,
		"no quality at all":                                false,
	}
	for name, want := range cases {
		if got := ReachesGoodEnough(name, r); got != want {
			t.Errorf("%s: %v, want %v", name, got, want)
		}
	}
	r.GoodEnoughAt = "2160p_web"
	if ReachesGoodEnough("Dune.Part.Two.2024.1080p.WEB-DL.DDP5.1.H.264-GRP", r) {
		t.Error("1080p is not good enough at 2160p_web")
	}
}

func TestGoodEnoughPointsOnlyAtTheStepForOldApps(t *testing.T) {
	rules := func(from string) PickRulesBody {
		r := FourK()
		r.GoodEnoughAt = "2160p_web"
		pts := 14500
		r.GoodEnoughPoints = &pts
		if from != "" {
			r.Synced = &SyncedProfile{From: from}
		}
		return r
	}
	above := "Movie.2020.2160p.UHD.BluRay.x265-GRP"
	at := "Movie.2020.2160p.WEB-DL.x265-GRP"
	cases := []struct {
		name string
		from string
		file string
		want bool
	}{
		{"imported, above the step, few points", "import", above, true},
		{"arr API, above the step, few points", SourceArrAPI, above, true},
		{"imported, at the step, few points", "import", at, false},
		{"own rules, above the step, few points", "", above, false},
		{"own rules, at the step, few points", "", at, false},
	}
	for _, c := range cases {
		if got := ReachesGoodEnough(c.file, rules(c.from)); got != c.want {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}
