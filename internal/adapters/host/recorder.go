package host

import (
	"context"
	"github.com/ebenezer/rpi-pxe/internal/domain"
)

type Event struct{ Effect domain.Effect }
type Recorder struct{ Events []Event }

func (r *Recorder) Plan(ctx context.Context, effect domain.Effect) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if !effect.Valid() {
		return domain.NewError("validation", "unsupported privileged operation")
	}
	r.Events = append(r.Events, Event{Effect: effect})
	return nil
}
func (*Recorder) MutationCalls() int { return 0 }
