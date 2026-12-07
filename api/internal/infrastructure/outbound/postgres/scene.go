package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"framenotes/api/internal/domain"
	"framenotes/api/internal/platform/database"

	"github.com/jackc/pgx/v5"
)

const sceneColumns = `s.id, s.meeting_id, s.start_ms, s.frame_ms, s.change_score, s.description, s.visible_text, s.described_at`

type SceneRepository struct {
	db *database.DB
}

func NewSceneRepository(db *database.DB) *SceneRepository {
	return &SceneRepository{db: db}
}

func scanScene(row pgx.Row) (domain.Scene, error) {
	var scene domain.Scene
	err := row.Scan(&scene.ID, &scene.MeetingID, &scene.StartMs, &scene.FrameMs, &scene.ChangeScore, &scene.Description, &scene.VisibleText, &scene.DescribedAt)
	return scene, err
}

func (r *SceneRepository) many(ctx context.Context, action, query string, arguments ...any) ([]domain.Scene, error) {
	rows, err := r.db.Conn(ctx).Query(ctx, query, arguments...)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", action, err)
	}
	defer rows.Close()
	var scenes []domain.Scene
	for rows.Next() {
		scene, err := scanScene(rows)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", action, err)
		}
		scenes = append(scenes, scene)
	}
	return scenes, rows.Err()
}

func (r *SceneRepository) ListByMeeting(ctx context.Context, meetingID int64) ([]domain.Scene, error) {
	return r.many(ctx, "list scenes", `SELECT `+sceneColumns+` FROM scene s WHERE s.meeting_id = $1 ORDER BY s.start_ms, s.id`, meetingID)
}

func (r *SceneRepository) ListByIDs(ctx context.Context, ids []int64) ([]domain.Scene, error) {
	return r.many(ctx, "list scenes by id", `SELECT `+sceneColumns+` FROM scene s WHERE s.id = ANY($1) ORDER BY s.meeting_id, s.start_ms, s.id`, ids)
}

func (r *SceneRepository) Find(ctx context.Context, accountID, meetingID, id int64) (domain.Scene, error) {
	scene, err := scanScene(r.db.Conn(ctx).QueryRow(ctx, `
		SELECT `+sceneColumns+` FROM scene s JOIN meeting m ON m.id = s.meeting_id
		WHERE s.id = $1 AND s.meeting_id = $2 AND m.account_id = $3`, id, meetingID, accountID))
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Scene{}, domain.ErrSceneNotFound
	}
	if err != nil {
		return domain.Scene{}, fmt.Errorf("find scene: %w", err)
	}
	return scene, nil
}

func (r *SceneRepository) ReplaceScenes(ctx context.Context, meetingID int64, drafts []domain.SceneDraft) ([]domain.Scene, error) {
	conn := r.db.Conn(ctx)
	if _, err := conn.Exec(ctx, `DELETE FROM scene WHERE meeting_id = $1`, meetingID); err != nil {
		return nil, fmt.Errorf("clear scenes: %w", err)
	}
	scenes := make([]domain.Scene, 0, len(drafts))
	for _, draft := range drafts {
		scene, err := scanScene(conn.QueryRow(ctx, `
			WITH inserted AS (
				INSERT INTO scene (meeting_id, start_ms, frame_ms, change_score) VALUES ($1, $2, $3, $4) RETURNING *
			) SELECT `+sceneColumns+` FROM inserted s`, meetingID, draft.StartMs, draft.FrameMs, draft.Score))
		if err != nil {
			return nil, fmt.Errorf("insert scene: %w", err)
		}
		scenes = append(scenes, scene)
	}
	return scenes, nil
}

func (r *SceneRepository) SaveDescriptions(ctx context.Context, descriptions []domain.SceneDescription, describedAt time.Time) error {
	for _, description := range descriptions {
		tag, err := r.db.Conn(ctx).Exec(ctx, `
			UPDATE scene SET description = $2, visible_text = $3, described_at = $4 WHERE id = $1`,
			description.SceneID, description.Description, description.VisibleText, describedAt)
		if err != nil {
			return fmt.Errorf("save scene description: %w", err)
		}
		if tag.RowsAffected() == 0 {
			return domain.ErrSceneNotFound
		}
	}
	return nil
}
