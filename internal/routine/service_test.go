package routine

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestService_CreateRoutine_Success(t *testing.T) {
	repo := &mockRepository{
		createFunc: func(ctx context.Context, routine *Routine) error {
			routine.ID = 1
			routine.CreatedAt = time.Date(
				2026,
				8,
				21,
				12,
				0,
				0,
				0,
				time.UTC,
			)

			return nil
		},
	}

	service := NewService(repo)

	routine, err := service.CreateRoutine(
		context.Background(),
		"БЬЁМ NILCHAN",
		"weekly",
	)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if routine.ID != 1 {
		t.Errorf("expected ID 1, got %d", routine.ID)
	}

	if routine.Name != "БЬЁМ NILCHAN" {
		t.Errorf("expected name %q, got %q", "БЬЁМ NILCHAN", routine.Name)
	}

	if routine.Repeat != "weekly" {
		t.Errorf("expected repeat %q, got %q", "weekly", routine.Repeat)
	}
}

func TestService_CreateRoutine_EmptyName(t *testing.T) {
	repo := &mockRepository{
		createFunc: func(ctx context.Context, routine *Routine) error {
			t.Fatal("repository should not be called")
			return nil
		},
	}

	service := NewService(repo)

	_, err := service.CreateRoutine(
		context.Background(),
		"",
		"weekly",
	)

	if !errors.Is(err, ErrInvalidName) {
		t.Fatalf("expected ErrInvalidName, got %v", err)
	}
}

func TestService_CreateRoutine_SpacesOnlyName(t *testing.T) {
	repo := &mockRepository{
		createFunc: func(ctx context.Context, routine *Routine) error {
			t.Fatal("repository should not be called")
			return nil
		},
	}

	service := NewService(repo)

	_, err := service.CreateRoutine(
		context.Background(),
		"   ",
		"weekly",
	)

	if !errors.Is(err, ErrInvalidName) {
		t.Fatalf("expected ErrInvalidName, got %v", err)
	}
}

func TestService_CreateRoutine_InvalidRepeat(t *testing.T) {
	repo := &mockRepository{
		createFunc: func(ctx context.Context, routine *Routine) error {
			t.Fatal("repository should not be called")
			return nil
		},
	}

	service := NewService(repo)

	_, err := service.CreateRoutine(
		context.Background(),
		"БЬЁМ NILCHAN",
		"monthly",
	)

	if !errors.Is(err, ErrInvalidRepeat) {
		t.Fatalf("expected ErrInvalidRepeat, got %v", err)
	}
}

func TestService_CreateRoutine_RepositoryError(t *testing.T) {
	repoErr := errors.New("database error")

	repo := &mockRepository{
		createFunc: func(ctx context.Context, routine *Routine) error {
			return repoErr
		},
	}

	service := NewService(repo)

	_, err := service.CreateRoutine(
		context.Background(),
		"БЬЁМ NILCHAN",
		"weekly",
	)

	if !errors.Is(err, repoErr) {
		t.Fatalf("expected repository error, got %v", err)
	}
}
