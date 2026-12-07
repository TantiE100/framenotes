package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"framenotes/api/internal/domain"
	"framenotes/api/internal/domain/ports"
	"framenotes/api/internal/infrastructure/wire"
	"framenotes/api/internal/platform/database"

	"github.com/jackc/pgx/v5"
)

type DatasetRepository struct {
	db *database.DB
}

func NewDatasetRepository(db *database.DB) *DatasetRepository {
	return &DatasetRepository{db: db}
}

const datasetColumns = `id, presentation_id, name, file_name, media_type, path, sheet, sheets, columns, row_count, version, findings, findings_status, created_at, updated_at`

func scanDataset(row pgx.Row) (domain.Dataset, error) {
	var dataset domain.Dataset
	var sheets, columns, findings []byte
	var status string
	if err := row.Scan(&dataset.ID, &dataset.PresentationID, &dataset.Name, &dataset.FileName, &dataset.MediaType, &dataset.Path, &dataset.Sheet, &sheets, &columns,
		&dataset.RowCount, &dataset.Version, &findings, &status, &dataset.CreatedAt, &dataset.UpdatedAt); err != nil {
		return domain.Dataset{}, err
	}
	dataset.FindingsStatus = domain.FindingsStatus(status)
	var sheetItems []wire.Sheet
	var columnItems []wire.Column
	var findingItems []wire.Finding
	for _, target := range []struct {
		raw  []byte
		into any
	}{{sheets, &sheetItems}, {columns, &columnItems}, {findings, &findingItems}} {
		if err := json.Unmarshal(target.raw, target.into); err != nil {
			return domain.Dataset{}, fmt.Errorf("decode dataset json: %w", err)
		}
	}
	dataset.Sheets, dataset.Columns, dataset.Findings = wire.SheetsTo(sheetItems), wire.ColumnsTo(columnItems), wire.FindingsTo(findingItems)
	return dataset, nil
}

func encodeRow(columns []domain.Column, cells []any) []byte {
	object := make(map[string]any, len(columns))
	for index, column := range columns {
		if index < len(cells) && cells[index] != nil {
			if moment, ok := cells[index].(time.Time); ok {
				object[column.Key] = moment.Format("2006-01-02")
				continue
			}
			object[column.Key] = cells[index]
		}
	}
	return encode(object)
}

func (r *DatasetRepository) insertRows(ctx context.Context, datasetID int64, columns []domain.Column, rows [][]any) error {
	conn := r.db.Conn(ctx)
	for start := 0; start < len(rows); start += 500 {
		end := min(start+500, len(rows))
		batch := make([]int32, 0, end-start)
		cells := make([][]byte, 0, end-start)
		for index := start; index < end; index++ {
			batch = append(batch, int32(index+1))
			cells = append(cells, encodeRow(columns, rows[index]))
		}
		texts := make([]string, len(cells))
		for index, cell := range cells {
			texts[index] = string(cell)
		}
		if _, err := conn.Exec(ctx, `
			INSERT INTO data_row (dataset_id, position, cells)
			SELECT $1, p, c::jsonb FROM unnest($2::int[], $3::text[]) AS t(p, c)`, datasetID, batch, texts); err != nil {
			return fmt.Errorf("insert data rows: %w", err)
		}
	}
	return nil
}

func (r *DatasetRepository) Create(ctx context.Context, dataset domain.Dataset, rows [][]any) (domain.Dataset, error) {
	row := r.db.Conn(ctx).QueryRow(ctx, `
		INSERT INTO dataset (presentation_id, name, file_name, media_type, path, sheet, sheets, columns, row_count, findings, findings_status)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11) RETURNING `+datasetColumns,
		dataset.PresentationID, dataset.Name, dataset.FileName, dataset.MediaType, dataset.Path, dataset.Sheet, encode(wire.SheetsFrom(dataset.Sheets)),
		encode(wire.ColumnsFrom(dataset.Columns)), len(rows), encode(wire.FindingsFrom(dataset.Findings)), string(dataset.FindingsStatus))
	created, err := scanDataset(row)
	if err != nil {
		return domain.Dataset{}, fmt.Errorf("create dataset: %w", err)
	}
	if err := r.insertRows(ctx, created.ID, created.Columns, rows); err != nil {
		return domain.Dataset{}, err
	}
	return created, nil
}

