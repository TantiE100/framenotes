package domain

import (
	"errors"
	"testing"
)

var thirtyFps = FrameRate{Num: 30, Den: 1}

func readyVersion(number int, durationMs int64) Version {
	return Version{ID: int64(number), Number: number, Status: VersionStatusReady, Media: VersionMedia{DurationMs: durationMs, FrameRate: thirtyFps, Width: 1920, Height: 1080}}
}

func TestFrameRateFrameToMs(t *testing.T) {
	cases := []struct {
		name  string
		rate  FrameRate
		frame int
		want  int64
	}{
		{"first frame", thirtyFps, 0, 0},
		{"one second", thirtyFps, 30, 1000},
		{"rounds to nearest", thirtyFps, 1, 33},
		{"rounds up", thirtyFps, 2, 67},
		{"ntsc", FrameRate{Num: 30000, Den: 1001}, 30, 1001},
		{"invalid rate", FrameRate{}, 10, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := c.rate.FrameToMs(c.frame); got != c.want {
				t.Fatalf("got %d", got)
			}
		})
	}
	if (FrameRate{Num: 1}).Valid() || (FrameRate{Den: 1}).Valid() || !thirtyFps.Valid() {
		t.Fatal("valid rate needs both parts")
	}
}

func TestVersionContainsFrameAtBothEdges(t *testing.T) {
	version := readyVersion(1, 10000)
	cases := []struct {
		frame int
		want  bool
	}{{-1, false}, {0, true}, {299, true}, {300, false}, {301, false}}
	for _, c := range cases {
		if got := version.ContainsFrame(c.frame); got != c.want {
			t.Fatalf("frame %d: got %v", c.frame, got)
		}
	}
	if (Version{Media: VersionMedia{DurationMs: 1000}}).ContainsFrame(0) {
		t.Fatal("a version without a frame rate has no frames")
	}
}

func TestVersionContainsMsAtBothEdges(t *testing.T) {
	version := readyVersion(1, 10000)
	for ms, want := range map[int64]bool{-1: false, 0: true, 9999: true, 10000: false} {
		if version.ContainsMs(ms) != want {
			t.Fatalf("ms %d", ms)
		}
	}
}

func TestPosterIsAtTenPercent(t *testing.T) {
	if got := (VersionMedia{DurationMs: 12345}).PosterMs(); got != 1234 {
		t.Fatalf("got %d", got)
	}
}

func TestValidateUploadSize(t *testing.T) {
	cases := []struct {
		size int64
		want error
	}{{0, ErrUploadEmpty}, {-1, ErrUploadEmpty}, {1, nil}, {UploadMaxBytes, nil}, {UploadMaxBytes + 1, ErrUploadTooLarge}}
	for _, c := range cases {
		if err := ValidateUploadSize(c.size); !errors.Is(err, c.want) {
			t.Fatalf("size %d: %v", c.size, err)
		}
	}
	if ErrUploadTooLarge.Message != "El archivo supera 1 GB." {
		t.Fatal(ErrUploadTooLarge.Message)
	}
}

func TestLatestVersionIgnoresFailedOnes(t *testing.T) {
	versions := []Version{
		{ID: 1, Number: 1, Status: VersionStatusReady},
		{ID: 2, Number: 2, Status: VersionStatusFailed},
		{ID: 3, Number: 3, Status: VersionStatusProcessing},
		{ID: 4, Number: 2, Status: VersionStatusReady},
	}
	latest := LatestVersion(versions)
	if latest == nil || latest.ID != 3 {
		t.Fatalf("latest is the highest number that did not fail: %+v", latest)
	}
	if LatestVersion(nil) != nil || LatestVersion([]Version{{Status: VersionStatusFailed}}) != nil {
		t.Fatal("no latest without a version that worked")
	}
}

func TestNextVersionNumber(t *testing.T) {
	cases := []struct {
		name     string
		versions []Version
		want     int
	}{
		{"first", nil, 1},
		{"after one", []Version{{Number: 1, Status: VersionStatusReady}}, 2},
		{"failed does not consume", []Version{{Number: 1, Status: VersionStatusReady}, {Number: 2, Status: VersionStatusFailed}}, 2},
		{"only failed", []Version{{Number: 1, Status: VersionStatusFailed}}, 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := NextVersionNumber(c.versions); got != c.want {
				t.Fatalf("got %d", got)
			}
		})
	}
}

func TestPreviousVersion(t *testing.T) {
	versions := []Version{
		{ID: 1, Number: 1, Status: VersionStatusReady},
		{ID: 2, Number: 2, Status: VersionStatusFailed},
		{ID: 3, Number: 2, Status: VersionStatusReady},
		{ID: 4, Number: 3, Status: VersionStatusReady},
	}
	if previous := PreviousVersion(versions, 3); previous == nil || previous.ID != 3 {
		t.Fatalf("previous of v3 is the v2 that worked: %+v", previous)
	}
	if previous := PreviousVersion(versions, 2); previous == nil || previous.ID != 1 {
		t.Fatalf("previous of v2 is v1: %+v", previous)
	}
	if PreviousVersion(versions, 1) != nil {
		t.Fatal("v1 has no previous version")
	}
}

