package domain

import (
	"context"
	"time"
)

type UserRepository interface {
	Create(context.Context, string, string, string) (User, error)
	ByEmail(context.Context, string) (User, string, error)
	ByID(context.Context, string) (User, error)
}
type MeetingRepository interface {
	Create(context.Context, string, Meeting, []Slot) (Meeting, error)
	ListForUser(context.Context, string) ([]Meeting, error)
	Get(context.Context, string) (MeetingResult, error)
	Update(context.Context, string, string, string, string, *time.Time) (Meeting, error)
	Delete(context.Context, string, string) error
	UpsertVote(context.Context, string, string, string, string, string) error
	Finalize(context.Context, string, string, string) error
}
