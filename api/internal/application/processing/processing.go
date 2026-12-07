package processing

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"framenotes/api/internal/application/resolve"
	"framenotes/api/internal/domain"
	"framenotes/api/internal/domain/ports"
)

const (
	posterPercent    = 10
	sceneFrameWidth  = 1280
	sceneThumbWidth  = 320
	speechBeforeMs   = 10000
	speechAfterMs    = 30000
	doneTasksContext = 100
)

var errStale = errors.New("step no longer applies")

type Dependencies struct {
	Meetings    ports.MeetingRepository
	Speakers    ports.SpeakerRepository
	Segments    ports.SegmentRepository
	Scenes      ports.SceneRepository
	Notes       ports.NotesRepository
	Tasks       ports.TaskRepository
	FollowUps   ports.FollowUpRepository
	Clips       ports.ClipRepository
	Store       ports.MediaStore
	Processor   ports.MediaProcessor
	Diarizer    ports.Diarizer
	Transcriber ports.Transcriber
	Describer   ports.SceneDescriber
	Writer      ports.NoteWriter
	Finder      ports.FollowUpFinder
	Queue       ports.JobQueue
	Tx          ports.Transactor
	Now         func() time.Time
}

type Service struct {
	Dependencies
	resolver resolve.Resolver
}

func NewService(dependencies Dependencies) *Service {
	return &Service{
		Dependencies: dependencies,
		resolver:     resolve.Resolver{Meetings: dependencies.Meetings, Speakers: dependencies.Speakers, FollowUps: dependencies.FollowUps},
	}
}

func (s *Service) Handler(step domain.Step) func(ctx context.Context, id int64) error {
	return func(ctx context.Context, id int64) error {
		return s.run(ctx, step, id)
	}
}

func (s *Service) Resume(ctx context.Context) error {
	if err := s.Store.CleanUploads(ctx); err != nil {
		return fmt.Errorf("clean uploads: %w", err)
	}
	meetings, err := s.Meetings.ListProcessing(ctx)
	if err != nil {
		return fmt.Errorf("list processing meetings: %w", err)
	}
	for _, meeting := range meetings {
		s.Queue.Enqueue(ctx, domain.StepJob(meeting.Step, meeting.ID))
	}
	clips, err := s.Clips.ListProcessing(ctx)
	if err != nil {
		return fmt.Errorf("list processing clips: %w", err)
	}
	for _, clip := range clips {
		s.Queue.Enqueue(ctx, domain.ClipJob(clip.ID))
	}
	slog.InfoContext(ctx, "processing resumed", "meetings", len(meetings), "clips", len(clips))
	return nil
}

func (s *Service) run(ctx context.Context, step domain.Step, id int64) error {
	started := s.Now()
	err := s.execute(ctx, step, id)
	switch {
	case err == nil:
		slog.InfoContext(ctx, "step finished", "meeting_id", id, "step", string(step), "duration_ms", s.Now().Sub(started).Milliseconds())
		return nil
	case errors.Is(err, domain.ErrMeetingNotFound):
		slog.InfoContext(ctx, "meeting deleted while processing", "meeting_id", id, "step", string(step))
		if removeErr := s.Store.DeleteMeeting(context.WithoutCancel(ctx), id); removeErr != nil {
			slog.WarnContext(ctx, "remove files of deleted meeting failed", "meeting_id", id, "error", removeErr)
		}
		return nil
	case ctx.Err() != nil:
		return ctx.Err()
	}
	message := failureMessage(step, err)
	slog.ErrorContext(ctx, "step failed", "meeting_id", id, "step", string(step), "error", err)
	if markErr := s.Meetings.MarkFailed(context.WithoutCancel(ctx), id, message); markErr != nil && !errors.Is(markErr, domain.ErrMeetingNotFound) {
		return fmt.Errorf("mark meeting %d failed: %w", id, markErr)
	}
	return nil
}