func TestCurrentVersionsKeepsOneEntryPerNumber(t *testing.T) {
	versions := []Version{
		{ID: 1, Number: 1, Status: VersionStatusReady},
		{ID: 2, Number: 2, Status: VersionStatusFailed},
		{ID: 3, Number: 2, Status: VersionStatusFailed},
		{ID: 4, Number: 3, Status: VersionStatusFailed},
		{ID: 5, Number: 2, Status: VersionStatusReady},
	}
	editor := CurrentVersions(versions, Actor{Kind: ActorKindEditor})
	ids := []int64{}
	for _, version := range editor {
		ids = append(ids, version.ID)
	}
	if len(ids) != 3 || ids[0] != 1 || ids[1] != 5 || ids[2] != 4 {
		t.Fatalf("the editor sees the replacement and the newest failure: %v", ids)
	}
	reviewer := CurrentVersions(versions, Actor{Kind: ActorKindReviewer})
	if len(reviewer) != 2 || reviewer[0].ID != 1 || reviewer[1].ID != 5 {
		t.Fatalf("the reviewer never sees failed versions: %+v", reviewer)
	}
	newestFailure := CurrentVersions(versions[1:3], Actor{Kind: ActorKindEditor})
	if len(newestFailure) != 1 || newestFailure[0].ID != 3 {
		t.Fatalf("the newest failure wins: %+v", newestFailure)
	}
	olderLater := CurrentVersions([]Version{{ID: 3, Number: 2, Status: VersionStatusFailed}, {ID: 2, Number: 2, Status: VersionStatusFailed}}, Actor{Kind: ActorKindEditor})
	if olderLater[0].ID != 3 {
		t.Fatal("order of arrival must not matter")
	}
}

func TestEnsureOpenRound(t *testing.T) {
	ready := Version{Status: VersionStatusReady}
	cases := []struct {
		name     string
		version  Version
		isLatest bool
		want     error
	}{
		{"open", ready, true, nil},
		{"failed", Version{Status: VersionStatusFailed}, true, ErrVersionNotFound},
		{"processing", Version{Status: VersionStatusProcessing}, true, ErrVersionNotReady},
		{"old", ready, false, ErrVersionNotLatest},
		{"approved", Version{Status: VersionStatusReady, Decision: DecisionApproved}, true, ErrVersionApproved},
		{"changes requested", Version{Status: VersionStatusReady, Decision: DecisionChangesRequested}, true, ErrRoundClosed},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if err := EnsureOpenRound(c.version, c.isLatest); !errors.Is(err, c.want) {
				t.Fatalf("want %v, got %v", c.want, err)
			}
		})
	}
}

func TestValidateDecision(t *testing.T) {
	cases := []struct {
		name                   string
		decision               Decision
		newComments, openTasks int
		want                   error
	}{
		{"changes with a comment", DecisionChangesRequested, 1, 0, nil},
		{"changes with an open task", DecisionChangesRequested, 0, 1, nil},
		{"changes with nothing", DecisionChangesRequested, 0, 0, ErrDecisionNoChanges},
		{"approve with nothing", DecisionApproved, 0, 0, nil},
		{"approve with open tasks", DecisionApproved, 2, 3, nil},
		{"unknown", Decision("maybe"), 1, 1, ErrDecisionInvalid},
		{"none", DecisionNone, 1, 1, ErrDecisionInvalid},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if err := ValidateDecision(c.decision, c.newComments, c.openTasks); !errors.Is(err, c.want) {
				t.Fatalf("want %v, got %v", c.want, err)
			}
		})
	}
}

