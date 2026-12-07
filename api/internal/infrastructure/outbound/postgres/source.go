package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"framenotes/api/internal/domain"
	"framenotes/api/internal/infrastructure/wire"
	"framenotes/api/internal/platform/database"

	"encoding/json"

	"github.com/jackc/pgx/v5"
)

type SourceRepository struct {
	db *database.DB
}

func NewSourceRepository(db *database.DB) *SourceRepository {
	return &SourceRepository{db: db}
}

const sourceColumns = `id, presentation_id, name, kind, byte_size, page_count, token_count, summary, outline, status, failure, created_at`

func scanSource(row pgx.Row) (domain.Source, error) {
	var source domain.Source
	var kind, status string
	var outline []byte
	err := row.Scan(&source.ID, &source.PresentationID, &source.Name, &kind, &source.ByteSize, &source.PageCount, &source.TokenCount, &source.Summary, &outline, &status, &source.Failure, &source.CreatedAt)
	if err != nil {
		return domain.Source{}, err
	}
	source.Kind, source.Status = domain.SourceKind(kind), domain.SourceStatus(status)
	var entries []wire.Outline
	if err := json.Unmarshal(outline, &entries); err != nil {
		return domain.Source{}, fmt.Errorf("decode source outline: %w", err)
	}
	source.Outline = wire.OutlineTo(entries)
	return source, nil
}

func (r *SourceRepository) Create(ctx context.Context, source domain.Source) (domain.Source, error) {
	row := r.db.Conn(ctx).QueryRow(ctx, `
		INSERT INTO source (presentation_id, name, kind, byte_size, page_count, token_count, summary, outline, status, failure)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10) RETURNING `+sourceColumns,
		source.PresentationID, source.Name, string(source.Kind), source.ByteSize, source.PageCount, source.TokenCount, source.Summary, encode(wire.OutlineFrom(source.Outline)), string(source.Status), source.Failure)
	created, err := scanSource(row)
	if err != nil {
		return domain.Source{}, fmt.Errorf("create source: %w", err)
	}
	return created, nil
}

func (r *SourceRepository) List(ctx context.Context, presentationID int64) ([]domain.Source, error) {
	rows, err := r.db.Conn(ctx).Query(ctx, `SELECT `+sourceColumns+` FROM source WHERE presentation_id = $1 ORDER BY id`, presentationID)
	if err != nil {
		return nil, fmt.Errorf("list sources: %w", err)
	}
	defer rows.Close()
	var sources []domain.Source
	for rows.Next() {
		source, err := scanSource(rows)
		if err != nil {
			return nil, fmt.Errorf("scan source: %w", err)
		}
		sources = append(sources, source)
	}
	return sources, rows.Err()
}