func (s *Service) execute(ctx context.Context, step domain.Step, id int64) error {
	meeting, err := s.Meetings.Get(ctx, id)
	if err != nil {
		return err
	}
	if meeting.Status != domain.MeetingStatusProcessing || meeting.Step != step {
		return nil
	}
	switch step {
	case domain.StepPrepare:
		return s.prepare(ctx, meeting)
	case domain.StepDiarize:
		return s.diarize(ctx, meeting)
	case domain.StepTranscribe:
		return s.transcribe(ctx, meeting)
	case domain.StepDetectScenes:
		return s.detectScenes(ctx, meeting)
	case domain.StepDescribeScenes:
		return s.describeScenes(ctx, meeting)
	case domain.StepWriteNotes:
		return s.writeNotes(ctx, meeting)
	case domain.StepFollowUp:
		return s.followUp(ctx, meeting)
	}
	return fmt.Errorf("unknown step %q", step)
}

func failureMessage(step domain.Step, err error) string {
	var known *domain.Error
	if errors.As(err, &known) && known.Kind == domain.ErrorKindUnavailable {
		return known.Message
	}
	switch step {
	case domain.StepPrepare:
		return domain.ErrProcessingUnreadable.Message
	case domain.StepDiarize:
		return domain.ErrProcessingDiarize.Message
	case domain.StepTranscribe:
		return domain.ErrProcessingTranscribe.Message
	case domain.StepDetectScenes:
		return domain.ErrProcessingScenes.Message
	}
	return domain.ErrAIUnavailable.Message
}

func aiError(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, ports.ErrAIRefused):
		return fmt.Errorf("%w: %v", domain.ErrAIRefused, err)
	case errors.Is(err, ports.ErrAIInvalid):
		return fmt.Errorf("%w: %v", domain.ErrAIInvalidResponse, err)
	case errors.Is(err, ports.ErrAIUnavailable):
		return fmt.Errorf("%w: %v", domain.ErrAIUnavailable, err)
	}
	return err
}

func (s *Service) commit(ctx context.Context, current domain.Meeting, step domain.Step, progress domain.Progress, save func(ctx context.Context) error) error {
	updated := current
	if progress.HasSpeech != nil {
		updated.HasSpeech = progress.HasSpeech
	}
	progress.Next = updated.NextStep(step)
	err := s.Tx.InTx(ctx, func(ctx context.Context) error {
		locked, err := s.Meetings.GetForUpdate(ctx, current.ID)
		if err != nil {
			return err
		}
		if locked.Status != domain.MeetingStatusProcessing || locked.Step != step {
			return errStale
		}
		if save != nil {
			if err := save(ctx); err != nil {
				return err
			}
		}
		if err := s.Meetings.Advance(ctx, current.ID, progress); err != nil {
			return fmt.Errorf("advance meeting: %w", err)
		}
		return nil
	})
	if errors.Is(err, errStale) {
		return nil
	}
	if err != nil {
		return err
	}
	if progress.Next == "" {
		s.finish(ctx, current.ID)
		return nil
	}
	s.Queue.Enqueue(ctx, domain.StepJob(progress.Next, current.ID))
	return nil
}

func (s *Service) finish(ctx context.Context, id int64) {
	if err := s.Store.Remove(context.WithoutCancel(ctx), s.Store.AudioPath(id)); err != nil {
		slog.WarnContext(ctx, "remove analysis audio failed", "meeting_id", id, "error", err)
	}
	slog.InfoContext(ctx, "meeting ready", "meeting_id", id)
}

