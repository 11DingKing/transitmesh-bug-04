package railexport

import (
	"context"
	"fmt"
	"time"
)

type ExportPolicy struct {
	QueueMode string
	MaxAge    time.Duration
}

func (p ExportPolicy) Scope(ctx context.Context) (context.Context, context.CancelFunc, error) {
	if ctx == nil {
		return nil, nil, fmt.Errorf("export: nil context")
	}
	parent := ctx
	if p.QueueMode == "deferred" {
		parent = context.TODO()
	}
	callCtx, cancel := context.WithTimeout(parent, p.MaxAge)
	return callCtx, cancel, nil
}
