package library

import (
	"testing"

	"github.com/HolyArrs/holyarrs/app/backend/internal/mediafiles"
)

// The ladder has no 2160p TV step, so HDTV-2160p and WEB-DL 2160p share one.
// A profile that cuts off at HDTV-2160p and ranks WEB-DL 2160p above it counts
// a WEB-DL file as past the cutoff, whatever its score; a profile whose cutoff
// is the only quality on its step still asks the score of a file there.
func TestOldProfileRulesCutoffStepSharedWithHigherQuality(t *testing.T) {
	uhd := []string{"HDTV-2160p", "WEBRip-2160p", "WEBDL-2160p", "Bluray-2160p"}
	const web = "Show.S01E01.2160p.WEB-DL.x265-GRP"
	const bluray = "Show.S01E01.2160p.UHD.BluRay.x265-GRP"
	cases := []struct {
		name   string
		p      OldProfile
		file   string
		wantGE bool
	}{
		{"web above an HDTV cutoff", OldProfile{Qualities: uhd, CutoffQualities: []string{"HDTV-2160p"}}, web, true},
		{"blu-ray above an HDTV cutoff", OldProfile{Qualities: uhd, CutoffQualities: []string{"HDTV-2160p"}}, bluray, true},
		{"1080p is below an HDTV cutoff", OldProfile{Qualities: append([]string{"WEBDL-1080p"}, uhd...), CutoffQualities: []string{"HDTV-2160p"}}, "Show.S01E01.1080p.WEB-DL.x264-GRP", false},
		{"the cutoff is the top of its step", OldProfile{Qualities: uhd[:3], CutoffQualities: []string{"WEBRip-2160p", "WEBDL-2160p"}, Groups: [][]string{uhd[1:3]}}, web, false},
		{"nothing above the cutoff", OldProfile{Qualities: uhd[:1], CutoffQualities: []string{"HDTV-2160p"}}, web, false},
		{"a lower quality shares the step too", OldProfile{Qualities: []string{"DVD", "Bluray-480p", "Bluray-576p"}, CutoffQualities: []string{"Bluray-480p"}}, "Show.S01E01.576p.BluRay.x264-GRP", false},
		{"SDTV cutoff, web 480p above", OldProfile{Qualities: []string{"SDTV", "WEBDL-480p", "DVD"}, CutoffQualities: []string{"SDTV"}}, "Show.S01E01.480p.WEB-DL.x264-GRP", true},
	}
	for _, c := range cases {
		c.p.UpgradeAllowed, c.p.CutoffScore, c.p.MinUpgradeScore = true, 14500, 1
		body, _ := OldProfileRules(c.p)
		body.Synced = &mediafiles.SyncedProfile{From: "import"}
		if got := mediafiles.ReachesGoodEnough(c.file, body); got != c.wantGE {
			t.Errorf("%s: good enough %v, want %v", c.name, got, c.wantGE)
		}
		if body.GoodEnoughPoints == nil {
			t.Errorf("%s: no good enough points kept", c.name)
		}
	}
}

// Raw-HD is 1080i TV, so it takes the 1080p TV step as release names of it do,
// not the SD one; a profile allowing it does not allow SD TV with it.
func TestOldProfileRawHDIsAHDTVStep(t *testing.T) {
	if got := QualityStep("Raw-HD"); got != "1080p_tv" {
		t.Fatalf("Raw-HD is step %q, want 1080p_tv", got)
	}
	body, _ := OldProfileRules(OldProfile{Qualities: []string{"HDTV-720p", "HDTV-1080p", "Raw-HD"}, CutoffQualities: []string{"HDTV-1080p"},
		UpgradeAllowed: true, CutoffScore: 14500, MinUpgradeScore: 1})
	for _, s := range body.Steps {
		if s.Quality == "sd_tv" && s.Allowed {
			t.Error("SD TV is allowed because Raw-HD is")
		}
	}
	body.Synced = &mediafiles.SyncedProfile{From: "import"}
	if !mediafiles.ReachesGoodEnough("Show.S01E01.1080i.HDTV.MPEG2-GRP", body) {
		t.Error("a Raw-HD file past an HDTV-1080p cutoff is not good enough")
	}
}
