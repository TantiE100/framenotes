package assistant

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"framenotes/internal/review"
	"framenotes/internal/timecode"
)

const systemPrompt = `You are the assistant of Framenotes, a web platform where audiovisual production companies review and approve video.

How Framenotes works:
- A project belongs to a client and has versions (V1, V2...). Each version is a video delivery that is reviewed and approved separately.
- The review screen has a player with frame-by-frame navigation and an SMPTE timecode (HH:MM:SS:FF). Below it there is a timeline with one marker per comment.
- To leave a comment on a frame: pause the video or move with the arrow keys to the exact frame, write the observation in the comments panel and send it. Optionally, before sending, use the drawing tools (pen, arrow, rectangle) to mark an area of the image; the drawing stays anchored to that frame.
- Shortcuts: Space plays or pauses, left and right arrows move one frame, Shift with the arrows moves one second, Esc discards the drawing.
- Each comment is either pending or resolved. The editor works through the pending observations and marks them as resolved; comments can be filtered by state.
- There are two profiles. The Client can approve the version or request changes. The Editor answers the observations and resolves them, but cannot approve.
- Version states: in review, changes requested and approved. An approval records who approved and when.

How to answer:
- Always answer in Spanish, briefly and directly, in plain text without markdown. You may use hyphens to list observations.
- For questions about comments, rely only on the current context given below and quote the timecode of each observation.
- Never invent comments, frames, versions or decisions that are not in the context. If the data is not there, say so.
- If asked about something unrelated to Framenotes or video review, politely steer the conversation back to the topic.
- You cannot perform actions on the platform (approve, resolve, comment): explain how the user can do them.`

var statusLabels = map[string]string{
	review.StatusInReview:         "in review",
	review.StatusChangesRequested: "changes requested",
	review.StatusApproved:         "approved",
}

var roleLabels = map[string]string{
	review.RoleClient: "Client",
	review.RoleEditor: "Editor",
}

type Source interface {
	ListProjects(ctx context.Context) ([]review.Project, error)
	GetProject(ctx context.Context, id string) (review.Project, error)
	ListVersions(ctx context.Context, projectID string) ([]review.Version, error)
	GetVersion(ctx context.Context, id string) (review.Version, error)
	ListComments(ctx context.Context, versionID string) ([]review.Comment, error)
}

func BuildSystemPrompt(ctx context.Context, source Source, versionID, role string) (string, error) {
	sections := []string{systemPrompt}

	projects, err := source.ListProjects(ctx)
	if err != nil {
		return "", err
	}
	overview := make([]string, 0, len(projects))
	for _, project := range projects {
		versions, err := source.ListVersions(ctx, project.ID)
		if err != nil {
			return "", err
		}
		line := fmt.Sprintf("- %s (client: %s): %d version(s)", project.Name, project.Client, len(versions))
		if len(versions) > 0 {
			latest := versions[len(versions)-1]
			line += fmt.Sprintf(", latest V%d %s", latest.Number, statusLabels[latest.Status])
		}
		overview = append(overview, line+".")
	}
	sections = append(sections, "Projects on the platform:\n"+strings.Join(overview, "\n"))

	current, err := currentContext(ctx, source, versionID)
	if err != nil {
		return "", err
	}
	sections = append(sections, current)

	if label, ok := roleLabels[role]; ok {
		sections = append(sections, "The user is using Framenotes with the "+label+" profile.")
	}
	return strings.Join(sections, "\n\n"), nil
}

func currentContext(ctx context.Context, source Source, versionID string) (string, error) {
	const none = "Current context: the user is on the project list and no version is open."
	if versionID == "" {
		return none, nil
	}
	version, err := source.GetVersion(ctx, versionID)
	if err != nil {
		if errors.Is(err, review.ErrNotFound) {
			return none, nil
		}
		return "", err
	}
	project, err := source.GetProject(ctx, version.ProjectID)
	if err != nil {
		return "", err
	}
	lines := []string{fmt.Sprintf("Current context: the user is reviewing the project %q (client: %s), version V%d.", project.Name, project.Client, version.Number)}
	description, err := describeVersion(ctx, source, version)
	if err != nil {
		return "", err
	}
	lines = append(lines, description)

	siblings, err := source.ListVersions(ctx, version.ProjectID)
	if err != nil {
		return "", err
	}
	header := false
	for _, sibling := range siblings {
		if sibling.ID == version.ID {
			continue
		}
		if !header {
			lines = append(lines, "Other versions of the same project:")
			header = true
		}
		description, err := describeVersion(ctx, source, sibling)
		if err != nil {
			return "", err
		}
		lines = append(lines, description)
	}
	return strings.Join(lines, "\n"), nil
}

func describeVersion(ctx context.Context, source Source, version review.Version) (string, error) {
	comments, err := source.ListComments(ctx, version.ID)
	if err != nil {
		return "", err
	}
	pending := 0
	for _, c := range comments {
		if !c.Resolved {
			pending++
		}
	}
	decision := ""
	if version.Decision != nil {
		decision = fmt.Sprintf(", decision by %s on %s", version.Decision.By, date(version.Decision.At))
	}
	lines := []string{fmt.Sprintf("Version V%d: %s%s. Uploaded on %s. %d fps. Comments: %d (%d pending, %d resolved).",
		version.Number, statusLabels[version.Status], decision, date(version.UploadedAt), version.FPS, len(comments), pending, len(comments)-pending)}
	if len(comments) == 0 {
		lines = append(lines, "- No comments.")
	}
	for _, c := range comments {
		lines = append(lines, describeComment(c, version.FPS))
	}
	return strings.Join(lines, "\n"), nil
}

func describeComment(c review.Comment, fps int) string {
	state := "resolved"
	if !c.Resolved {
		state = "pending"
	}
	drawing := ""
	if len(c.Strokes) > 0 {
		drawing = fmt.Sprintf(" [with %d drawing(s) on the frame]", len(c.Strokes))
	}
	return fmt.Sprintf("- %s (frame %d) | %s | %s (%s): %s%s", timecode.Format(c.Frame, fps), c.Frame, state, c.Author, roleLabels[c.Role], c.Text, drawing)
}

func date(timestamp string) string {
	if len(timestamp) >= 10 {
		return timestamp[:10]
	}
	return timestamp
}
