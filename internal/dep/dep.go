package dep

import (
	"context"
)

type Dep struct {
}

func New(ctx context.Context) (*Dep, error) {
	return &Dep{}, nil
}
