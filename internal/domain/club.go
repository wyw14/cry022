package domain

import "time"

type ClubRole string

const (
	RoleOwner   ClubRole = "owner"
	RoleAdmin   ClubRole = "admin"
	RoleMember  ClubRole = "member"
	RoleVisitor ClubRole = "visitor"
)

type MembershipStatus string

const (
	MembershipInvited MembershipStatus = "invited"
	MembershipActive  MembershipStatus = "active"
	MembershipLeft    MembershipStatus = "left"
	MembershipRemoved MembershipStatus = "removed"
)

type Club struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	OwnerID   string    `json:"owner_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Membership struct {
	ClubID string           `json:"club_id"`
	UserID      string           `json:"user_id"`
	Role        ClubRole    `json:"role"`
	Status      MembershipStatus `json:"status"`
	JoinedAt    time.Time        `json:"joined_at"`
}

type InvitationStatus string

const (
	InvitationPending  InvitationStatus = "pending"
	InvitationAccepted InvitationStatus = "accepted"
	InvitationExpired  InvitationStatus = "expired"
	InvitationRevoked  InvitationStatus = "revoked"
)

type Invitation struct {
	ID          string           `json:"id"`
	ClubID string           `json:"club_id"`
	Email       string           `json:"email"`
	Role        ClubRole    `json:"role"`
	InvitedBy   string           `json:"invited_by"`
	Status      InvitationStatus `json:"status"`
	ExpiresAt   time.Time        `json:"expires_at"`
	CreatedAt   time.Time        `json:"created_at"`
}

func CanManageClub(user User, member *Membership) bool {
	if user.Role == PlatformAdmin {
		return true
	}
	return member != nil && member.Status == MembershipActive && (member.Role == RoleOwner || member.Role == RoleAdmin)
}

func ValidateTransfer(owner Membership, target Membership) error {
	if owner.Status != MembershipActive || owner.Role != RoleOwner {
		return ErrForbidden
	}
	if target.Status != MembershipActive || target.Role == RoleVisitor {
		return ErrInvalidTransition
	}
	return nil
}
