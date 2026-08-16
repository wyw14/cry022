package application

import (
	"context"
	"strings"
	"time"

	"github.com/wyw14/cry022/internal/domain"
)

type ClubService struct {
	repo  Repository
	clock Clock
	ids   IDGenerator
}

func NewClubService(repo Repository, clock Clock, ids IDGenerator) *ClubService {
	return &ClubService{repo: repo, clock: clock, ids: ids}
}

func (s *ClubService) Create(ctx context.Context, actorID, name string, meta RequestMeta) (domain.Club, error) {
	if strings.TrimSpace(name) == "" {
		return domain.Club{}, domain.ErrInvalidTransition
	}
	now := s.clock.Now()
	ws := domain.Club{ID: s.ids.New(), Name: strings.TrimSpace(name), OwnerID: actorID, CreatedAt: now, UpdatedAt: now}
	if err := s.repo.CreateClub(ctx, ws); err != nil {
		return domain.Club{}, err
	}
	if err := s.repo.UpsertMembership(ctx, domain.Membership{ClubID: ws.ID, UserID: actorID, Role: domain.RoleOwner, Status: domain.MembershipActive, JoinedAt: now}); err != nil {
		return domain.Club{}, err
	}
	_ = s.repo.AppendAudit(ctx, domain.AuditEvent{ID: s.ids.New(), ActorID: actorID, ClubID: ws.ID, Action: "club.create", TargetType: "club", TargetID: ws.ID, RequestID: meta.RequestID, CreatedAt: now})
	return ws, nil
}

func (s *ClubService) Invite(ctx context.Context, actorID, clubID, email string, role domain.ClubRole, meta RequestMeta) (domain.Invitation, error) {
	actor, err := s.repo.UserByID(ctx, actorID)
	if err != nil {
		return domain.Invitation{}, err
	}
	member, memberErr := s.repo.Membership(ctx, clubID, actorID)
	if memberErr != nil {
		member = domain.Membership{}
	}
	if !domain.CanManageClub(actor, &member) || role == domain.RoleOwner {
		return domain.Invitation{}, domain.ErrForbidden
	}
	now := s.clock.Now()
	invite := domain.Invitation{ID: s.ids.New(), ClubID: clubID, Email: strings.ToLower(strings.TrimSpace(email)), Role: role, InvitedBy: actorID, Status: domain.InvitationPending, ExpiresAt: now.Add(72 * time.Hour), CreatedAt: now}
	if err := s.repo.CreateInvitation(ctx, invite); err != nil {
		return domain.Invitation{}, err
	}
	if err := s.repo.AppendAudit(ctx, domain.AuditEvent{ID: s.ids.New(), ActorID: actorID, ClubID: clubID, Action: "member.invite", TargetType: "invitation", TargetID: invite.ID, RequestID: meta.RequestID, CreatedAt: now}); err != nil {
		return domain.Invitation{}, err
	}
	return invite, nil
}

func (s *ClubService) AcceptInvitation(ctx context.Context, actorID, invitationID string) error {
	invite, err := s.repo.InvitationByID(ctx, invitationID)
	if err != nil {
		return err
	}
	user, err := s.repo.UserByID(ctx, actorID)
	if err != nil {
		return err
	}
	now := s.clock.Now()
	if invite.Status != domain.InvitationPending || !now.Before(invite.ExpiresAt) || !strings.EqualFold(invite.Email, user.Email) {
		return domain.ErrInvalidTransition
	}
	invite.Status = domain.InvitationAccepted
	if err := s.repo.UpdateInvitation(ctx, invite); err != nil {
		return err
	}
	return s.repo.UpsertMembership(ctx, domain.Membership{ClubID: invite.ClubID, UserID: actorID, Role: invite.Role, Status: domain.MembershipActive, JoinedAt: now})
}

func (s *ClubService) TransferOwnership(ctx context.Context, actorID, clubID, targetID string, meta RequestMeta) error {
	owner, err := s.repo.Membership(ctx, clubID, actorID)
	if err != nil {
		return err
	}
	target, err := s.repo.Membership(ctx, clubID, targetID)
	if err != nil {
		return err
	}
	if err := domain.ValidateTransfer(owner, target); err != nil {
		return err
	}
	club, err := s.repo.ClubByID(ctx, clubID)
	if err != nil {
		return err
	}
	club.OwnerID = targetID
	club.UpdatedAt = s.clock.Now()
	if err := s.repo.UpdateClub(ctx, club); err != nil {
		return err
	}
	owner.Role = domain.RoleAdmin
	if err := s.repo.UpsertMembership(ctx, owner); err != nil {
		return err
	}
	target.Role = domain.RoleOwner
	if err := s.repo.UpsertMembership(ctx, target); err != nil {
		return err
	}
	now := s.clock.Now()
	return s.repo.AppendAudit(ctx, domain.AuditEvent{ID: s.ids.New(), ActorID: actorID, ClubID: clubID, Action: "ownership.transfer", TargetType: "user", TargetID: targetID, RequestID: meta.RequestID, CreatedAt: now})
}
