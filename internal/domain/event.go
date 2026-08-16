package domain

import "time"

type EventVisibility string

const (
	VisibilityPublic    EventVisibility = "public"
	VisibilityClub EventVisibility = "club"
	VisibilityPrivate   EventVisibility = "private"
)

type EventStatus string

const (
	EventDraft     EventStatus = "draft"
	EventPublished EventStatus = "published"
	EventArchived  EventStatus = "archived"
)

type Event struct {
	ID          string         `json:"id"`
	ClubID string         `json:"club_id"`
	Title       string         `json:"title"`
	Body        string         `json:"body"`
	Type        string         `json:"type"`
	Visibility  EventVisibility `json:"visibility"`
	Status      EventStatus     `json:"status"`
	Priority    int            `json:"priority"`
	Tags        []string       `json:"tags"`
	Attachments []Attachment   `json:"attachments"`
	CreatorID   string         `json:"creator_id"`
	AssigneeID  string         `json:"assignee_id,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   *time.Time     `json:"deleted_at,omitempty"`
}

type Attachment struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	ContentType string `json:"content_type"`
	Size        int64  `json:"size"`
}

type Comment struct {
	ID        string    `json:"id"`
	EventID    string    `json:"event_id"`
	AuthorID  string    `json:"author_id"`
	Body      string    `json:"body"`
	Mentions  []string  `json:"mentions"`
	CreatedAt time.Time `json:"created_at"`
}

func (c Event) CanTransition(to EventStatus) bool {
	switch c.Status {
	case EventDraft:
		return to == EventPublished || to == EventArchived
	case EventPublished:
		return to == EventArchived || to == EventDraft
	case EventArchived:
		return to == EventDraft
	default:
		return false
	}
}

func CanViewEvent(actor User, event Event, member *Membership) bool {
	if actor.Status != UserActive || event.DeletedAt != nil {
		return false
	}
	if actor.Role == PlatformAdmin {
		return true
	}
	if event.CreatorID == actor.ID || event.AssigneeID == actor.ID {
		return true
	}
	switch event.Visibility {
	case VisibilityPublic:
		return event.Status == EventPublished
	case VisibilityClub:
		return member != nil && member.Status == MembershipActive
	case VisibilityPrivate:
		return member != nil && member.Status == MembershipActive
	default:
		return false
	}
}

func CanEditEvent(actor User, event Event, member *Membership) bool {
	if actor.Role == PlatformAdmin || actor.ID == event.CreatorID {
		return true
	}
	return member != nil && member.Status == MembershipActive && (member.Role == RoleOwner || member.Role == RoleAdmin)
}
