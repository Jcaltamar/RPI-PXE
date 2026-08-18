package application

import (
	"context"
	"encoding/json"

	"github.com/ebenezer/rpi-pxe/internal/domain"
)

type Secret struct{ value []byte }

func NewSecret(value string) *Secret { return &Secret{value: []byte(value)} }
func (s *Secret) Value() string      { return string(s.value) }
func (s *Secret) Destroy() {
	for i := range s.value {
		s.value[i] = 0
	}
	s.value = nil
}
func (*Secret) MarshalJSON() ([]byte, error) {
	return nil, domain.NewError("validation", "secrets cannot serialize")
}

type CredentialRequest struct {
	Username string  `json:"username"`
	Password *Secret `json:"-"`
}

func (r CredentialRequest) Redacted() string { return r.Username + ": ********" }
func WithCredentials(ctx context.Context, request CredentialRequest, use func(*Secret) error) (err error) {
	if request.Password == nil {
		return domain.NewError("validation", "credential is required")
	}
	defer request.Password.Destroy()
	if err := ctx.Err(); err != nil {
		return err
	}
	return use(request.Password)
}

var _ json.Marshaler = (*Secret)(nil)

type IncompleteOperation struct{ ID, State string }
type IncompleteJournal interface {
	Incomplete(context.Context) ([]IncompleteOperation, error)
}
type RecoveryResult struct {
	Status     string
	Completed  bool
	Operations []IncompleteOperation
}
type RecoveryService struct{ Journal IncompleteJournal }

func (s RecoveryService) Recover(ctx context.Context) (RecoveryResult, error) {
	if err := ctx.Err(); err != nil {
		return RecoveryResult{}, err
	}
	operations, err := s.Journal.Incomplete(ctx)
	if err != nil {
		return RecoveryResult{}, err
	}
	if len(operations) == 0 {
		return RecoveryResult{Status: "none", Completed: true}, nil
	}
	return RecoveryResult{Status: "manual-recovery-required", Operations: operations}, nil
}
