package host

import (
	"context"
	"github.com/ebenezer/rpi-pxe/internal/domain"
	"testing"
)

func TestRecorderPlansAllowedEffectsWithoutMutation(t *testing.T) {
	r := &Recorder{}
	if err := r.Plan(context.Background(), domain.ReadFacts); err != nil {
		t.Fatal(err)
	}
	if len(r.Events) != 1 || r.MutationCalls() != 0 {
		t.Fatalf("events=%v mutations=%d", r.Events, r.MutationCalls())
	}
	if err := r.Plan(context.Background(), domain.Effect("sudo rm -rf /")); err == nil {
		t.Fatal("shell-shaped effect accepted")
	}
}
func TestRecorderHonorsCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := (&Recorder{}).Plan(ctx, domain.ReadFacts); err == nil {
		t.Fatal("cancelled plan accepted")
	}
}
