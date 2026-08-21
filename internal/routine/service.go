package routine

import (
	"context"
	"strings"
)

type Service interface {
	CreateRoutine(ctx context.Context, name, repeat string) (*Routine, error)

	GetRoutines(ctx context.Context) ([]*Routine, error)
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{
		repo: repo,
	}
}

func (s *service) CreateRoutine(ctx context.Context, name, repeat string) (*Routine, error) {
	name = strings.TrimSpace(name)

	if name == "" {
		return nil, ErrInvalidName
	}

	if repeat != "daily" && repeat != "weekly" {
		return nil, ErrInvalidRepeat
	}

	routine := &Routine{
		Name:   name,
		Repeat: repeat,
	}

	if err := s.repo.Create(ctx, routine); err != nil {
		return nil, err
	}

	return routine, nil
}

func (s *service) GetRoutines(ctx context.Context) ([]*Routine, error) {
	routines, err := s.repo.GetAll(ctx)
	if err != nil {
		return nil, err
	}

	if routines == nil {
		routines = []*Routine{}
	}

	return routines, nil
}