func (s *Service) prepare(ctx context.Context, meeting domain.Meeting) error {
	source, err := s.Store.SourcePath(ctx, meeting.ID)
	if err != nil {
		return fmt.Errorf("%w: %v", domain.ErrProcessingUnreadable, err)
	}
	info, err := s.Processor.Probe(ctx, source)
	if err != nil {
		return fmt.Errorf("%w: %v", domain.ErrProcessingUnreadable, err)
	}
	media := s.Store.MediaPath(meeting.ID)
	if err := s.Processor.Normalize(ctx, source, media, info); err != nil {
		return fmt.Errorf("%w: %v", domain.ErrProcessingNormalize, err)
	}
	normalized, err := s.Processor.Probe(ctx, media)
	if err != nil {
		return fmt.Errorf("%w: %v", domain.ErrProcessingNormalize, err)
	}
	if info.HasVideo {
		if err := s.Processor.Poster(ctx, media, s.Store.PosterPath(meeting.ID), normalized.DurationMs*posterPercent/100); err != nil {
			return fmt.Errorf("%w: %v", domain.ErrProcessingNormalize, err)
		}
	}
	waveform := domain.FlatWaveform()
	if info.HasAudio {
		peaks, err := s.Processor.Waveform(ctx, media, domain.WaveformPeaks)
		if err != nil {
			return fmt.Errorf("%w: %v", domain.ErrProcessingNormalize, err)
		}
		if waveform, err = domain.NormalizeWaveform(peaks); err != nil {
			return err
		}
		if err := s.Processor.ExtractAudio(ctx, media, s.Store.AudioPath(meeting.ID)); err != nil {
			return fmt.Errorf("%w: %v", domain.ErrProcessingNormalize, err)
		}
	}
	prepared := domain.PreparedMedia{DurationMs: normalized.DurationMs, Width: normalized.Width, Height: normalized.Height, Waveform: waveform}
	if err := prepared.Validate(info.HasVideo); err != nil {
		return err
	}
	progress := domain.Progress{Media: &prepared}
	if !info.HasAudio {
		noSpeech := false
		progress.HasSpeech = &noSpeech
	}
	if err := s.commit(ctx, meeting, domain.StepPrepare, progress, nil); err != nil {
		return err
	}
	if err := s.Store.Remove(context.WithoutCancel(ctx), source); err != nil {
		slog.WarnContext(ctx, "remove source failed", "meeting_id", meeting.ID, "error", err)
	}
	return nil
}

func (s *Service) diarize(ctx context.Context, meeting domain.Meeting) error {
	turns, err := s.Diarizer.Diarize(ctx, s.Store.AudioPath(meeting.ID))
	if err != nil {
		return fmt.Errorf("%w: %v", domain.ErrProcessingDiarize, err)
	}
	hasSpeech := len(turns) > 0
	return s.commit(ctx, meeting, domain.StepDiarize, domain.Progress{Turns: &turns, HasSpeech: &hasSpeech}, nil)
}

func (s *Service) transcribe(ctx context.Context, meeting domain.Meeting) error {
	words, err := s.Transcriber.Transcribe(ctx, s.Store.AudioPath(meeting.ID))
	if err != nil {
		return fmt.Errorf("%w: %v", domain.ErrProcessingTranscribe, err)
	}
	drafts := domain.BuildSegments(words, meeting.SpeechTurns, meeting.DurationMs)
	hasSpeech := len(drafts) > 0
	save := func(ctx context.Context) error {
		if err := s.Segments.ReplaceTranscript(ctx, meeting.ID, drafts); err != nil {
			return fmt.Errorf("replace transcript: %w", err)
		}
		return nil
	}
	return s.commit(ctx, meeting, domain.StepTranscribe, domain.Progress{HasSpeech: &hasSpeech}, save)
}

func (s *Service) detectScenes(ctx context.Context, meeting domain.Meeting) error {
	media := s.Store.MediaPath(meeting.ID)
	scores, err := s.Processor.SceneScores(ctx, media)
	if err != nil {
		return fmt.Errorf("%w: %v", domain.ErrProcessingScenes, err)
	}
	drafts := domain.PickScenes(scores, meeting.DurationMs)
	if err := s.Store.RemoveScenes(ctx, meeting.ID); err != nil {
		return fmt.Errorf("remove previous scenes: %w", err)
	}
	save := func(ctx context.Context) error {
		scenes, err := s.Scenes.ReplaceScenes(ctx, meeting.ID, drafts)
		if err != nil {
			return fmt.Errorf("replace scenes: %w", err)
		}
		for _, scene := range scenes {
			if err := s.Processor.Frame(ctx, media, scene.FrameMs, sceneFrameWidth, s.Store.ScenePath(meeting.ID, scene.ID)); err != nil {
				return fmt.Errorf("%w: %v", domain.ErrProcessingScenes, err)
			}
			if err := s.Processor.Frame(ctx, media, scene.FrameMs, sceneThumbWidth, s.Store.SceneThumbnailPath(meeting.ID, scene.ID)); err != nil {
				return fmt.Errorf("%w: %v", domain.ErrProcessingScenes, err)
			}
		}
		return nil
	}
	return s.commit(ctx, meeting, domain.StepDetectScenes, domain.Progress{}, save)
}

