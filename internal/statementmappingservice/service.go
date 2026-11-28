// Package statementmappingservice manages per-user saved statement-column
// mappings: list newest-first, save (replacing a mapping with the same name),
// and delete.
package statementmappingservice

import (
	"bytes"
	"encoding/json"
	"strings"
	"unicode/utf8"

	"github.com/mohan9182/financer/internal/errors"
	"github.com/mohan9182/financer/internal/model"
	"github.com/mohan9182/financer/internal/repo"
)

const (
	maxNameChars = 80
	maxSpecBytes = 8192
)

type Service struct {
	repo repo.StatementMappingRepo
}

func New(r repo.StatementMappingRepo) *Service {
	return &Service{repo: r}
}

// List returns the user's mappings newest-updated first. The slice is never nil
// so the handler always renders a JSON array.
func (s *Service) List(userID string) ([]*model.StatementMapping, error) {
	rows, err := s.repo.List(userID)
	if err != nil {
		return nil, err
	}
	out := make([]*model.StatementMapping, 0, len(rows))
	for _, row := range rows {
		out = append(out, fromRow(row))
	}
	return out, nil
}

// Save validates the name and spec, then replaces the mapping with the same
// name or inserts a new one. The bool reports whether a new row was created so
// the handler can answer 201 or 200.
func (s *Service) Save(userID, name string, spec json.RawMessage) (*model.StatementMapping, bool, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, false, errors.BadRequest("name is required")
	}
	if utf8.RuneCountInString(name) > maxNameChars {
		return nil, false, errors.BadRequest("name is too long (max 80 characters)")
	}
	compact, err := normalizeSpec(spec)
	if err != nil {
		return nil, false, err
	}

	existing, err := s.repo.GetByName(userID, name)
	if err != nil {
		return nil, false, err
	}
	row, err := s.repo.Upsert(userID, name, string(compact))
	if err != nil {
		return nil, false, err
	}
	return fromRow(row), existing == nil, nil
}

func (s *Service) Delete(userID, id string) error {
	ok, err := s.repo.Delete(userID, id)
	if err != nil {
		return err
	}
	if !ok {
		return errors.NotFound("mapping " + id + " not found")
	}
	return nil
}

// normalizeSpec accepts only a JSON object and stores its compact form. The
// size limit applies to the serialized (compact) bytes, so padding cannot buy
// room.
func normalizeSpec(raw json.RawMessage) (json.RawMessage, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return nil, errors.BadRequest("spec must be a JSON object")
	}
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(trimmed, &obj); err != nil {
		return nil, errors.BadRequest("spec must be a JSON object")
	}
	compact, err := json.Marshal(obj)
	if err != nil {
		return nil, errors.BadRequest("spec must be a JSON object")
	}
	if len(compact) > maxSpecBytes {
		return nil, errors.BadRequest("spec is too large (max 8 KB)")
	}
	return compact, nil
}

func fromRow(row *repo.StatementMappingRow) *model.StatementMapping {
	return &model.StatementMapping{
		ID:        row.ID,
		Name:      row.Name,
		Spec:      json.RawMessage(row.Spec),
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}
}
