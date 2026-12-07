package testsupport

import (
	"context"
	"sync/atomic"
)

type Transactor struct {
	Failures
	Calls atomic.Int32
}

func (t *Transactor) InTx(ctx context.Context, fn func(ctx context.Context) error) error {
	t.Calls.Add(1)
	if err := t.check("InTx"); err != nil {
		return err
	}
	return fn(ctx)
}