func (r *DatasetRepository) List(ctx context.Context, presentationID int64) ([]domain.Dataset, error) {
	rows, err := r.db.Conn(ctx).Query(ctx, `SELECT `+datasetColumns+` FROM dataset WHERE presentation_id = $1 ORDER BY id`, presentationID)
	if err != nil {
		return nil, fmt.Errorf("list datasets: %w", err)
	}
	defer rows.Close()
	var datasets []domain.Dataset
	for rows.Next() {
		dataset, err := scanDataset(rows)
		if err != nil {
			return nil, fmt.Errorf("scan dataset: %w", err)
		}
		datasets = append(datasets, dataset)
	}
	return datasets, rows.Err()
}

func (r *DatasetRepository) Find(ctx context.Context, presentationID, id int64) (domain.Dataset, error) {
	dataset, err := scanDataset(r.db.Conn(ctx).QueryRow(ctx, `SELECT `+datasetColumns+` FROM dataset WHERE presentation_id = $1 AND id = $2`, presentationID, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Dataset{}, domain.ErrDatasetNotFound
	}
	if err != nil {
		return domain.Dataset{}, fmt.Errorf("find dataset: %w", err)
	}
	return dataset, nil
}

func (r *DatasetRepository) FindByID(ctx context.Context, id int64) (domain.Dataset, error) {
	dataset, err := scanDataset(r.db.Conn(ctx).QueryRow(ctx, `SELECT `+datasetColumns+` FROM dataset WHERE id = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Dataset{}, domain.ErrDatasetNotFound
	}
	if err != nil {
		return domain.Dataset{}, fmt.Errorf("find dataset: %w", err)
	}
	return dataset, nil
}

func (r *DatasetRepository) Count(ctx context.Context, presentationID int64) (int, error) {
	var count int
	if err := r.db.Conn(ctx).QueryRow(ctx, `SELECT count(*) FROM dataset WHERE presentation_id = $1`, presentationID).Scan(&count); err != nil {
		return 0, fmt.Errorf("count datasets: %w", err)
	}
	return count, nil
}

func (r *DatasetRepository) Replace(ctx context.Context, dataset domain.Dataset, rows [][]any) error {
	conn := r.db.Conn(ctx)
	if _, err := conn.Exec(ctx, `DELETE FROM data_row WHERE dataset_id = $1`, dataset.ID); err != nil {
		return fmt.Errorf("clear data rows: %w", err)
	}
	_, err := conn.Exec(ctx, `
		UPDATE dataset SET name = $2, file_name = $3, media_type = $4, path = $5, sheet = $6, sheets = $7, columns = $8, row_count = $9,
			version = version + 1, findings = $10, findings_status = $11, updated_at = NOW() WHERE id = $1`,
		dataset.ID, dataset.Name, dataset.FileName, dataset.MediaType, dataset.Path, dataset.Sheet, encode(wire.SheetsFrom(dataset.Sheets)),
		encode(wire.ColumnsFrom(dataset.Columns)), len(rows), encode(wire.FindingsFrom(dataset.Findings)), string(dataset.FindingsStatus))
	if err != nil {
		return fmt.Errorf("replace dataset: %w", err)
	}
	return r.insertRows(ctx, dataset.ID, dataset.Columns, rows)
}

func (r *DatasetRepository) SetFindings(ctx context.Context, id int64, findings []domain.Finding, status domain.FindingsStatus) error {
	if _, err := r.db.Conn(ctx).Exec(ctx, `UPDATE dataset SET findings = $2, findings_status = $3 WHERE id = $1`, id, encode(wire.FindingsFrom(findings)), string(status)); err != nil {
		return fmt.Errorf("set findings: %w", err)
	}
	return nil
}

func (r *DatasetRepository) Delete(ctx context.Context, id int64) error {
	if _, err := r.db.Conn(ctx).Exec(ctx, `DELETE FROM dataset WHERE id = $1`, id); err != nil {
		return fmt.Errorf("delete dataset: %w", err)
	}
	return nil
}

func (r *DatasetRepository) PendingFindings(ctx context.Context) ([]int64, error) {
	rows, err := r.db.Conn(ctx).Query(ctx, `SELECT id FROM dataset WHERE findings_status = 'pending' ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("list pending findings: %w", err)
	}
	return pgx.CollectRows(rows, pgx.RowTo[int64])
}

const previewRows = domain.PreviewRows

func (r *DatasetRepository) Preview(ctx context.Context, datasetID int64, columns []domain.Column) ([][]any, error) {
	rows, err := r.db.Conn(ctx).Query(ctx, `SELECT cells FROM data_row WHERE dataset_id = $1 ORDER BY position LIMIT $2`, datasetID, previewRows)
	if err != nil {
		return nil, fmt.Errorf("preview dataset: %w", err)
	}
	defer rows.Close()
	preview := [][]any{}
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			return nil, fmt.Errorf("scan preview: %w", err)
		}
		var cells map[string]any
		if err := json.Unmarshal(raw, &cells); err != nil {
			return nil, fmt.Errorf("decode preview: %w", err)
		}
		line := make([]any, len(columns))
		for index, column := range columns {
			line[index] = cells[column.Key]
		}
		preview = append(preview, line)
	}
	return preview, rows.Err()
}