func TestVersionPermissionsByActor(t *testing.T) {
	editor, reviewer := Actor{Kind: ActorKindEditor}, Actor{Kind: ActorKindReviewer}
	open := Version{Status: VersionStatusReady}
	requested := func(tasks TasksStatus) Version {
		return Version{Status: VersionStatusReady, Decision: DecisionChangesRequested, TasksStatus: tasks}
	}
	cases := []struct {
		name                   string
		actor                  Actor
		version                Version
		isLatest               bool
		newComments, openTasks int
		want                   VersionPermissions
	}{
		{"reviewer in an open round with comments", reviewer, open, true, 1, 0, VersionPermissions{Comment: true, RequestChanges: true, Approve: true, Confirm: true}},
		{"reviewer in an open round without anything new", reviewer, open, true, 0, 0, VersionPermissions{Comment: true, Approve: true, Confirm: true}},
		{"reviewer with open tasks only", reviewer, open, true, 0, 2, VersionPermissions{Comment: true, RequestChanges: true, Approve: true, Confirm: true}},
		{"reviewer on an old version", reviewer, open, false, 5, 5, VersionPermissions{}},
		{"reviewer on a processing version", reviewer, Version{Status: VersionStatusProcessing}, true, 5, 5, VersionPermissions{}},
		{"reviewer after approval", reviewer, Version{Status: VersionStatusReady, Decision: DecisionApproved}, true, 5, 5, VersionPermissions{}},
		{"reviewer after requesting changes", reviewer, requested(TasksStatusFailed), true, 5, 5, VersionPermissions{}},
		{"editor in an open round", editor, open, true, 5, 5, VersionPermissions{}},
		{"editor with tasks failed", editor, requested(TasksStatusFailed), true, 1, 0, VersionPermissions{RetryTasks: true}},
		{"editor with tasks ready", editor, requested(TasksStatusReady), true, 1, 0, VersionPermissions{}},
		{"editor with tasks generating", editor, requested(TasksStatusGenerating), true, 1, 0, VersionPermissions{}},
		{"editor on an old version with tasks failed", editor, requested(TasksStatusFailed), false, 1, 0, VersionPermissions{}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := NewVersionPermissions(c.actor, c.version, c.isLatest, c.newComments, c.openTasks); got != c.want {
				t.Fatalf("want %+v, got %+v", c.want, got)
			}
		})
	}
}

func TestDecisionValid(t *testing.T) {
	if !DecisionApproved.Valid() || !DecisionChangesRequested.Valid() || DecisionNone.Valid() {
		t.Fatal("decision set")
	}
}

func TestWaveform(t *testing.T) {
	flat := FlatWaveform()
	if len(flat) != WaveformPeaks {
		t.Fatal("flat length")
	}
	for _, peak := range flat {
		if peak != 0 {
			t.Fatal("flat is zero")
		}
	}
	raw := make([]float64, WaveformPeaks)
	raw[0], raw[1], raw[2], raw[3], raw[4] = -0.5, 0.4, 1, 1.7, nan()
	normalized, err := NormalizeWaveform(raw)
	if err != nil || normalized[0] != 0 || normalized[1] != 0.4 || normalized[2] != 1 || normalized[3] != 1 || normalized[4] != 0 {
		t.Fatalf("clamped to 0..1: %v %v", normalized[:5], err)
	}
	if _, err := NormalizeWaveform(raw[:10]); !errors.Is(err, ErrProcessingWaveform) {
		t.Fatalf("wrong size: %v", err)
	}
}

func nan() float64 {
	zero := 0.0
	return zero / zero
}

func TestMediaInfoValidate(t *testing.T) {
	valid := MediaInfo{Container: "mov,mp4,m4a,3gp,3g2,mj2", HasVideo: true, DurationMs: 60000, FrameRate: thirtyFps, Width: 1280, Height: 720}
	with := func(change func(*MediaInfo)) MediaInfo {
		info := valid
		change(&info)
		return info
	}
	cases := []struct {
		name string
		info MediaInfo
		want error
	}{
		{"valid", valid, nil},
		{"mp4", with(func(i *MediaInfo) { i.Container = "mp4" }), nil},
		{"MOV upper case", with(func(i *MediaInfo) { i.Container = "MOV" }), nil},
		{"matroska", with(func(i *MediaInfo) { i.Container = "matroska,webm" }), ErrMediaFormat},
		{"no container", with(func(i *MediaInfo) { i.Container = "" }), ErrMediaFormat},
		{"no video", with(func(i *MediaInfo) { i.HasVideo = false }), ErrMediaNoVideo},
		{"no duration", with(func(i *MediaInfo) { i.DurationMs = 0 }), ErrMediaUnreadable},
		{"no frame rate", with(func(i *MediaInfo) { i.FrameRate = FrameRate{} }), ErrMediaUnreadable},
		{"no width", with(func(i *MediaInfo) { i.Width = 0 }), ErrMediaUnreadable},
		{"no height", with(func(i *MediaInfo) { i.Height = 0 }), ErrMediaUnreadable},
		{"exactly ten minutes", with(func(i *MediaInfo) { i.DurationMs = UploadMaxDurationMs }), nil},
		{"one millisecond over", with(func(i *MediaInfo) { i.DurationMs = UploadMaxDurationMs + 1 }), ErrMediaTooLong},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if err := c.info.Validate(); !errors.Is(err, c.want) {
				t.Fatalf("want %v, got %v", c.want, err)
			}
		})
	}
	if !FrameSideBefore.Valid() || !FrameSideAfter.Valid() || FrameSide("middle").Valid() {
		t.Fatal("frame sides")
	}
}