func (s *Service) describeScenes(ctx context.Context, meeting domain.Meeting) error {
	scenes, err := s.Scenes.ListByMeeting(ctx, meeting.ID)
	if err != nil {
		return fmt.Errorf("list scenes: %w", err)
	}
	segments, err := s.Segments.ListByMeeting(ctx, meeting.ID)
	if err != nil {
		return fmt.Errorf("list segments: %w", err)
	}
	var pending []domain.Scene
	for _, scene := range scenes {
		if !scene.Described() {
			pending = append(pending, scene)
		}
	}
	for start := 0; start < len(pending); start += domain.SceneBatchSize {
		batch := pending[start:min(start+domain.SceneBatchSize, len(pending))]
		if err := s.describeBatch(ctx, meeting, batch, segments); err != nil {
			return err
		}
	}
	return s.commit(ctx, meeting, domain.StepDescribeScenes, domain.Progress{}, nil)
}

func (s *Service) describeBatch(ctx context.Context, meeting domain.Meeting, scenes []domain.Scene, segments []domain.Segment) error {
	input := domain.SceneBatch{MeetingTitle: meeting.Title}
	requested := make([]int64, 0, len(scenes))
	for _, scene := range scenes {
		image, err := s.Store.Read(ctx, s.Store.ScenePath(meeting.ID, scene.ID))
		if err != nil {
			return fmt.Errorf("read scene frame: %w", err)
		}
		var speech []domain.DigestSegment
		for _, segment := range segments {
			if segment.EndMs >= scene.StartMs-speechBeforeMs && segment.StartMs <= scene.StartMs+speechAfterMs {
				speech = append(speech, domain.DigestSegment{ID: segment.ID, AtMs: segment.StartMs, SpeakerID: segment.SpeakerID, Text: segment.Text})
			}
		}
		input.Scenes = append(input.Scenes, domain.SceneInput{ID: scene.ID, AtMs: scene.StartMs, Speech: speech, Image: image})
		requested = append(requested, scene.ID)
	}
	descriptions, err := s.Describer.Describe(ctx, input)
	if err != nil {
		return aiError(err)
	}
	if _, err := domain.ValidateDescriptions(requested, descriptions); err != nil {
		return err
	}
	if err := s.Scenes.SaveDescriptions(ctx, descriptions, s.Now()); err != nil {
		if errors.Is(err, domain.ErrSceneNotFound) {
			return domain.ErrMeetingNotFound
		}
		return fmt.Errorf("save descriptions: %w", err)
	}
	return nil
}

func (s *Service) digest(ctx context.Context, meeting domain.Meeting) (domain.MeetingDigest, []domain.Speaker, []domain.Segment, []domain.Scene, error) {
	speakers, err := s.Speakers.ListByMeeting(ctx, meeting.ID)
	if err != nil {
		return domain.MeetingDigest{}, nil, nil, nil, fmt.Errorf("list speakers: %w", err)
	}
	segments, err := s.Segments.ListByMeeting(ctx, meeting.ID)
	if err != nil {
		return domain.MeetingDigest{}, nil, nil, nil, fmt.Errorf("list segments: %w", err)
	}
	scenes, err := s.Scenes.ListByMeeting(ctx, meeting.ID)
	if err != nil {
		return domain.MeetingDigest{}, nil, nil, nil, fmt.Errorf("list scenes: %w", err)
	}
	digest := domain.MeetingDigest{Title: meeting.Title, RecordedAt: meeting.RecordedAt, DurationMs: meeting.DurationMs}
	for _, speaker := range speakers {
		digest.Speakers = append(digest.Speakers, domain.DigestSpeaker{ID: speaker.ID, Label: speaker.Label()})
	}
	for _, scene := range scenes {
		if scene.Described() {
			digest.Scenes = append(digest.Scenes, domain.DigestScene{ID: scene.ID, AtMs: scene.StartMs, Description: *scene.Description, VisibleText: derefText(scene.VisibleText)})
		}
	}
	for _, segment := range segments {
		digest.Segments = append(digest.Segments, domain.DigestSegment{ID: segment.ID, AtMs: segment.StartMs, SpeakerID: segment.SpeakerID, Text: segment.Text})
	}
	return digest, speakers, segments, scenes, nil
}

