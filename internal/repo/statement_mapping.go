package repo

// StatementMappingRow is a saved statement-column mapping as stored. Spec is
// the compact JSON text; CreatedAt and UpdatedAt are stored UTC timestamps.
type StatementMappingRow struct {
	ID        string
	Name      string
	Spec      string
	CreatedAt string
	UpdatedAt string
}

// StatementMappingRepo is the backend-agnostic saved-mapping repository.
type StatementMappingRepo interface {
	List(userID string) ([]*StatementMappingRow, error)
	GetByName(userID, name string) (*StatementMappingRow, error)
	Upsert(userID, name, spec string) (*StatementMappingRow, error)
	Delete(userID, id string) (bool, error)
}
