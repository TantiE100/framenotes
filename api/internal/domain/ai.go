package domain

import "time"

type DigestSpeaker struct {
	ID    int64
	Label string
}

type DigestScene struct {
	ID          int64
	AtMs        int64
	Description string
	VisibleText string
}

type DigestSegment struct {
	ID        int64
	AtMs      int64
	SpeakerID int64
	Text      string
}

type MeetingDigest struct {
	Title      string
	RecordedAt time.Time
	DurationMs int64
	Speakers   []DigestSpeaker
	Scenes     []DigestScene
	Segments   []DigestSegment
}

type SceneInput struct {
	ID     int64
	AtMs   int64
	Speech []DigestSegment
	Image  []byte
}

type SceneBatch struct {
	MeetingTitle string
	Scenes       []SceneInput
}

type NotesInput struct {
	Digest    MeetingDigest
	DoneTasks []string
	Dismissed map[int64][]string
}

type OpenTask struct {
	ID           int64
	Text         string
	Owner        string
	MeetingTitle string
	RecordedAt   time.Time
}

type FollowUpInput struct {
	Digest MeetingDigest
	Tasks  []OpenTask
}
