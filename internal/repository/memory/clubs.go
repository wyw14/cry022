package memory

import (
	"context"
	"errors"

	"github.com/wyw14/cry022/internal/domain"
)

func (s *Store) CreateClub(ctx context.Context, ws domain.Club) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.clubs[ws.ID]; exists {
		return domain.ErrConflict
	}
	s.clubs[ws.ID] = ws
	return nil
}

func (s *Store) UpdateClub(ctx context.Context, ws domain.Club) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.clubs[ws.ID]; !exists {
		return domain.ErrNotFound
	}
	s.clubs[ws.ID] = ws
	return nil
}

func (s *Store) ClubByID(ctx context.Context, id string) (domain.Club, error) {
	if err := checkContext(ctx); err != nil {
		return domain.Club{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	ws, ok := s.clubs[id]
	if !ok {
		return domain.Club{}, domain.ErrNotFound
	}
	return ws, nil
}

func (s *Store) ListClubs(ctx context.Context) ([]domain.Club, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := make([]domain.Club, 0, len(s.clubs))
	for _, ws := range s.clubs {
		items = append(items, ws)
	}
	return items, nil
}

func (s *Store) UpsertMembership(ctx context.Context, member domain.Membership) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.faultMu.RLock()
	fail := s.failOwnershipChange
	s.faultMu.RUnlock()
	if fail && member.Role == domain.RoleOwner {
		return errors.New("simulated membership update failure")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.members[member.ClubID] == nil {
		s.members[member.ClubID] = map[string]domain.Membership{}
	}
	s.members[member.ClubID][member.UserID] = member
	return nil
}

func (s *Store) Membership(ctx context.Context, clubID, userID string) (domain.Membership, error) {
	if err := checkContext(ctx); err != nil {
		return domain.Membership{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	member, ok := s.members[clubID][userID]
	if !ok {
		return domain.Membership{}, domain.ErrNotFound
	}
	return member, nil
}

func (s *Store) ListMemberships(ctx context.Context, clubID string) ([]domain.Membership, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := make([]domain.Membership, 0, len(s.members[clubID]))
	for _, member := range s.members[clubID] {
		items = append(items, member)
	}
	return items, nil
}

func (s *Store) TransferOwnership(ctx context.Context, clubID, fromID, toID string) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.faultMu.RLock()
	fail := s.failOwnershipChange
	s.faultMu.RUnlock()
	s.mu.Lock()
	defer s.mu.Unlock()
	ws, ok := s.clubs[clubID]
	if !ok {
		return domain.ErrNotFound
	}
	from, fromOK := s.members[clubID][fromID]
	to, toOK := s.members[clubID][toID]
	if !fromOK || !toOK || ws.OwnerID != fromID {
		return domain.ErrInvalidTransition
	}
	ws.OwnerID = toID
	s.clubs[clubID] = ws
	if fail {
		return errors.New("simulated transaction failure")
	}
	from.Role = domain.RoleAdmin
	to.Role = domain.RoleOwner
	s.members[clubID][fromID] = from
	s.members[clubID][toID] = to
	return nil
}

func (s *Store) CreateInvitation(ctx context.Context, invite domain.Invitation) error {
	if err := s.wait(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.invites[invite.ID]; exists {
		return domain.ErrConflict
	}
	s.invites[invite.ID] = invite
	return nil
}

func (s *Store) InvitationByID(ctx context.Context, id string) (domain.Invitation, error) {
	if err := checkContext(ctx); err != nil {
		return domain.Invitation{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	invite, ok := s.invites[id]
	if !ok {
		return domain.Invitation{}, domain.ErrNotFound
	}
	return invite, nil
}

func (s *Store) UpdateInvitation(ctx context.Context, invite domain.Invitation) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.invites[invite.ID]; !exists {
		return domain.ErrNotFound
	}
	s.invites[invite.ID] = invite
	return nil
}

func (s *Store) ListInvitations(ctx context.Context, clubID string) ([]domain.Invitation, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := []domain.Invitation{}
	for _, invite := range s.invites {
		if invite.ClubID == clubID {
			items = append(items, invite)
		}
	}
	return items, nil
}
