package application

import (
	"context"
	"strings"

	"github.com/wyw14/cry022/internal/domain"
)

type EventService struct {
	repo  Repository
	clock Clock
	ids   IDGenerator
}

type CreateEventInput struct {
	ClubID string
	Title       string
	Body        string
	Type        string
	Visibility  domain.EventVisibility
	Priority    int
	Tags        []string
	AssigneeID  string
}

func NewEventService(repo Repository, clock Clock, ids IDGenerator) *EventService {
	return &EventService{repo: repo, clock: clock, ids: ids}
}

func (s *EventService) Create(ctx context.Context, actorID, idempotencyKey string, in CreateEventInput, meta RequestMeta) (domain.Event, error) {
	member, err := s.repo.Membership(ctx, in.ClubID, actorID)
	if err != nil || member.Status != domain.MembershipActive || member.Role == domain.RoleVisitor {
		return domain.Event{}, domain.ErrForbidden
	}
	if strings.TrimSpace(in.Title) == "" || idempotencyKey == "" {
		return domain.Event{}, domain.ErrInvalidTransition
	}
	scope := domain.IdempotencyScope(in.ClubID, actorID, "event.create", idempotencyKey)
	eventID, err := s.repo.DoIdempotent(ctx, scope, func() (string, error) {
		now := s.clock.Now()
		event := domain.Event{ID: s.ids.New(), ClubID: in.ClubID, Title: strings.TrimSpace(in.Title), Body: in.Body, Type: in.Type, Visibility: in.Visibility, Status: domain.EventDraft, Priority: in.Priority, Tags: append([]string(nil), in.Tags...), CreatorID: actorID, AssigneeID: in.AssigneeID, CreatedAt: now, UpdatedAt: now}
		if err := s.repo.CreateEvent(ctx, event); err != nil {
			return "", err
		}
		if err := s.repo.AppendActivity(ctx, domain.Activity{ID: s.ids.New(), ClubID: in.ClubID, ActorID: actorID, EventID: event.ID, Kind: "event.created", CreatedAt: now}); err != nil {
			return "", err
		}
		_ = s.repo.AppendAudit(ctx, domain.AuditEvent{ID: s.ids.New(), ActorID: actorID, ClubID: in.ClubID, Action: "event.create", TargetType: "event", TargetID: event.ID, RequestID: meta.RequestID, CreatedAt: now})
		return event.ID, nil
	})
	if err != nil {
		return domain.Event{}, err
	}
	return s.repo.EventByID(ctx, eventID)
}

func (s *EventService) Transition(ctx context.Context, actorID, eventID string, to domain.EventStatus, meta RequestMeta) (domain.Event, error) {
	event, err := s.repo.EventByID(ctx, eventID)
	if err != nil {
		return domain.Event{}, err
	}
	actor, err := s.repo.UserByID(ctx, actorID)
	if err != nil {
		return domain.Event{}, err
	}
	member, _ := s.repo.Membership(ctx, event.ClubID, actorID)
	if !domain.CanEditEvent(actor, event, &member) || !event.CanTransition(to) {
		return domain.Event{}, domain.ErrForbidden
	}
	event.Status = to
	event.UpdatedAt = s.clock.Now()
	if err := s.repo.UpdateEvent(ctx, event); err != nil {
		return domain.Event{}, err
	}
	_ = s.repo.AppendActivity(ctx, domain.Activity{ID: s.ids.New(), ClubID: event.ClubID, ActorID: actorID, EventID: event.ID, Kind: "event." + string(to), CreatedAt: event.UpdatedAt})
	_ = s.repo.AppendAudit(ctx, domain.AuditEvent{ID: s.ids.New(), ActorID: actorID, ClubID: event.ClubID, Action: "event.transition", TargetType: "event", TargetID: event.ID, Metadata: map[string]any{"status": to}, RequestID: meta.RequestID, CreatedAt: event.UpdatedAt})
	return event, nil
}
