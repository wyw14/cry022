package memory

import (
	"context"
	"sort"

	"github.com/wyw14/cry022/internal/domain"
)

func (s *Store) CreateEvent(ctx context.Context, event domain.Event) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.events[event.ID]; exists {
		return domain.ErrConflict
	}
	s.events[event.ID] = cloneEvent(event)
	return nil
}

func (s *Store) UpdateEvent(ctx context.Context, event domain.Event) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.events[event.ID]; !exists {
		return domain.ErrNotFound
	}
	s.events[event.ID] = cloneEvent(event)
	return nil
}

func (s *Store) EventByID(ctx context.Context, id string) (domain.Event, error) {
	if err := checkContext(ctx); err != nil {
		return domain.Event{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	event, ok := s.events[id]
	if !ok {
		return domain.Event{}, domain.ErrNotFound
	}
	return cloneEvent(event), nil
}

func (s *Store) ListEvents(ctx context.Context, clubID string) ([]domain.Event, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := make([]domain.Event, 0, len(s.events))
	for _, event := range s.events {
		if event.ClubID == clubID && event.DeletedAt == nil {
			items = append(items, cloneEvent(event))
		}
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].UpdatedAt.After(items[j].UpdatedAt) })
	return items, nil
}

func (s *Store) CreateComment(ctx context.Context, comment domain.Comment) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.events[comment.EventID]; !exists {
		return domain.ErrNotFound
	}
	comment.Mentions = append([]string(nil), comment.Mentions...)
	s.comments[comment.EventID] = append(s.comments[comment.EventID], comment)
	return nil
}

func (s *Store) ListComments(ctx context.Context, eventID string) ([]domain.Comment, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := append([]domain.Comment(nil), s.comments[eventID]...)
	for i := range items {
		items[i].Mentions = append([]string(nil), items[i].Mentions...)
	}
	return items, nil
}

func (s *Store) AppendActivity(ctx context.Context, activity domain.Activity) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.activities[activity.ClubID] = append(s.activities[activity.ClubID], activity)
	return nil
}

func (s *Store) ListActivities(ctx context.Context, clubID string) ([]domain.Activity, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]domain.Activity(nil), s.activities[clubID]...), nil
}

func (s *Store) AppendAudit(ctx context.Context, audit domain.AuditEvent) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.audits = append(s.audits, audit)
	return nil
}

func (s *Store) ListAudits(ctx context.Context) ([]domain.AuditEvent, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]domain.AuditEvent(nil), s.audits...), nil
}
