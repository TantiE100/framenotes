package postgres

import (
	"context"
	"fmt"
	"strings"

	"framenotes/api/internal/domain"
	"framenotes/api/internal/platform/database"
)

type DataQuerier struct {
	db *database.DB
}

func NewDataQuerier(db *database.DB) *DataQuerier {
	return &DataQuerier{db: db}
}

const maxQueryRows = 1000

type compiled struct {
	sql  string
	args []any
}

func compileQuery(query domain.DataQuery, columns []domain.Column) (compiled, error) {
	byKey := domain.ColumnsByKey(columns)
	args := []any{query.DatasetID}
	arg := func(value any) string {
		args = append(args, value)
		return fmt.Sprintf("$%d", len(args))
	}
	raw := func(column domain.Column) string {
		return "(cells->>" + arg(column.Key) + ")"
	}
	typed := func(column domain.Column) string {
		switch column.Type {
		case domain.ColumnNumber:
			return raw(column) + "::numeric"
		case domain.ColumnDate:
			return raw(column) + "::date"
		}
		return raw(column)
	}
	castName := func(column domain.Column) string {
		switch column.Type {
		case domain.ColumnNumber:
			return "numeric"
		case domain.ColumnDate:
			return "date"
		}
		return "text"
	}
	var selects, groups []string
	where := []string{"dataset_id = $1"}
	for _, group := range query.GroupBy {
		column, found := byKey[group.Column]
		if !found {
			return compiled{}, domain.ErrQueryColumn
		}
		expression := typed(column)
		switch {
		case column.Type == domain.ColumnDate && group.Bucket == domain.BucketYear:
			expression = "to_char(" + expression + ", 'YYYY')"
		case column.Type == domain.ColumnDate && group.Bucket == domain.BucketQuarter:
			expression = "to_char(" + expression + ", 'YYYY-\"T\"Q')"
		case column.Type == domain.ColumnDate && group.Bucket == domain.BucketMonth:
			expression = "to_char(" + expression + ", 'YYYY-MM')"
		case column.Type == domain.ColumnDate:
			expression = "to_char(" + expression + ", 'YYYY-MM-DD')"
		case column.Type == domain.ColumnNumber:
			expression += "::float8"
		}
		selects = append(selects, expression)
		groups = append(groups, expression)
	}
	for _, measure := range query.Measures {
		if measure.Aggregate == domain.AggCount {
			selects = append(selects, "count(*)::float8")
			continue
		}
		column, found := byKey[measure.Column]
		if !found {
			return compiled{}, domain.ErrQueryColumn
		}
		expression := typed(column)
		switch measure.Aggregate {
		case domain.AggSum:
			selects = append(selects, "sum("+expression+")::float8")
		case domain.AggAvg:
			selects = append(selects, "avg("+expression+")::float8")
		case domain.AggMin:
			selects = append(selects, "min("+expression+")::float8")
		case domain.AggMax:
			selects = append(selects, "max("+expression+")::float8")
		default:
			selects = append(selects, "count(DISTINCT "+expression+")::float8")
		}
	}
	for _, filter := range query.Filters {
		column, found := byKey[filter.Column]
		if !found {
			return compiled{}, domain.ErrQueryColumn
		}
		expression := typed(column)
		cast := "::" + castName(column)
		switch filter.Op {
		case domain.OpEq:
			where = append(where, expression+" = "+arg(filter.Values[0])+cast)
		case domain.OpNe:
			where = append(where, expression+" IS DISTINCT FROM "+arg(filter.Values[0])+cast)
		case domain.OpGt:
			where = append(where, expression+" > "+arg(filter.Values[0])+cast)
		case domain.OpGte:
			where = append(where, expression+" >= "+arg(filter.Values[0])+cast)
		case domain.OpLt:
			where = append(where, expression+" < "+arg(filter.Values[0])+cast)
		case domain.OpLte:
			where = append(where, expression+" <= "+arg(filter.Values[0])+cast)
		case domain.OpIn:
			where = append(where, expression+" = ANY("+arg(filter.Values)+cast+"[])")
		case domain.OpBetween:
			where = append(where, expression+" BETWEEN "+arg(filter.Values[0])+cast+" AND "+arg(filter.Values[1])+cast)
		case domain.OpContains:
			where = append(where, "fold("+expression+") LIKE '%' || "+arg(escapeLike(domain.Fold(filter.Values[0])))+" || '%'")
		}
	}
	sql := "SELECT " + strings.Join(selects, ", ") + " FROM data_row WHERE " + strings.Join(where, " AND ")
	if len(groups) > 0 {
		sql += " GROUP BY " + strings.Join(groups, ", ")
	}
	var orders []string
	for _, order := range query.OrderBy {
		direction := "ASC"
		if order.Direction == "desc" {
			direction = "DESC"
		}
		orders = append(orders, fmt.Sprintf("%d %s NULLS LAST", order.Output+1, direction))
	}
	if len(orders) == 0 {
		for index := range groups {
			orders = append(orders, fmt.Sprintf("%d ASC NULLS LAST", index+1))
		}
	}
	if len(orders) > 0 {
		sql += " ORDER BY " + strings.Join(orders, ", ")
	}
	limit := maxQueryRows
	if query.Limit != nil {
		limit = *query.Limit
	}
	if len(groups) > 0 {
		sql += fmt.Sprintf(" LIMIT %d", limit)
	}
	return compiled{sql: sql, args: args}, nil
}

func (q *DataQuerier) Run(ctx context.Context, query domain.DataQuery, columns []domain.Column) (domain.QueryResult, error) {
	if err := query.Validate(columns); err != nil {
		return domain.QueryResult{}, err
	}
	statement, err := compileQuery(query, columns)
	if err != nil {
		return domain.QueryResult{}, err
	}
	rows, err := q.db.Conn(ctx).Query(ctx, statement.sql, statement.args...)
	if err != nil {
		return domain.QueryResult{}, fmt.Errorf("run data query: %w", err)
	}
	defer rows.Close()
	var result domain.QueryResult
	for rows.Next() {
		values, err := rows.Values()
		if err != nil {
			return domain.QueryResult{}, fmt.Errorf("read data query row: %w", err)
		}
		result.Rows = append(result.Rows, values)
	}
	return result, rows.Err()
}
