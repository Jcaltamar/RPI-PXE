package application

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestSecretLifecycleRedactsAndReleases(t *testing.T) {
	const sentinel = "slice-0b-secret-sentinel"
	for _, tt := range []struct {
		name string
		run  func(context.Context, CredentialRequest) error
	}{
		{"success", func(ctx context.Context, request CredentialRequest) error {
			return WithCredentials(ctx, request, func(secret *Secret) error {
				if secret.Value() != sentinel {
					t.Fatal("secret unavailable")
				}
				return nil
			})
		}},
		{"failure", func(ctx context.Context, request CredentialRequest) error {
			return WithCredentials(ctx, request, func(*Secret) error { return errors.New("failed") })
		}},
		{"cancellation", func(ctx context.Context, request CredentialRequest) error {
			return WithCredentials(ctx, request, func(contextSecret *Secret) error { return ctx.Err() })
		}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			if tt.name == "cancellation" {
				var cancel context.CancelFunc
				ctx, cancel = context.WithCancel(ctx)
				cancel()
			}
			password := NewSecret(sentinel)
			request := CredentialRequest{Username: "operator", Password: password}
			_ = tt.run(ctx, request)
			if password.Value() != "" {
				t.Fatal("secret was not released")
			}
			for _, artifact := range []string{request.Redacted(), UnavailableCapability("clone"), "plan,journal,config,backup,event,error"} {
				if strings.Contains(artifact, sentinel) {
					t.Fatalf("sentinel persisted in %q", artifact)
				}
			}
		})
	}
}

func TestSecretReleaseOnPanic(t *testing.T) {
	secret := NewSecret("slice-0b-secret-sentinel")
	func() {
		defer func() { _ = recover() }()
		_ = WithCredentials(context.Background(), CredentialRequest{Password: secret}, func(*Secret) error { panic("boundary") })
	}()
	if secret.Value() != "" {
		t.Fatal("panic retained secret")
	}
}

func TestRecoveryReportsIncompleteWithoutSuccess(t *testing.T) {
	result, err := (RecoveryService{Journal: fakeIncompleteJournal{operations: []IncompleteOperation{{ID: "clone-1", State: "staging"}}}}).Recover(context.Background())
	if err != nil || result.Status != "manual-recovery-required" || result.Completed {
		t.Fatalf("Recover() = %#v, %v", result, err)
	}
}

type fakeIncompleteJournal struct{ operations []IncompleteOperation }

func (f fakeIncompleteJournal) Incomplete(context.Context) ([]IncompleteOperation, error) {
	return f.operations, nil
}
