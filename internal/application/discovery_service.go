package application

import (
	"context"
	"sort"
	"strings"
	"time"

	"github.com/wyw14/cry022/internal/domain"
)

type DiscoveryService struct {
	repo Repository
}

func NewDiscoveryService(repo Repository) *DiscoveryService {
	return &DiscoveryService{repo: repo}
}

func (s *DiscoveryService) Search(ctx context.Context, actorID, clubID string, filter SearchFilter) ([]domain.Event, error) {
	actor, err := s.repo.UserByID(ctx, actorID)
	if err != nil {
		return nil, err
	}
	member, _ := s.repo.Membership(ctx, clubID, actorID)
	events, err := s.repo.ListEvents(ctx, clubID)
	if err != nil {
		return nil, err
	}
	query := strings.ToLower(strings.TrimSpace(filter.Query))
	visible := make([]domain.Event, 0, len(events))
	for _, event := range events {
		if !domain.CanViewEvent(actor, event, &member) {
			continue
		}
		if query != "" && !strings.Contains(strings.ToLower(event.Title+" "+event.Body), query) {
			continue
		}
		if filter.AuthorID != "" && event.CreatorID != filter.AuthorID {
			continue
		}
		if filter.Status != "" && event.Status != filter.Status {
			continue
		}
		if filter.From != nil && event.CreatedAt.Before(*filter.From) {
			continue
		}
		if filter.To != nil && event.CreatedAt.After(*filter.To) {
			continue
		}
		if len(filter.Tags) > 0 && !containsAll(event.Tags, filter.Tags) {
			continue
		}
		visible = append(visible, event)
	}
	sort.SliceStable(visible, func(i, j int) bool {
		if filter.Sort == "priority" {
			return visible[i].Priority > visible[j].Priority
		}
		return visible[i].UpdatedAt.After(visible[j].UpdatedAt)
	})
	page, size := filter.Page, filter.PageSize
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 100 {
		size = 20
	}
	start := (page - 1) * size
	if start >= len(visible) {
		return []domain.Event{}, nil
	}
	end := start + size
	if end > len(visible) {
		end = len(visible)
	}
	return visible[start:end], nil
}

func (s *DiscoveryService) RecentActivity(ctx context.Context, actorID, clubID string) ([]domain.Activity, error) {
	actor, err := s.repo.UserByID(ctx, actorID)
	if err != nil {
		return nil, err
	}
	member, _ := s.repo.Membership(ctx, clubID, actorID)
	items, err := s.repo.ListActivities(ctx, clubID)
	if err != nil {
		return nil, err
	}
	visible := make([]domain.Activity, 0, len(items))
	for _, item := range items {
		if item.EventID == "" {
			visible = append(visible, item)
			continue
		}
		event, err := s.repo.EventByID(ctx, item.EventID)
		if err == nil && domain.CanViewEvent(actor, event, &member) {
			visible = append(visible, item)
		}
	}
	return visible, nil
}

func (s *DiscoveryService) ClubStats(ctx context.Context, actorID, clubID string, now time.Time) (domain.Stats, error) {
	events, err := s.Search(ctx, actorID, clubID, SearchFilter{Page: 1, PageSize: 100})
	if err != nil {
		return domain.Stats{}, err
	}
	stats := domain.Stats{Recent30Days: map[string]int{}, VisibleEvents: len(events)}
	for _, event := range events {
		if event.Status == domain.EventPublished {
			stats.Published++
		}
		if event.CreatedAt.After(now.AddDate(0, 0, -30)) {
			stats.Recent30Days[event.CreatedAt.Format("2006-01-02")]++
		}
		comments, err := s.repo.ListComments(ctx, event.ID)
		if err == nil {
			stats.Comments += len(comments)
		}
	}
	return stats, nil
}

func containsAll(have, want []string) bool {
	set := make(map[string]struct{}, len(have))
	for _, item := range have {
		set[strings.ToLower(item)] = struct{}{}
	}
	for _, item := range want {
		if _, ok := set[strings.ToLower(item)]; !ok {
			return false
		}
	}
	return true
}
