package domain

import (
	"slices"
	"time"
)

const TaskTitleMaxLength = 120

var (
	ErrTaskNotFound           = notFound("La tarea no existe.").WithCode("task_not_found")
	ErrTasksGenerationFailed  = unavailable("No se pudieron generar las tareas con la IA. Puedes reintentar.")
	ErrProposalTitle          = invalid("La IA devolvió una tarea con un título vacío o de más de 120 caracteres.")
	ErrProposalNoComments     = invalid("La IA devolvió una tarea sin comentarios de origen.")
	ErrProposalForeignComment = invalid("La IA mencionó un comentario que no es de la ronda.")
	ErrProposalOverlap        = invalid("La IA puso un comentario en una tarea y también como sin cambio pedido.")
	ErrProposalUnclassified   = invalid("La IA dejó comentarios de la ronda sin clasificar.")
)

type TaskStatus string

const (
	TaskStatusOpen   TaskStatus = "open"
	TaskStatusClosed TaskStatus = "closed"
)

type Task struct {
	ID         int64
	ProjectID  int64
	VersionID  int64
	Title      string
	AtMs       int64
	CommentIDs []int64
	CreatedAt  time.Time
}

type TaskDraft struct {
	ProjectID  int64
	VersionID  int64
	Title      string
	AtMs       int64
	CommentIDs []int64
}

type ProposedTask struct {
	Title      string
	CommentIDs []int64
}

type TaskProposal struct {
	Tasks    []ProposedTask
	NoChange []int64
}

type CommentFrame struct {
	Comment Comment
	AtMs    int64
	Image   []byte
}

type TaskInput struct {
	Project       Project
	VersionNumber int
	Comments      []CommentFrame
}

type TaskView struct {
	Task         Task
	OriginNumber int
	Status       TaskStatus
	Carried      bool
	Verification *Verification
}

type TaskBoard struct {
	TasksStatus      TasksStatus
	Tasks            []TaskView
	NoChangeComments []int64
}

func (p TaskProposal) Normalize(roundIDs []int64) (TaskProposal, error) {
	inRound := map[int64]bool{}
	for _, id := range roundIDs {
		inRound[id] = true
	}
	classifiedInTask := map[int64]bool{}
	normalized := TaskProposal{}
	for _, proposed := range p.Tasks {
		title := cleanText(proposed.Title)
		if title == "" || textLength(title) > TaskTitleMaxLength {
			return TaskProposal{}, ErrProposalTitle
		}
		if len(proposed.CommentIDs) == 0 {
			return TaskProposal{}, ErrProposalNoComments
		}
		ids, err := uniqueRoundIDs(proposed.CommentIDs, inRound)
		if err != nil {
			return TaskProposal{}, err
		}
		for _, id := range ids {
			classifiedInTask[id] = true
		}
		normalized.Tasks = append(normalized.Tasks, ProposedTask{Title: title, CommentIDs: ids})
	}
	noChange, err := uniqueRoundIDs(p.NoChange, inRound)
	if err != nil {
		return TaskProposal{}, err
	}
	for _, id := range noChange {
		if classifiedInTask[id] {
			return TaskProposal{}, ErrProposalOverlap
		}
	}
	normalized.NoChange = noChange
	for _, id := range roundIDs {
		if !classifiedInTask[id] && !slices.Contains(noChange, id) {
			return TaskProposal{}, ErrProposalUnclassified
		}
	}
	return normalized, nil
}

func uniqueRoundIDs(ids []int64, inRound map[int64]bool) ([]int64, error) {
	var unique []int64
	for _, id := range ids {
		if !inRound[id] {
			return nil, ErrProposalForeignComment
		}
		if !slices.Contains(unique, id) {
			unique = append(unique, id)
		}
	}
	return unique, nil
}

func (p TaskProposal) Drafts(comments []Comment, rate FrameRate, projectID, versionID int64) []TaskDraft {
	byID := map[int64]Comment{}
	for _, comment := range comments {
		byID[comment.ID] = comment
	}
	drafts := make([]TaskDraft, 0, len(p.Tasks))
	for _, proposed := range p.Tasks {
		ordered := slices.Clone(proposed.CommentIDs)
		slices.SortFunc(ordered, func(a, b int64) int {
			if byID[a].Frame != byID[b].Frame {
				return byID[a].Frame - byID[b].Frame
			}
			return int(a - b)
		})
		drafts = append(drafts, TaskDraft{
			ProjectID:  projectID,
			VersionID:  versionID,
			Title:      proposed.Title,
			AtMs:       byID[ordered[0]].AtMs(rate),
			CommentIDs: ordered,
		})
	}
	slices.SortStableFunc(drafts, func(a, b TaskDraft) int { return int(a.AtMs - b.AtMs) })
	return drafts
}

func TaskStatusOf(verifications []Verification) TaskStatus {
	latest := latestVerification(verifications)
	if latest != nil && latest.Confirmation == ConfirmationClosed {
		return TaskStatusClosed
	}
	return TaskStatusOpen
}

func latestVerification(verifications []Verification) *Verification {
	var latest *Verification
	for i := range verifications {
		if latest == nil || verifications[i].VersionID > latest.VersionID {
			latest = &verifications[i]
		}
	}
	return latest
}

func TaskViews(tasks []Task, verifications []Verification, versions []Version, forVersion *Version) []TaskView {
	byTask := map[int64][]Verification{}
	for _, verification := range verifications {
		byTask[verification.TaskID] = append(byTask[verification.TaskID], verification)
	}
	numbers, lastRequested := map[int64]int{}, 0
	for _, version := range versions {
		numbers[version.ID] = version.Number
		if version.Decision == DecisionChangesRequested {
			lastRequested = max(lastRequested, version.Number)
		}
	}
	views := make([]TaskView, 0, len(tasks))
	for _, task := range tasks {
		history := byTask[task.ID]
		view := TaskView{
			Task:         task,
			OriginNumber: numbers[task.VersionID],
			Status:       TaskStatusOf(history),
		}
		view.Carried = view.OriginNumber < lastRequested
		if forVersion == nil {
			view.Verification = copyVerification(latestVerification(history))
		} else {
			for i := range history {
				if history[i].VersionID == forVersion.ID {
					view.Verification = copyVerification(&history[i])
				}
			}
			if view.Verification == nil && task.VersionID != forVersion.ID {
				continue
			}
		}
		views = append(views, view)
	}
	slices.SortFunc(views, func(a, b TaskView) int {
		if a.Task.AtMs != b.Task.AtMs {
			return int(a.Task.AtMs - b.Task.AtMs)
		}
		return int(a.Task.ID - b.Task.ID)
	})
	return views
}

func copyVerification(verification *Verification) *Verification {
	if verification == nil {
		return nil
	}
	copied := *verification
	return &copied
}

func OpenTasks(tasks []Task, verifications []Verification) []Task {
	views := TaskViews(tasks, verifications, nil, nil)
	open := make([]Task, 0, len(views))
	for _, view := range views {
		if view.Status == TaskStatusOpen {
			open = append(open, view.Task)
		}
	}
	return open
}
