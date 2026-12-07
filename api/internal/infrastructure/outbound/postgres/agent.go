package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"framenotes/api/internal/domain"
	"framenotes/api/internal/infrastructure/wire"
	"framenotes/api/internal/platform/database"

	"github.com/jackc/pgx/v5"
)

type AgentRepository struct {
	db *database.DB
}

func NewAgentRepository(db *database.DB) *AgentRepository {
	return &AgentRepository{db: db}
}

const runColumns = `id, presentation_id, kind, status, request, selection, confirmed, text, outline, slide_ids, applied_preference_ids, suggestions, confirmation,
	failure_message, failure_code, revision_id, model, turns, input_tokens, output_tokens, cache_write_tokens, cache_read_tokens, started_at, finished_at`

func scanRun(row pgx.Row) (domain.Run, error) {
	var run domain.Run
	var kind, status string
	var selection, outline, slideIDs, preferences, suggestions, confirmation []byte
	var failureMessage, failureCode *string
	if err := row.Scan(&run.ID, &run.PresentationID, &kind, &status, &run.Request, &selection, &run.Confirmed, &run.Text, &outline, &slideIDs, &preferences, &suggestions, &confirmation,
		&failureMessage, &failureCode, &run.RevisionID, &run.Model, &run.Turns, &run.Usage.Input, &run.Usage.Output, &run.Usage.CacheWrite, &run.Usage.CacheRead, &run.StartedAt, &run.FinishedAt); err != nil {
		return domain.Run{}, err
	}
	run.Kind, run.Status = domain.RunKind(kind), domain.RunStatus(status)
	if selection != nil {
		var item wire.Selection
		if err := json.Unmarshal(selection, &item); err != nil {
			return domain.Run{}, fmt.Errorf("decode run selection: %w", err)
		}
		run.Selection = &domain.Selection{SlideID: item.SlideID, ElementID: item.ElementID}
	}
	if outline != nil {
		var item wire.RunOutline
		if err := json.Unmarshal(outline, &item); err != nil {
			return domain.Run{}, fmt.Errorf("decode run outline: %w", err)
		}
		converted := item.ToDomain()
		run.Outline = &converted
	}
	if confirmation != nil {
		var item wire.Confirmation
		if err := json.Unmarshal(confirmation, &item); err != nil {
			return domain.Run{}, fmt.Errorf("decode run confirmation: %w", err)
		}
		run.Confirmation = &domain.Confirmation{Summary: item.Summary, SlideIDs: item.SlideIDs}
	}
	run.SlideIDs, run.Preferences, run.Suggestions = decodeInts(slideIDs), decodeInts(preferences), decodeStrings(suggestions)
	if failureMessage != nil {
		code := ""
		if failureCode != nil {
			code = *failureCode
		}
		run.Failure = &domain.Failure{Message: *failureMessage, Code: code}
	}
	return run, nil
}

type runArgs struct {
	selection, outline, confirmation []byte
	failureMessage, failureCode      *string
}

func encodeRunParts(run domain.Run) runArgs {
	var parts runArgs
	if run.Selection != nil {
		parts.selection = encode(wire.Selection{SlideID: run.Selection.SlideID, ElementID: run.Selection.ElementID})
	}
	if run.Outline != nil {
		parts.outline = encode(wire.RunOutlineFrom(*run.Outline))
	}
	if run.Confirmation != nil {
		ids := run.Confirmation.SlideIDs
		if ids == nil {
			ids = []int64{}
		}
		parts.confirmation = encode(wire.Confirmation{Summary: run.Confirmation.Summary, SlideIDs: ids})
	}
	if run.Failure != nil {
		parts.failureMessage, parts.failureCode = &run.Failure.Message, &run.Failure.Code
	}
	return parts
}

func nonNilInts(values []int64) []int64 {
	if values == nil {
		return []int64{}
	}
	return values
}

func nonNilStrings(values []string) []string {
	if values == nil {
		return []string{}
	}
	return values
}

func (r *AgentRepository) CreateRun(ctx context.Context, run domain.Run) (domain.Run, error) {
	parts := encodeRunParts(run)
	created, err := scanRun(r.db.Conn(ctx).QueryRow(ctx, `
		INSERT INTO agent_run (presentation_id, kind, status, request, selection, confirmed, model) VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING `+runColumns,
		run.PresentationID, string(run.Kind), string(run.Status), run.Request, parts.selection, run.Confirmed, run.Model))
	if err != nil {
		return domain.Run{}, fmt.Errorf("create run: %w", err)
	}
	return created, nil
}

func (r *AgentRepository) loadSteps(ctx context.Context, run *domain.Run) error {
	rows, err := r.db.Conn(ctx).Query(ctx, `SELECT id, run_id, position, tool, summary, status, slide_ids, error, created_at, finished_at FROM agent_step WHERE run_id = $1 ORDER BY position`, run.ID)
	if err != nil {
		return fmt.Errorf("list steps: %w", err)
	}
	defer rows.Close()
	run.Steps = nil
	for rows.Next() {
		var step domain.Step
		var tool, status string
		var slideIDs []byte
		if err := rows.Scan(&step.ID, &step.RunID, &step.Position, &tool, &step.Summary, &status, &slideIDs, &step.Error, &step.CreatedAt, &step.FinishedAt); err != nil {
			return fmt.Errorf("scan step: %w", err)
		}
		step.Tool, step.Status, step.SlideIDs = domain.Tool(tool), domain.StepStatus(status), decodeInts(slideIDs)
		run.Steps = append(run.Steps, step)
	}
	return rows.Err()
}

