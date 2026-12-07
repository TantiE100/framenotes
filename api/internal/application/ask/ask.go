package ask

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sort"

	"framenotes/api/internal/domain"
	"framenotes/api/internal/domain/ports"
)

type Dependencies struct {
	Meetings ports.MeetingRepository
	Speakers ports.SpeakerRepository
	Segments ports.SegmentRepository
	Scenes   ports.SceneRepository
	Notes    ports.NotesRepository
	Tasks    ports.TaskRepository
	Search   ports.SearchRepository
	Answerer ports.Answerer
}

type Service struct {
	Dependencies
}

func NewService(dependencies Dependencies) *Service {
	return &Service{Dependencies: dependencies}
}

type Cited struct {
	Citation domain.Citation
	SceneID  *int64
}

type Sink interface {
	Delta(text string) error
	Cite(cited Cited) error
}

type Prepared struct {
	service  *Service
	input    domain.AskInput
	meetings []domain.Meeting
}

func (s *Service) PrepareMeeting(ctx context.Context, accountID, meetingID int64, messages []domain.ChatMessage) (*Prepared, error) {
	if err := domain.ValidateConversation(messages); err != nil {
		return nil, err
	}
	meeting, err := s.Meetings.Find(ctx, accountID, meetingID)
	if err != nil {
		return nil, err
	}
	scenes, err := s.Scenes.ListByMeeting(ctx, meeting.ID)
	if err != nil {
		return nil, fmt.Errorf("list scenes: %w", err)
	}
	described := false
	for _, scene := range scenes {
		described = described || scene.Described()
	}
	if !meeting.TranscriptReady() && !described {
		return nil, domain.ErrTranscriptNotReady
	}
	labels := domain.AskLabels([]domain.Meeting{meeting})
	built, err := s.build(ctx, []domain.Meeting{meeting}, labels, true)
	if err != nil {
		return nil, err
	}
	return &Prepared{service: s, input: domain.AskInput{Meetings: built, Conversation: messages}, meetings: []domain.Meeting{meeting}}, nil
}

func (s *Service) PrepareLibrary(ctx context.Context, accountID int64, messages []domain.ChatMessage) (*Prepared, error) {
	if err := domain.ValidateConversation(messages); err != nil {
		return nil, err
	}
	catalog, err := s.Meetings.ListReady(ctx, accountID, domain.CatalogMeetings)
	if err != nil {
		return nil, fmt.Errorf("list catalog: %w", err)
	}
	hits, err := s.Search.Passages(ctx, accountID, domain.LastQuestions(messages, domain.PassageQuestions), domain.PassageResults)
	if err != nil {
		return nil, fmt.Errorf("find passages: %w", err)
	}
	known := make(map[int64]bool, len(catalog))
	for _, meeting := range catalog {
		known[meeting.ID] = true
	}
	var extra []int64
	for _, hit := range hits {
		if !known[hit.MeetingID] {
			known[hit.MeetingID] = true
			extra = append(extra, hit.MeetingID)
		}
	}
	all := catalog
	if len(extra) > 0 {
		more, err := s.Meetings.ListByIDs(ctx, accountID, extra)
		if err != nil {
			return nil, fmt.Errorf("list passage meetings: %w", err)
		}
		all = append(append([]domain.Meeting{}, catalog...), more...)
	}
	labels := domain.AskLabels(all)
	built, err := s.build(ctx, catalog, labels, false)
	if err != nil {
		return nil, err
	}
	passages, err := s.passages(ctx, all, labels, hits)
	if err != nil {
		return nil, err
	}
	return &Prepared{service: s, input: domain.AskInput{Meetings: built, Passages: passages, Conversation: messages}, meetings: all}, nil
}

