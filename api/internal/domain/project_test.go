package domain

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestProjectDraftNormalize(t *testing.T) {
	cases := []struct {
		name  string
		draft ProjectDraft
		want  error
	}{
		{"valid", ProjectDraft{Name: "  Spot Verano ", Client: " Andina Films "}, nil},
		{"limits", ProjectDraft{Name: strings.Repeat("ñ", ProjectNameMaxLength), Client: strings.Repeat("ñ", ProjectClientMaxLength)}, nil},
		{"name over", ProjectDraft{Name: strings.Repeat("a", ProjectNameMaxLength+1), Client: "c"}, ErrProjectNameTooLong},
		{"name blank", ProjectDraft{Name: "   ", Client: "c"}, ErrProjectNameRequired},
		{"name control", ProjectDraft{Name: "a\x00", Client: "c"}, ErrProjectNameRequired},
		{"client over", ProjectDraft{Name: "n", Client: strings.Repeat("a", ProjectClientMaxLength+1)}, ErrProjectClientTooLong},
		{"client blank", ProjectDraft{Name: "n", Client: ""}, ErrProjectClientRequired},
		{"client control", ProjectDraft{Name: "n", Client: "\x01"}, ErrProjectClientRequired},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := c.draft.Normalize()
			if !errors.Is(err, c.want) {
				t.Fatalf("want %v, got %v", c.want, err)
			}
			if err == nil && (got.Name != cleanText(c.draft.Name) || got.Client != cleanText(c.draft.Client)) {
				t.Fatalf("not trimmed: %+v", got)
			}
		})
	}
}

func TestReviewTokens(t *testing.T) {
	token, err := NewReviewToken(bytes.NewReader(bytes.Repeat([]byte{7}, ReviewTokenBytes)))
	if err != nil || len(token) != 43 || !ValidReviewToken(token) {
		t.Fatalf("a token has 32 bytes in base64url: %q %v", token, err)
	}
	if _, err := NewReviewToken(bytes.NewReader([]byte{1})); err == nil {
		t.Fatal("short random source")
	}
	for _, bad := range []string{"", "abc", token + "A", token[:42], strings.Repeat("!", 43), token[:42] + "B"} {
		if ValidReviewToken(bad) {
			t.Fatalf("%q must not be valid", bad)
		}
	}
}

func TestDeriveProjectStatus(t *testing.T) {
	cases := []struct {
		name   string
		latest *Version
		want   ProjectStatus
	}{
		{"none", nil, ProjectStatusNoVersions},
		{"processing", &Version{Status: VersionStatusProcessing}, ProjectStatusProcessing},
		{"in review", &Version{Status: VersionStatusReady}, ProjectStatusInReview},
		{"changes", &Version{Status: VersionStatusReady, Decision: DecisionChangesRequested}, ProjectStatusChangesRequested},
		{"approved", &Version{Status: VersionStatusReady, Decision: DecisionApproved}, ProjectStatusApproved},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := DeriveProjectStatus(c.latest); got != c.want {
				t.Fatalf("got %s", got)
			}
		})
	}
}

func TestEnsureUpload(t *testing.T) {
	editor, reviewer := Actor{Kind: ActorKindEditor}, Actor{Kind: ActorKindReviewer}
	changes := func(tasks TasksStatus) *Version {
		return &Version{Status: VersionStatusReady, Decision: DecisionChangesRequested, TasksStatus: tasks}
	}
	cases := []struct {
		name   string
		actor  Actor
		latest *Version
		want   error
	}{
		{"no versions", editor, nil, nil},
		{"changes with tasks ready", editor, changes(TasksStatusReady), nil},
		{"changes while generating", editor, changes(TasksStatusGenerating), ErrUploadTasksNotReady},
		{"changes with tasks failed", editor, changes(TasksStatusFailed), ErrUploadTasksNotReady},
		{"processing", editor, &Version{Status: VersionStatusProcessing}, ErrUploadProcessing},
		{"in review", editor, &Version{Status: VersionStatusReady}, ErrUploadInReview},
		{"approved", editor, &Version{Status: VersionStatusReady, Decision: DecisionApproved}, ErrProjectApproved},
		{"reviewer", reviewer, nil, ErrActionForbidden},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := EnsureUpload(c.actor, c.latest)
			if !errors.Is(err, c.want) {
				t.Fatalf("want %v, got %v", c.want, err)
			}
			if NewProjectPermissions(c.actor, c.latest).Upload != (c.want == nil) {
				t.Fatal("permission must follow the rule")
			}
		})
	}
}
