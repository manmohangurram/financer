package sqlite

import (
	"database/sql"

	"github.com/google/uuid"

	"github.com/mohan9182/financer/internal/repo"
	tim "github.com/mohan9182/financer/internal/time"
)

// StatementMappingRepo implements repo.StatementMappingRepo over SQLite.
type StatementMappingRepo struct {
	db *sql.DB
}

func NewStatementMappingRepo(db *sql.DB) *StatementMappingRepo {
	return &StatementMappingRepo{db: db}
}

const statementMappingColumns = "id, name, spec, created_at, updated_at"

func (r *StatementMappingRepo) List(userID string) ([]*repo.StatementMappingRow, error) {
	rows, err := r.db.Query(
		"SELECT "+statementMappingColumns+" FROM statement_mappings WHERE user_id = ? ORDER BY updated_at DESC",
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*repo.StatementMappingRow
	for rows.Next() {
		m, err := scanStatementMapping(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (r *StatementMappingRepo) GetByName(userID, name string) (*repo.StatementMappingRow, error) {
	rows, err := r.db.Query(
		"SELECT "+statementMappingColumns+" FROM statement_mappings WHERE user_id = ? AND name = ?",
		userID, name,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	if !rows.Next() {
		return nil, rows.Err()
	}
	return scanStatementMapping(rows)
}

// Upsert keeps the existing row (and its id, created_at) when the name is
// already saved for this user, otherwise it inserts a new one.
func (r *StatementMappingRepo) Upsert(userID, name, spec string) (*repo.StatementMappingRow, error) {
	now := tim.NowGoTS()
	existing, err := r.GetByName(userID, name)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		if _, err := r.db.Exec(
			"UPDATE statement_mappings SET spec = ?, updated_at = ? WHERE id = ? AND user_id = ?",
			spec, now, existing.ID, userID,
		); err != nil {
			return nil, err
		}
		existing.Spec = spec
		existing.UpdatedAt = now
		return existing, nil
	}

	id := uuid.New().String()
	if _, err := r.db.Exec(
		`INSERT INTO statement_mappings (id, user_id, name, spec, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		id, userID, name, spec, now, now,
	); err != nil {
		return nil, err
	}
	return &repo.StatementMappingRow{
		ID: id, Name: name, Spec: spec, CreatedAt: now, UpdatedAt: now,
	}, nil
}

func (r *StatementMappingRepo) Delete(userID, id string) (bool, error) {
	res, err := r.db.Exec("DELETE FROM statement_mappings WHERE id = ? AND user_id = ?", id, userID)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

func scanStatementMapping(rows *sql.Rows) (*repo.StatementMappingRow, error) {
	var m repo.StatementMappingRow
	if err := rows.Scan(&m.ID, &m.Name, &m.Spec, &m.CreatedAt, &m.UpdatedAt); err != nil {
		return nil, err
	}
	return &m, nil
}