func (s *Service) build(ctx context.Context, meetings []domain.Meeting, labels map[int64]string, withLines bool) ([]domain.AskMeeting, error) {
	ids := make([]int64, 0, len(meetings))
	for _, meeting := range meetings {
		ids = append(ids, meeting.ID)
	}
	speakers, err := s.Speakers.ListByMeetings(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("list speakers: %w", err)
	}
	speakerLabels := domain.SpeakerLabels(speakers)
	speakersByMeeting := map[int64][]string{}
	for _, speaker := range speakers {
		speakersByMeeting[speaker.MeetingID] = append(speakersByMeeting[speaker.MeetingID], speaker.Label())
	}
	decisions, err := s.Notes.ListDecisionsByMeetings(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("list decisions: %w", err)
	}
	decisionsByMeeting := map[int64][]string{}
	for _, decision := range decisions {
		decisionsByMeeting[decision.MeetingID] = append(decisionsByMeeting[decision.MeetingID], domain.RenderMarkers(decision.Text, speakerLabels))
	}
	tasks, err := s.Tasks.ListByMeetings(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("list tasks: %w", err)
	}
	speakerByID := make(map[int64]domain.Speaker, len(speakers))
	for _, speaker := range speakers {
		speakerByID[speaker.ID] = speaker
	}
	tasksByMeeting := map[int64][]domain.AskTask{}
	for _, task := range tasks {
		owner := ""
		if found := domain.OwnerOf(task, speakerByID); found != nil {
			owner = found.Label
		}
		tasksByMeeting[task.MeetingID] = append(tasksByMeeting[task.MeetingID], domain.AskTask{Text: domain.RenderMarkers(task.Text, speakerLabels), Owner: owner, DueText: task.DueText, Done: task.Done()})
	}
	built := make([]domain.AskMeeting, 0, len(meetings))
	for _, meeting := range meetings {
		item := domain.AskMeeting{
			Label: labels[meeting.ID], RecordedAt: meeting.RecordedAt, DurationMs: meeting.DurationMs,
			Speakers: speakersByMeeting[meeting.ID], Decisions: decisionsByMeeting[meeting.ID], Tasks: tasksByMeeting[meeting.ID],
		}
		if meeting.Summary != nil {
			item.Summary = domain.RenderMarkers(*meeting.Summary, speakerLabels)
		}
		if withLines {
			if item.Lines, err = s.lines(ctx, meeting.ID, speakerLabels); err != nil {
				return nil, err
			}
		}
		built = append(built, item)
	}
	return built, nil
}

func screenLine(scene domain.Scene) domain.AskLine {
	text := ""
	if scene.Description != nil {
		text = *scene.Description
	}
	if scene.VisibleText != nil && *scene.VisibleText != "" {
		text += " Texto visible: " + *scene.VisibleText
	}
	return domain.AskLine{AtMs: scene.StartMs, Text: text, Screen: true}
}

func (s *Service) lines(ctx context.Context, meetingID int64, labels map[int64]string) ([]domain.AskLine, error) {
	segments, err := s.Segments.ListByMeeting(ctx, meetingID)
	if err != nil {
		return nil, fmt.Errorf("list segments: %w", err)
	}
	scenes, err := s.Scenes.ListByMeeting(ctx, meetingID)
	if err != nil {
		return nil, fmt.Errorf("list scenes: %w", err)
	}
	var lines []domain.AskLine
	for _, segment := range segments {
		lines = append(lines, domain.AskLine{AtMs: segment.StartMs, Speaker: labels[segment.SpeakerID], Text: segment.Text})
	}
	for _, scene := range scenes {
		if scene.Described() {
			lines = append(lines, screenLine(scene))
		}
	}
	sort.SliceStable(lines, func(a, b int) bool { return lines[a].AtMs < lines[b].AtMs })
	return lines, nil
}