func derefText(text *string) string {
	if text == nil {
		return ""
	}
	return *text
}

func (s *Service) writeNotes(ctx context.Context, meeting domain.Meeting) error {
	digest, speakers, segments, scenes, err := s.digest(ctx, meeting)
	if err != nil {
		return err
	}
	tasks, err := s.Tasks.ListByMeeting(ctx, meeting.ID)
	if err != nil {
		return fmt.Errorf("list tasks: %w", err)
	}
	var done []string
	for _, task := range tasks {
		if task.Done() && len(done) < doneTasksContext {
			done = append(done, task.Text)
		}
	}
	dismissed, err := s.Speakers.DismissedNames(ctx, meeting.ID)
	if err != nil {
		return fmt.Errorf("list dismissed names: %w", err)
	}
	draft, err := s.Writer.Write(ctx, domain.NotesInput{Digest: digest, DoneTasks: done, Dismissed: dismissed})
	if err != nil {
		return aiError(err)
	}
	notesContext := domain.NotesContext{
		SegmentStarts: make(map[int64]int64, len(segments)), SceneIDs: map[int64]bool{}, SpeakerIDs: map[int64]bool{}, Dismissed: dismissed,
	}
	for _, segment := range segments {
		notesContext.SegmentStarts[segment.ID] = segment.StartMs
	}
	for _, scene := range scenes {
		notesContext.SceneIDs[scene.ID] = true
	}
	for _, speaker := range speakers {
		notesContext.SpeakerIDs[speaker.ID] = true
	}
	notes, discards, err := domain.ValidateNotes(draft, notesContext)
	if err != nil {
		return err
	}
	for _, discard := range discards {
		slog.WarnContext(ctx, "notes element discarded", "meeting_id", meeting.ID, "kind", discard.Kind, "reason", discard.Reason)
	}
	for index := range notes.Chapters {
		if notes.Chapters[index].SceneID != nil {
			continue
		}
		if onScreen, found := domain.SceneAt(scenes, notes.Chapters[index].StartMs); found {
			id := onScreen.ID
			notes.Chapters[index].SceneID = &id
		}
	}
	save := func(ctx context.Context) error {
		if err := s.Notes.ReplaceNotes(ctx, meeting.ID, notes); err != nil {
			return fmt.Errorf("replace notes: %w", err)
		}
		if err := s.Meetings.SaveNotesSummary(ctx, meeting.ID, notes.Summary, notes.Questions, s.Now()); err != nil {
			return fmt.Errorf("save notes summary: %w", err)
		}
		return nil
	}
	return s.commit(ctx, meeting, domain.StepWriteNotes, domain.Progress{}, save)
}

