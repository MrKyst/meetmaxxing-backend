package domain

import "time"

type User struct {
	ID          string    `json:"id"`
	Email       string    `json:"email"`
	DisplayName string    `json:"display_name"`
	CreatedAt   time.Time `json:"created_at"`
}
type Meeting struct {
	ID           string     `json:"id"`
	OrganizerID  string     `json:"organizer_id"`
	Title        string     `json:"title"`
	Description  string     `json:"description"`
	Mode         string     `json:"mode"`          // bounded | free
	DecisionMode string     `json:"decision_mode"` // organizer | automatic
	Status       string     `json:"status"`        // voting | finalized | cancelled
	Deadline     *time.Time `json:"deadline,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	Slots        []Slot     `json:"slots,omitempty"`
}
type Slot struct {
	ID        string    `json:"id"`
	MeetingID string    `json:"meeting_id"`
	StartsAt  time.Time `json:"starts_at"`
	EndsAt    time.Time `json:"ends_at"`
	Priority  int       `json:"priority"`
}
type Vote struct {
	ID           string    `json:"id"`
	MeetingID    string    `json:"meeting_id"`
	SlotID       string    `json:"slot_id"`
	UserID       string    `json:"user_id"`
	Availability string    `json:"availability"` // yes | maybe | no
	Comment      string    `json:"comment"`
	UpdatedAt    time.Time `json:"updated_at"`
}
type MeetingResult struct {
	Meeting Meeting `json:"meeting"`
	Votes   []Vote  `json:"votes"`
}