func (r *AgentRepository) loadOffer(ctx context.Context, run *domain.Run) error {
	var offer domain.Offer
	var category, status string
	err := r.db.Conn(ctx).QueryRow(ctx, `SELECT id, run_id, account_id, presentation_id, category, text, status FROM preference_offer WHERE run_id = $1 ORDER BY id DESC LIMIT 1`, run.ID).
		Scan(&offer.ID, &offer.RunID, &offer.AccountID, &offer.PresentationID, &category, &offer.Text, &status)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("load run offer: %w", err)
	}
	offer.Category, offer.Status = domain.PreferenceCategory(category), domain.OfferStatus(status)
	run.Offer = &offer
	return nil
}

func (r *AgentRepository) hydrate(ctx context.Context, run *domain.Run) error {
	if err := r.loadSteps(ctx, run); err != nil {
		return err
	}
	return r.loadOffer(ctx, run)
}

func (r *AgentRepository) singleRun(ctx context.Context, sql string, args ...any) (*domain.Run, error) {
	run, err := scanRun(r.db.Conn(ctx).QueryRow(ctx, sql, args...))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("find run: %w", err)
	}
	if err := r.hydrate(ctx, &run); err != nil {
		return nil, err
	}
	return &run, nil
}

func (r *AgentRepository) FindRun(ctx context.Context, presentationID, id int64) (domain.Run, error) {
	run, err := r.singleRun(ctx, `SELECT `+runColumns+` FROM agent_run WHERE presentation_id = $1 AND id = $2`, presentationID, id)
	if err != nil {
		return domain.Run{}, err
	}
	if run == nil {
		return domain.Run{}, domain.ErrRunNotFound
	}
	return *run, nil
}

func (r *AgentRepository) FindRunByID(ctx context.Context, id int64) (domain.Run, error) {
	run, err := r.singleRun(ctx, `SELECT `+runColumns+` FROM agent_run WHERE id = $1`, id)
	if err != nil {
		return domain.Run{}, err
	}
	if run == nil {
		return domain.Run{}, domain.ErrRunNotFound
	}
	return *run, nil
}

func (r *AgentRepository) ActiveRun(ctx context.Context, presentationID int64) (*domain.Run, error) {
	return r.singleRun(ctx, `SELECT `+runColumns+` FROM agent_run WHERE presentation_id = $1 AND status IN ('running', 'awaiting_confirmation') ORDER BY id DESC LIMIT 1`, presentationID)
}

func (r *AgentRepository) LastRun(ctx context.Context, presentationID int64) (*domain.Run, error) {
	return r.singleRun(ctx, `SELECT `+runColumns+` FROM agent_run WHERE presentation_id = $1 ORDER BY id DESC LIMIT 1`, presentationID)
}

func (r *AgentRepository) runs(ctx context.Context, sql string, args ...any) ([]domain.Run, error) {
	rows, err := r.db.Conn(ctx).Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("list runs: %w", err)
	}
	var runs []domain.Run
	for rows.Next() {
		run, err := scanRun(rows)
		if err != nil {
			rows.Close()
			return nil, fmt.Errorf("scan run: %w", err)
		}
		runs = append(runs, run)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for index := range runs {
		if err := r.hydrate(ctx, &runs[index]); err != nil {
			return nil, err
		}
	}
	return runs, nil
}

func (r *AgentRepository) RunPage(ctx context.Context, presentationID int64, before int64, limit int) ([]domain.Run, bool, error) {
	runs, err := r.runs(ctx, `SELECT `+runColumns+` FROM agent_run WHERE presentation_id = $1 AND ($2 = 0 OR id < $2) ORDER BY id DESC LIMIT $3`, presentationID, before, limit+1)
	if err != nil {
		return nil, false, err
	}
	if len(runs) > limit {
		return runs[:limit], true, nil
	}
	return runs, false, nil
}

func (r *AgentRepository) RecentRuns(ctx context.Context, presentationID, beforeID int64, limit int) ([]domain.Run, error) {
	runs, err := r.runs(ctx, `SELECT `+runColumns+` FROM agent_run WHERE presentation_id = $1 AND id < $2 ORDER BY id DESC LIMIT $3`, presentationID, beforeID, limit)
	if err != nil {
		return nil, err
	}
	for left, right := 0, len(runs)-1; left < right; left, right = left+1, right-1 {
		runs[left], runs[right] = runs[right], runs[left]
	}
	return runs, nil
}