func (s *Service) followUp(ctx context.Context, meeting domain.Meeting) error {
	open, err := s.Tasks.ListOpenBefore(ctx, meeting.AccountID, meeting.RecordedAt, meeting.ID, domain.OpenTasksForFollowUp)
	if err != nil {
		return fmt.Errorf("list open tasks: %w", err)
	}
	if len(open) == 0 {
		return s.commit(ctx, meeting, domain.StepFollowUp, domain.Progress{}, nil)
	}
	digest, _, segments, _, err := s.digest(ctx, meeting)
	if err != nil {
		return err
	}
	views, err := s.resolver.TaskViews(ctx, meeting.AccountID, open, false)
	if err != nil {
		return err
	}
	input := domain.FollowUpInput{Digest: digest}
	knownTasks := make(map[int64]bool, len(views))
	for _, view := range views {
		owner := ""
		if view.Owner != nil {
			owner = view.Owner.Label
		}
		input.Tasks = append(input.Tasks, domain.OpenTask{ID: view.Task.ID, Text: view.Task.Text, Owner: owner, MeetingTitle: view.Meeting.Title, RecordedAt: view.Meeting.RecordedAt})
		knownTasks[view.Task.ID] = true
	}
	drafts, err := s.Finder.Find(ctx, input)
	if err != nil {
		return aiError(err)
	}
	followUpContext := domain.FollowUpContext{TaskIDs: knownTasks, SegmentText: make(map[int64]string, len(segments)), SegmentAt: make(map[int64]int64, len(segments))}
	for _, segment := range segments {
		followUpContext.SegmentText[segment.ID] = segment.Text
		followUpContext.SegmentAt[segment.ID] = segment.StartMs
	}
	followUps, discards := domain.ValidateFollowUps(drafts, followUpContext)
	for _, discard := range discards {
		slog.WarnContext(ctx, "follow-up discarded", "meeting_id", meeting.ID, "kind", discard.Kind, "reason", discard.Reason)
	}
	save := func(ctx context.Context) error {
		if err := s.FollowUps.ReplaceForMeeting(ctx, meeting.ID, followUps); err != nil {
			return fmt.Errorf("replace follow-ups: %w", err)
		}
		return nil
	}
	return s.commit(ctx, meeting, domain.StepFollowUp, domain.Progress{}, save)
}

func (s *Service) RenderClip(ctx context.Context, clipID int64) error {
	err := s.renderClip(ctx, clipID)
	switch {
	case err == nil:
		return nil
	case errors.Is(err, domain.ErrClipNotFound) || errors.Is(err, domain.ErrMeetingNotFound):
		slog.InfoContext(ctx, "clip deleted while rendering", "clip_id", clipID)
		return nil
	case ctx.Err() != nil:
		return ctx.Err()
	}
	slog.ErrorContext(ctx, "clip render failed", "clip_id", clipID, "error", err)
	if markErr := s.Clips.MarkFailed(context.WithoutCancel(ctx), clipID, domain.ErrClipRenderFailed.Message); markErr != nil && !errors.Is(markErr, domain.ErrClipNotFound) {
		return fmt.Errorf("mark clip %d failed: %w", clipID, markErr)
	}
	return nil
}

func (s *Service) renderClip(ctx context.Context, clipID int64) error {
	clip, err := s.Clips.Get(ctx, clipID)
	if err != nil {
		return err
	}
	if clip.Status != domain.ClipStatusProcessing {
		return nil
	}
	meeting, err := s.Meetings.Get(ctx, clip.MeetingID)
	if err != nil {
		return err
	}
	segments, err := s.Segments.ListByMeeting(ctx, meeting.ID)
	if err != nil {
		return fmt.Errorf("list segments: %w", err)
	}
	words := domain.WordsInRange(segments, clip.StartMs, clip.EndMs)
	target := s.Store.ClipPath(meeting.ID, clip.ID)
	started := s.Now()
	err = s.Processor.RenderClip(ctx, domain.ClipRender{
		Source: s.Store.MediaPath(meeting.ID), Target: target, StartMs: clip.StartMs, EndMs: clip.EndMs,
		Cues: domain.SubtitleCues(words, clip.StartMs, clip.EndMs), Width: meeting.Width, Height: meeting.Height, HasVideo: meeting.HasVideo,
	})
	if err != nil {
		return err
	}
	if err := s.Clips.MarkReady(ctx, clip.ID, s.Now()); err != nil {
		if errors.Is(err, domain.ErrClipNotFound) {
			if removeErr := s.Store.Remove(context.WithoutCancel(ctx), target); removeErr != nil {
				slog.WarnContext(ctx, "remove rendered clip failed", "clip_id", clip.ID, "error", removeErr)
			}
		}
		return err
	}
	slog.InfoContext(ctx, "clip ready", "clip_id", clip.ID, "duration_ms", s.Now().Sub(started).Milliseconds())
	return nil
}
