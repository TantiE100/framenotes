package domain

import "testing"

func TestValidateFollowUps(t *testing.T) {
	context := FollowUpContext{
		TaskIDs:     map[int64]bool{88: true, 89: true},
		SegmentText: map[int64]string{512: "El calendario de la campaña ya está casi listo, falta revisar el norte.", 513: "Otra cosa"},
		SegmentAt:   map[int64]int64{512: 95000, 513: 100000},
	}
	drafts := []FollowUpDraft{
		{TaskID: 88, SegmentID: 512, Status: FollowUpStatusProgressed, Quote: "El CALENDARIO de la campaña ya está casi listo"},
		{TaskID: 88, SegmentID: 512, Status: FollowUpStatusDone, Quote: "calendario"},
		{TaskID: 77, SegmentID: 512, Status: FollowUpStatusDone, Quote: "calendario"},
		{TaskID: 89, SegmentID: 999, Status: FollowUpStatusDone, Quote: "calendario"},
		{TaskID: 89, SegmentID: 513, Status: FollowUpStatusDone, Quote: "calendario"},
		{TaskID: 89, SegmentID: 513, Status: "otro", Quote: "otra"},
		{TaskID: 89, SegmentID: 513, Status: FollowUpStatusBlocked, Quote: " "},
		{TaskID: 89, SegmentID: 513, Status: FollowUpStatusBlocked, Quote: "OTRA cosa"},
	}
	got, discards := ValidateFollowUps(drafts, context)
	if len(got) != 2 || got[0].TaskID != 88 || got[0].AtMs != 95000 || got[0].Quote != "El CALENDARIO de la campaña ya está casi listo" || got[1].TaskID != 89 || got[1].Status != FollowUpStatusBlocked {
		t.Fatalf("%+v", got)
	}
	if len(discards) != 6 {
		t.Fatalf("%d discards: %+v", len(discards), discards)
	}
	if !FollowUpStatusProgressed.Valid() || !FollowUpStatusDone.Valid() || !FollowUpStatusBlocked.Valid() || FollowUpStatus("x").Valid() {
		t.Fatal("status")
	}
}

func TestFollowUpQuoteMatchesWithoutAccents(t *testing.T) {
	context := FollowUpContext{TaskIDs: map[int64]bool{1: true}, SegmentText: map[int64]string{2: "La campaña ya salió"}, SegmentAt: map[int64]int64{2: 0}}
	got, _ := ValidateFollowUps([]FollowUpDraft{{TaskID: 1, SegmentID: 2, Status: FollowUpStatusDone, Quote: "la campana ya salio"}}, context)
	if len(got) != 1 {
		t.Fatal("a quote without accents matches")
	}
}
