package models

import (
	"time"
)

type TeamRole string

const (
	TeamRoleOwner  TeamRole = "owner"
	TeamRoleAdmin  TeamRole = "admin"
	TeamRoleMember TeamRole = "member"
)

type Team struct {
	ID        string    `json:"id" db:"id"`
	Name      string    `json:"name" db:"name"`
	Slug      string    `json:"slug" db:"slug"`
	OwnerID   string    `json:"ownerId" db:"owner_id"`
	Logo      string    `json:"logo,omitempty" db:"logo"`
	CreatedAt time.Time `json:"createdAt" db:"created_at"`
	UpdatedAt time.Time `json:"updatedAt" db:"updated_at"`
}

type TeamMember struct {
	ID        string    `json:"id" db:"id"`
	TeamID    string    `json:"teamId" db:"team_id"`
	UserID    string    `json:"userId" db:"user_id"`
	Role      TeamRole  `json:"role" db:"role"`
	CreatedAt time.Time `json:"joinedAt" db:"created_at"`
}

type TeamWithRole struct {
	Team
	Role     TeamRole `json:"role"`
	JoinedAt time.Time `json:"joinedAt"`
}

type TeamMemberWithUser struct {
	ID        string    `json:"id"`
	Role      TeamRole  `json:"role"`
	JoinedAt  time.Time `json:"joinedAt"`
	User      User      `json:"user"`
}

type CreateTeamRequest struct {
	Name string `json:"name" validate:"required,min=1,max=100"`
	Slug string `json:"slug" validate:"required,min=1,max=50,matches=^[a-z0-9-]+$"`
}

type UpdateTeamRequest struct {
	Name string `json:"name,omitempty" validate:"omitempty,min=1,max=100"`
	Slug string `json:"slug,omitempty" validate:"omitempty,min=1,max=50,matches=^[a-z0-9-]+$"`
}

type AddMemberRequest struct {
	Email string   `json:"email" validate:"required,email"`
	Role  TeamRole `json:"role" validate:"required,oneof=owner admin member"`
}

type UpdateMemberRoleRequest struct {
	Role TeamRole `json:"role" validate:"required,oneof=admin member"`
}

type SwitchTeamRequest struct {
	TeamID string `json:"teamId" validate:"required"`
}
