package domain

import "time"

type Activity struct {
	ID          string         `json:"id"`
	ClubID string         `json:"club_id"`
	ActorID     string         `json:"actor_id"`
	EventID      string         `json:"event_id,omitempty"`
	Kind        string         `json:"kind"`
	Metadata    map[string]any `json:"metadata,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
}

type AuditEvent struct {
	ID          string         `json:"id"`
	ActorID     string         `json:"actor_id"`
	ClubID string         `json:"club_id,omitempty"`
	Action      string         `json:"action"`
	TargetType  string         `json:"target_type"`
	TargetID    string         `json:"target_id"`
	Metadata    map[string]any `json:"metadata,omitempty"`
	RequestID   string         `json:"request_id,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
}

type Stats struct {
	Users         int            `json:"users"`
	Clubs    int            `json:"active_clubs"`
	Published     int            `json:"published_events"`
	Comments      int            `json:"comments"`
	Recent30Days  map[string]int `json:"recent_30_days"`
	VisibleEvents  int            `json:"visible_events"`
	PrivateHidden int            `json:"-"`
}