func (r *AgentRepository) UpdateRun(ctx context.Context, run domain.Run) error {
	parts := encodeRunParts(run)
	_, err := r.db.Conn(ctx).Exec(ctx, `
		UPDATE agent_run SET status = $2, confirmed = $3, text = $4, outline = $5, slide_ids = $6, applied_preference_ids = $7, suggestions = $8, confirmation = $9,
			failure_message = $10, failure_code = $11, revision_id = $12, turns = $13, input_tokens = $14, output_tokens = $15, cache_write_tokens = $16, cache_read_tokens = $17, finished_at = $18
		WHERE id = $1`,
		run.ID, string(run.Status), run.Confirmed, run.Text, parts.outline, encode(nonNilInts(run.SlideIDs)), encode(nonNilInts(run.Preferences)), encode(nonNilStrings(run.Suggestions)), parts.confirmation,
		parts.failureMessage, parts.failureCode, run.RevisionID, run.Turns, run.Usage.Input, run.Usage.Output, run.Usage.CacheWrite, run.Usage.CacheRead, run.FinishedAt)
	if err != nil {
		return fmt.Errorf("update run: %w", err)
	}
	return nil
}

func (r *AgentRepository) CloseAwaiting(ctx context.Context, presentationID int64) error {
	if _, err := r.db.Conn(ctx).Exec(ctx, `UPDATE agent_run SET status = 'completed', finished_at = COALESCE(finished_at, NOW()) WHERE presentation_id = $1 AND status = 'awaiting_confirmation'`, presentationID); err != nil {
		return fmt.Errorf("close awaiting runs: %w", err)
	}
	return nil
}

func (r *AgentRepository) FailInterrupted(ctx context.Context, failure domain.Failure) (int, error) {
	tag, err := r.db.Conn(ctx).Exec(ctx, `UPDATE agent_run SET status = 'failed', failure_message = $1, failure_code = $2, finished_at = NOW() WHERE status = 'running'`, failure.Message, failure.Code)
	if err != nil {
		return 0, fmt.Errorf("fail interrupted runs: %w", err)
	}
	if _, err := r.db.Conn(ctx).Exec(ctx, `UPDATE agent_step SET status = 'failed', finished_at = NOW() WHERE status = 'running'`); err != nil {
		return 0, fmt.Errorf("fail interrupted steps: %w", err)
	}
	return int(tag.RowsAffected()), nil
}

func (r *AgentRepository) CreateStep(ctx context.Context, step domain.Step) (domain.Step, error) {
	err := r.db.Conn(ctx).QueryRow(ctx, `
		INSERT INTO agent_step (run_id, position, tool, summary, status, slide_ids, error, finished_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING id, created_at`,
		step.RunID, step.Position, string(step.Tool), step.Summary, string(step.Status), encode(nonNilInts(step.SlideIDs)), step.Error, step.FinishedAt).Scan(&step.ID, &step.CreatedAt)
	if err != nil {
		return domain.Step{}, fmt.Errorf("create step: %w", err)
	}
	return step, nil
}

func (r *AgentRepository) UpdateStep(ctx context.Context, step domain.Step) error {
	if _, err := r.db.Conn(ctx).Exec(ctx, `UPDATE agent_step SET summary = $2, status = $3, slide_ids = $4, error = $5, finished_at = $6 WHERE id = $1`,
		step.ID, step.Summary, string(step.Status), encode(nonNilInts(step.SlideIDs)), step.Error, step.FinishedAt); err != nil {
		return fmt.Errorf("update step: %w", err)
	}
	return nil
}

func (r *AgentRepository) CreateOffer(ctx context.Context, offer domain.Offer) (domain.Offer, error) {
	err := r.db.Conn(ctx).QueryRow(ctx, `
		INSERT INTO preference_offer (run_id, account_id, presentation_id, category, text, status) VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`,
		offer.RunID, offer.AccountID, offer.PresentationID, string(offer.Category), offer.Text, string(offer.Status)).Scan(&offer.ID)
	if err != nil {
		return domain.Offer{}, fmt.Errorf("create offer: %w", err)
	}
	return offer, nil
}

func (r *AgentRepository) FindOffer(ctx context.Context, presentationID, id int64) (domain.Offer, error) {
	var offer domain.Offer
	var category, status string
	err := r.db.Conn(ctx).QueryRow(ctx, `SELECT id, run_id, account_id, presentation_id, category, text, status FROM preference_offer WHERE presentation_id = $1 AND id = $2`, presentationID, id).
		Scan(&offer.ID, &offer.RunID, &offer.AccountID, &offer.PresentationID, &category, &offer.Text, &status)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Offer{}, domain.ErrOfferNotFound
	}
	if err != nil {
		return domain.Offer{}, fmt.Errorf("find offer: %w", err)
	}
	offer.Category, offer.Status = domain.PreferenceCategory(category), domain.OfferStatus(status)
	return offer, nil
}

func (r *AgentRepository) UpdateOffer(ctx context.Context, offer domain.Offer, status domain.OfferStatus) error {
	if _, err := r.db.Conn(ctx).Exec(ctx, `UPDATE preference_offer SET status = $2, decided_at = $3 WHERE id = $1`, offer.ID, string(status), time.Now()); err != nil {
		return fmt.Errorf("update offer: %w", err)
	}
	return nil
}