func (r *SourceRepository) Find(ctx context.Context, presentationID, id int64) (domain.Source, error) {
	source, err := scanSource(r.db.Conn(ctx).QueryRow(ctx, `SELECT `+sourceColumns+` FROM source WHERE presentation_id = $1 AND id = $2`, presentationID, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Source{}, domain.ErrSourceNotFound
	}
	if err != nil {
		return domain.Source{}, fmt.Errorf("find source: %w", err)
	}
	return source, nil
}

func (r *SourceRepository) FindByID(ctx context.Context, id int64) (domain.Source, error) {
	source, err := scanSource(r.db.Conn(ctx).QueryRow(ctx, `SELECT `+sourceColumns+` FROM source WHERE id = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Source{}, domain.ErrSourceNotFound
	}
	if err != nil {
		return domain.Source{}, fmt.Errorf("find source: %w", err)
	}
	return source, nil
}

func (r *SourceRepository) Count(ctx context.Context, presentationID int64) (int, error) {
	var count int
	if err := r.db.Conn(ctx).QueryRow(ctx, `SELECT count(*) FROM source WHERE presentation_id = $1`, presentationID).Scan(&count); err != nil {
		return 0, fmt.Errorf("count sources: %w", err)
	}
	return count, nil
}

func (r *SourceRepository) Update(ctx context.Context, source domain.Source) error {
	_, err := r.db.Conn(ctx).Exec(ctx, `
		UPDATE source SET name = $2, page_count = $3, token_count = $4, summary = $5, outline = $6, status = $7, failure = $8 WHERE id = $1`,
		source.ID, source.Name, source.PageCount, source.TokenCount, source.Summary, encode(wire.OutlineFrom(source.Outline)), string(source.Status), source.Failure)
	if err != nil {
		return fmt.Errorf("update source: %w", err)
	}
	return nil
}

func (r *SourceRepository) Delete(ctx context.Context, id int64) error {
	if _, err := r.db.Conn(ctx).Exec(ctx, `DELETE FROM source WHERE id = $1`, id); err != nil {
		return fmt.Errorf("delete source: %w", err)
	}
	return nil
}

func (r *SourceRepository) ReplaceChunks(ctx context.Context, sourceID int64, chunks []domain.Chunk) error {
	conn := r.db.Conn(ctx)
	if _, err := conn.Exec(ctx, `DELETE FROM source_chunk WHERE source_id = $1`, sourceID); err != nil {
		return fmt.Errorf("clear chunks: %w", err)
	}
	for _, chunk := range chunks {
		if _, err := conn.Exec(ctx, `INSERT INTO source_chunk (source_id, position, page, section, text) VALUES ($1, $2, $3, $4, $5)`, sourceID, chunk.Position, chunk.Page, chunk.Section, chunk.Text); err != nil {
			return fmt.Errorf("insert chunk: %w", err)
		}
	}
	return nil
}

func (r *SourceRepository) Chunks(ctx context.Context, sourceID int64) ([]domain.Chunk, error) {
	rows, err := r.db.Conn(ctx).Query(ctx, `SELECT position, page, section, text FROM source_chunk WHERE source_id = $1 ORDER BY position`, sourceID)
	if err != nil {
		return nil, fmt.Errorf("list chunks: %w", err)
	}
	defer rows.Close()
	var chunks []domain.Chunk
	for rows.Next() {
		var chunk domain.Chunk
		if err := rows.Scan(&chunk.Position, &chunk.Page, &chunk.Section, &chunk.Text); err != nil {
			return nil, fmt.Errorf("scan chunk: %w", err)
		}
		chunks = append(chunks, chunk)
	}
	return chunks, rows.Err()
}

func (r *SourceRepository) Search(ctx context.Context, presentationID int64, words []string, limit int) ([]domain.Passage, error) {
	if len(words) == 0 {
		return nil, nil
	}
	rows, err := r.db.Conn(ctx).Query(ctx, `
		SELECT s.id, s.name, c.page, c.section, c.text
		FROM source_chunk c
		JOIN source s ON s.id = c.source_id
		CROSS JOIN LATERAL to_tsquery('spanish_unaccent'::regconfig, $2) q
		WHERE s.presentation_id = $1 AND c.search @@ q
		ORDER BY ts_rank(c.search, q) DESC, s.id, c.position
		LIMIT $3`, presentationID, tsQuery(words), limit)
	if err != nil {
		return nil, fmt.Errorf("search sources: %w", err)
	}
	defer rows.Close()
	var passages []domain.Passage
	for rows.Next() {
		var passage domain.Passage
		if err := rows.Scan(&passage.SourceID, &passage.SourceName, &passage.Page, &passage.Section, &passage.Text); err != nil {
			return nil, fmt.Errorf("scan passage: %w", err)
		}
		passages = append(passages, passage)
	}
	return passages, rows.Err()
}

func tsQuery(words []string) string {
	cleaned := make([]string, 0, len(words))
	for _, word := range words {
		var builder strings.Builder
		for _, r := range word {
			if r == '\'' || r == '&' || r == '|' || r == '!' || r == ':' || r == '(' || r == ')' || r == '\\' || r == '<' || r == '>' {
				continue
			}
			builder.WriteRune(r)
		}
		if builder.Len() > 0 {
			cleaned = append(cleaned, "'"+builder.String()+"':*")
		}
	}
	return strings.Join(cleaned, " | ")
}

func (r *SourceRepository) Pending(ctx context.Context) ([]int64, error) {
	rows, err := r.db.Conn(ctx).Query(ctx, `SELECT id FROM source WHERE status = 'processing' ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("list pending sources: %w", err)
	}
	return pgx.CollectRows(rows, pgx.RowTo[int64])
}
