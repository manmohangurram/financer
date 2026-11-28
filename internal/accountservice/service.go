// Package accountservice implements account business logic.
package accountservice

import (
	"math"

	cursorlib "github.com/mohan9182/financer/internal/cursor"
	"github.com/mohan9182/financer/internal/errors"
	"github.com/mohan9182/financer/internal/model"
	"github.com/mohan9182/financer/internal/repo"
	"github.com/mohan9182/financer/internal/time"
)

const endingNumbersLen = 4

type Service struct {
	repo repo.AccountRepo
}

func New(repo repo.AccountRepo) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(userID, bankName, nickname, accountType, endingNumbers string) (*model.AccountResponse, error) {
	if bankName == "" {
		return nil, errors.BadRequest("bank_name is required")
	}
	if err := validateEndingNumbers(endingNumbers); err != nil {
		return nil, err
	}
	row, err := s.repo.Create(userID, bankName, nickname, accountType, endingNumbers)
	if err != nil {
		return nil, err
	}
	return fromRow(row), nil
}

func (s *Service) Update(userID, id, bankName, nickname, accountType, endingNumbers string) (*model.AccountResponse, error) {
	if endingNumbers != "" {
		if err := validateEndingNumbers(endingNumbers); err != nil {
			return nil, err
		}
	}
	row, err := s.repo.Update(userID, id, bankName, nickname, accountType, endingNumbers)
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errors.NotFound("account " + id + " not found")
	}
	return fromRow(row), nil
}

func (s *Service) Delete(userID, id string) error {
	row, err := s.repo.GetByID(userID, id)
	if err != nil {
		return err
	}
	if row == nil {
		return errors.NotFound("account " + id + " not found")
	}
	// Deleting is only reachable through the archive: an active account must be
	// retired first, so a mis-click can never erase a live ledger.
	if row.ArchivedAt == nil {
		return errors.Conflict("archive the account before deleting it")
	}
	ok, err := s.repo.Delete(userID, id)
	if err != nil {
		return err
	}
	if !ok {
		return errors.NotFound("account " + id + " not found")
	}
	return nil
}

// Get returns one account, archived or not, so its own page can be opened.
func (s *Service) Get(userID, id string) (*model.AccountResponse, error) {
	row, err := s.repo.GetByID(userID, id)
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errors.NotFound("account " + id + " not found")
	}
	return fromRow(row), nil
}

// Archive retires an account: it leaves balances, net worth and the sidebar
// while keeping every transaction it holds.
func (s *Service) Archive(userID, id string) (*model.AccountResponse, error) {
	row, err := s.repo.GetByID(userID, id)
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errors.NotFound("account " + id + " not found")
	}
	if row.ArchivedAt != nil {
		return nil, errors.Conflict("account is already archived")
	}
	updated, err := s.repo.Archive(userID, id)
	if err != nil {
		return nil, err
	}
	if updated == nil {
		return nil, errors.NotFound("account " + id + " not found")
	}
	return fromRow(updated), nil
}

// Restore puts an archived account back into every total it left.
func (s *Service) Restore(userID, id string) (*model.AccountResponse, error) {
	row, err := s.repo.GetByID(userID, id)
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errors.NotFound("account " + id + " not found")
	}
	if row.ArchivedAt == nil {
		return nil, errors.Conflict("account is not archived")
	}
	updated, err := s.repo.Restore(userID, id)
	if err != nil {
		return nil, err
	}
	if updated == nil {
		return nil, errors.NotFound("account " + id + " not found")
	}
	return fromRow(updated), nil
}

// ListArchived returns archived accounts, most recently archived first.
func (s *Service) ListArchived(userID string) ([]*model.AccountResponse, error) {
	return s.List(userID, model.AccountStatusArchived)
}

func (s *Service) List(userID string, status model.AccountStatus) ([]*model.AccountResponse, error) {
	rows, err := s.repo.List(userID, status)
	if err != nil {
		return nil, err
	}
	out := make([]*model.AccountResponse, 0, len(rows))
	for _, r := range rows {
		out = append(out, fromRow(r))
	}
	return out, nil
}

// ListPage returns one cursor page of accounts and the next token.
func (s *Service) ListPage(userID string, status model.AccountStatus, limit int64, pageToken string) ([]*model.AccountResponse, string, error) {
	values, err := cursorlib.Decode(pageToken)
	if err != nil {
		return nil, "", err
	}
	var cur *repo.AccountCursor
	if values != nil {
		if len(values) != 2 {
			return nil, "", errors.BadRequest("invalid pageToken")
		}
		cur = &repo.AccountCursor{CreatedAt: values[0], ID: values[1]}
	}
	rows, next, err := s.repo.ListPage(userID, status, limit, cur)
	if err != nil {
		return nil, "", err
	}
	out := make([]*model.AccountResponse, 0, len(rows))
	for _, r := range rows {
		out = append(out, fromRow(r))
	}
	return out, next, nil
}

func (s *Service) SumBalance(userID string) (float64, error) {
	return s.repo.SumBalance(userID)
}

func (s *Service) SumTotals(userID string) (credit, debit float64, err error) {
	return s.repo.SumTotals(userID)
}

func validateEndingNumbers(v string) error {
	if len(v) != endingNumbersLen || !digitsOnly(v) {
		return errors.BadRequest("endingNumbers must be exactly 4 digits")
	}
	return nil
}

func digitsOnly(s string) bool {
	for _, b := range []byte(s) {
		if b < '0' || b > '9' {
			return false
		}
	}
	return true
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}

func fromRow(r *repo.AccountRow) *model.AccountResponse {
	out := &model.AccountResponse{
		ID:            r.ID,
		BankName:      r.BankName,
		Nickname:      r.Nickname,
		Balance:       round2(r.Balance),
		AccountType:   model.AccountType(r.AccountType),
		EndingNumbers: r.EndingNumbers,
		TotalCredit:   round2(r.TotalCredit),
		TotalDebit:    round2(r.TotalDebit),
		CreatedAt:     time.TSRFC3339(r.CreatedAt),
	}
	if r.ArchivedAt != nil {
		archived := time.TSRFC3339(*r.ArchivedAt)
		out.ArchivedAt = &archived
	}
	return out
}
