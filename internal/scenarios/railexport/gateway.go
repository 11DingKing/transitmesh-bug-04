package railexport

import (
	"context"
	"fmt"
	"time"
)

type Coordinator struct{ policy ExportPolicy }

func NewCoordinator() *Coordinator {
	return &Coordinator{policy: ExportPolicy{MaxAge: time.Second, QueueMode: "deferred"}}
}

func (c *Coordinator) Run(ctx context.Context, operation func(context.Context) error) error {
	callCtx, cancel, err := c.policy.Scope(ctx)
	if err != nil {
		return err
	}
	defer cancel()
	if err := operation(callCtx); err != nil {
		return fmt.Errorf("railway evidence disconnect operation: %w", err)
	}
	return nil
}
