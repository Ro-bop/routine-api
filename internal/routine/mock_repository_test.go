package routine

import "context"

type mockRepository struct {
	createFunc func(ctx context.Context, routine *Routine) error
	getAllFunc func(ctx context.Context) ([]*Routine, error)
}

func (m *mockRepository) Create(ctx context.Context, routine *Routine) error {
	return m.createFunc(ctx, routine)
}

func (m *mockRepository) GetAll(ctx context.Context) ([]*Routine, error) {
	return m.getAllFunc(ctx)
}