func (s *Service) passages(ctx context.Context, meetings []domain.Meeting, labels map[int64]string, hits []domain.PassageHit) ([]domain.AskPassage, error) {
	if len(hits) == 0 {
		return nil, nil
	}
	var segmentIDs, sceneIDs, order []int64
	seen := map[int64]bool{}
	for _, hit := range hits {
		if !seen[hit.MeetingID] {
			seen[hit.MeetingID] = true
			order = append(order, hit.MeetingID)
		}
		if hit.SegmentID != 0 {
			segmentIDs = append(segmentIDs, hit.SegmentID)
		}
		if hit.SceneID != 0 {
			sceneIDs = append(sceneIDs, hit.SceneID)
		}
	}
	ids := make([]int64, 0, len(meetings))
	for _, meeting := range meetings {
		ids = append(ids, meeting.ID)
	}
	speakers, err := s.Speakers.ListByMeetings(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("list speakers: %w", err)
	}
	speakerLabels := domain.SpeakerLabels(speakers)
	byMeeting := map[int64][]domain.AskLine{}
	if len(segmentIDs) > 0 {
		segments, err := s.Segments.ListWithNeighbors(ctx, segmentIDs)
		if err != nil {
			return nil, fmt.Errorf("list passage segments: %w", err)
		}
		for _, segment := range segments {
			byMeeting[segment.MeetingID] = append(byMeeting[segment.MeetingID], domain.AskLine{AtMs: segment.StartMs, Speaker: speakerLabels[segment.SpeakerID], Text: segment.Text})
		}
	}
	if len(sceneIDs) > 0 {
		scenes, err := s.Scenes.ListByIDs(ctx, sceneIDs)
		if err != nil {
			return nil, fmt.Errorf("list passage scenes: %w", err)
		}
		for _, scene := range scenes {
			byMeeting[scene.MeetingID] = append(byMeeting[scene.MeetingID], screenLine(scene))
		}
	}
	passages := make([]domain.AskPassage, 0, len(order))
	for _, meetingID := range order {
		lines := byMeeting[meetingID]
		sort.SliceStable(lines, func(a, b int) bool { return lines[a].AtMs < lines[b].AtMs })
		if len(lines) > 0 {
			passages = append(passages, domain.AskPassage{Label: labels[meetingID], Lines: lines})
		}
	}
	return passages, nil
}

func (p *Prepared) Run(ctx context.Context, sink Sink) error {
	labels := domain.AskLabels(p.meetings)
	filter := domain.NewCitationFilter(domain.CitationTargets(p.meetings, labels))
	scenes := map[int64][]domain.Scene{}
	flush := func(parts []domain.StreamPart) error {
		for _, part := range parts {
			if part.Citation != nil {
				cited := Cited{Citation: *part.Citation}
				if _, loaded := scenes[part.Citation.MeetingID]; !loaded {
					found, err := p.service.Scenes.ListByMeeting(ctx, part.Citation.MeetingID)
					if err != nil {
						return fmt.Errorf("list scenes: %w", err)
					}
					scenes[part.Citation.MeetingID] = found
				}
				if scene, ok := domain.SceneAt(scenes[part.Citation.MeetingID], part.Citation.AtMs); ok {
					id := scene.ID
					cited.SceneID = &id
				}
				if err := sink.Cite(cited); err != nil {
					return err
				}
				continue
			}
			if err := sink.Delta(part.Text); err != nil {
				return err
			}
		}
		return nil
	}
	err := p.service.Answerer.Answer(ctx, p.input, func(delta string) error {
		return flush(filter.Push(delta))
	})
	if err != nil {
		return aiError(err)
	}
	if err := flush(filter.Finish()); err != nil {
		return err
	}
	for _, dropped := range filter.Dropped {
		slog.WarnContext(ctx, "citation dropped", "citation", dropped)
	}
	return nil
}

func aiError(err error) error {
	switch {
	case errors.Is(err, ports.ErrAIRefused):
		return fmt.Errorf("%w: %v", domain.ErrAIRefused, err)
	case errors.Is(err, ports.ErrAIInvalid):
		return fmt.Errorf("%w: %v", domain.ErrAIInvalidResponse, err)
	case errors.Is(err, ports.ErrAIUnavailable):
		return fmt.Errorf("%w: %v", domain.ErrAIUnavailable, err)
	}
	return err
}

func (s *Service) Suggestions(ctx context.Context, accountID int64) ([]string, error) {
	meetings, err := s.Meetings.ListWithNotes(ctx, accountID, domain.AskSuggestionMeetings)
	if err != nil {
		return nil, fmt.Errorf("list meetings with notes: %w", err)
	}
	suggestions := []string{}
	for _, meeting := range meetings {
		if len(meeting.SuggestedQuestions) > 0 {
			suggestions = append(suggestions, meeting.SuggestedQuestions[0])
		}
	}
	return suggestions, nil
}