const profileSamples = 8

func (r *DatasetRepository) Profile(ctx context.Context, dataset domain.Dataset) ([]ports.ColumnProfile, error) {
	conn := r.db.Conn(ctx)
	profiles := make([]ports.ColumnProfile, 0, len(dataset.Columns))
	for _, column := range dataset.Columns {
		var summary string
		var err error
		switch column.Type {
		case domain.ColumnNumber:
			var minimum, maximum, average *float64
			err = conn.QueryRow(ctx, `SELECT min((cells->>$2)::float8), max((cells->>$2)::float8), avg((cells->>$2)::float8) FROM data_row WHERE dataset_id = $1`, dataset.ID, column.Key).Scan(&minimum, &maximum, &average)
			if err == nil && minimum != nil {
				summary = fmt.Sprintf("mínimo %s, máximo %s, promedio %s", numberText(*minimum), numberText(*maximum), numberText(*average))
			}
		case domain.ColumnDate:
			var first, last *string
			err = conn.QueryRow(ctx, `SELECT min((cells->>$2)::date)::text, max((cells->>$2)::date)::text FROM data_row WHERE dataset_id = $1`, dataset.ID, column.Key).Scan(&first, &last)
			if err == nil && first != nil {
				summary = "de " + *first + " a " + *last
			}
		default:
			var distinct int
			var samples []string
			err = conn.QueryRow(ctx, `SELECT count(DISTINCT cells->>$2) FROM data_row WHERE dataset_id = $1`, dataset.ID, column.Key).Scan(&distinct)
			if err == nil {
				var rows pgx.Rows
				rows, err = conn.Query(ctx, `
					SELECT v FROM (SELECT cells->>$2 AS v, count(*) AS n FROM data_row WHERE dataset_id = $1 GROUP BY 1) t WHERE v IS NOT NULL ORDER BY n DESC, v LIMIT $3`, dataset.ID, column.Key, profileSamples)
				if err == nil {
					samples, err = pgx.CollectRows(rows, pgx.RowTo[string])
				}
			}
			if err == nil {
				summary = fmt.Sprintf("%d valores distintos", distinct)
				if distinct <= profileSamples {
					summary += ": " + joinSamples(samples)
				} else {
					summary += "; más frecuentes: " + joinSamples(samples)
				}
			}
		}
		if err != nil {
			return nil, fmt.Errorf("profile column %s: %w", column.Key, err)
		}
		profiles = append(profiles, ports.ColumnProfile{Column: column, Summary: summary})
	}
	return profiles, nil
}

func (r *DatasetRepository) TextValues(ctx context.Context, datasetID int64, columns []domain.Column) ([]string, error) {
	var values []string
	for _, column := range columns {
		if column.Type != domain.ColumnText {
			continue
		}
		rows, err := r.db.Conn(ctx).Query(ctx, `SELECT DISTINCT cells->>$2 FROM data_row WHERE dataset_id = $1 AND cells->>$2 IS NOT NULL LIMIT 500`, datasetID, column.Key)
		if err != nil {
			return nil, fmt.Errorf("list text values: %w", err)
		}
		found, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			return nil, fmt.Errorf("read text values: %w", err)
		}
		values = append(values, found...)
	}
	return values, nil
}

func (r *DatasetRepository) Copy(ctx context.Context, datasetID, presentationID int64, path string) (domain.Dataset, error) {
	conn := r.db.Conn(ctx)
	copied, err := scanDataset(conn.QueryRow(ctx, `
		INSERT INTO dataset (presentation_id, name, file_name, media_type, path, sheet, sheets, columns, row_count, version, findings, findings_status)
		SELECT $2, name, file_name, media_type, $3, sheet, sheets, columns, row_count, version, findings, findings_status FROM dataset WHERE id = $1
		RETURNING `+datasetColumns, datasetID, presentationID, path))
	if err != nil {
		return domain.Dataset{}, fmt.Errorf("copy dataset: %w", err)
	}
	if _, err := conn.Exec(ctx, `INSERT INTO data_row (dataset_id, position, cells) SELECT $2, position, cells FROM data_row WHERE dataset_id = $1`, datasetID, copied.ID); err != nil {
		return domain.Dataset{}, fmt.Errorf("copy data rows: %w", err)
	}
	return copied, nil
}
