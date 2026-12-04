package service

import (
	"context"
	"meetplanner/internal/domain"
	"strings"
	"time"
)

type MeetService struct{ repo domain.MeetingRepository }

func NewMeetService(r domain.MeetingRepository) *MeetService { return &MeetService{r} }
func (s *MeetService) Create(ctx context.Context, user string, m domain.Meeting, slots []domain.Slot) (domain.Meeting, error) {
	m.Title = strings.TrimSpace(m.Title)
	if m.Title == "" || (m.Mode != "bounded" && m.Mode != "free") || (m.DecisionMode != "organizer" && m.DecisionMode != "automatic") {
		return m, domain.ErrInvalid
	}
	if m.Mode == "bounded" && len(slots) == 0 {
		return m, domain.ErrInvalid
	}
	if m.Mode == "free" && len(slots) > 0 {
		return m, domain.ErrInvalid
	}
	for _, slot := range slots {
		if !slot.EndsAt.After(slot.StartsAt) {
			return m, domain.ErrInvalid
		}
	}
	return s.repo.Create(ctx, user, m, slots)
}
func (s *MeetService) List(ctx context.Context, user string) ([]domain.Meeting, error) {
	return s.repo.ListForUser(ctx, user)
}
func (s *MeetService) Get(ctx context.Context, id string) (domain.MeetingResult, error) {
	return s.repo.Get(ctx, id)
}
func (s *MeetService) Update(ctx context.Context, id, user, title, desc string, deadline *time.Time) (domain.Meeting, error) {
	return s.repo.Update(ctx, id, user, title, desc, deadline)
}
func (s *MeetService) Delete(ctx context.Context, id, user string) error {
	return s.repo.Delete(ctx, id, user)
}
func (s *MeetService) Vote(ctx context.Context, id, slot, user, availability, comment string) error {
	if availability != "yes" && availability != "maybe" && availability != "no" {
		return domain.ErrInvalid
	}
	return s.repo.UpsertVote(ctx, id, slot, user, availability, comment)
}
func (s *MeetService) Finalize(ctx context.Context, id, user, slot string) error {
	return s.repo.Finalize(ctx, id, user, slot)
}
