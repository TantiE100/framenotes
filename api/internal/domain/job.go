package domain

type JobKind string

const (
	JobKindPrepare        JobKind = "prepare"
	JobKindDiarize        JobKind = "diarize"
	JobKindTranscribe     JobKind = "transcribe"
	JobKindDetectScenes   JobKind = "detect_scenes"
	JobKindDescribeScenes JobKind = "describe_scenes"
	JobKindWriteNotes     JobKind = "write_notes"
	JobKindFollowUp       JobKind = "follow_up"
	JobKindRenderClip     JobKind = "render_clip"
)

type Job struct {
	Kind JobKind
	ID   int64
}

func StepJob(step Step, meetingID int64) Job {
	return Job{Kind: JobKind(step), ID: meetingID}
}

func ClipJob(clipID int64) Job {
	return Job{Kind: JobKindRenderClip, ID: clipID}
}
