package repository

import (
	"database/sql"
	"time"

	"github.com/google/uuid"

	"github.com/saas-boilerplate/api-go/internal/models"
)

type TeamRepository struct {
	db *sql.DB
}

func NewTeamRepository(db *sql.DB) *TeamRepository {
	return &TeamRepository{db: db}
}

func (r *TeamRepository) Create(name, slug, ownerId string) (*models.Team, error) {
	id := uuid.New().String()
	now := time.Now()

	query := `
		INSERT INTO teams (id, name, slug, owner_id, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, name, slug, owner_id, logo, created_at, updated_at
	`

	team := &models.Team{}
	err := r.db.QueryRow(query, id, name, slug, ownerId, now, now).Scan(
		&team.ID, &team.Name, &team.Slug, &team.OwnerID, &team.Logo, &team.CreatedAt, &team.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	// Add owner as member
	_, err = r.AddMember(id, ownerId, models.TeamRoleOwner)
	if err != nil {
		return nil, err
	}

	return team, nil
}

func (r *TeamRepository) FindByID(id string) (*models.Team, error) {
	query := `
		SELECT id, name, slug, owner_id, logo, created_at, updated_at
		FROM teams
		WHERE id = $1
	`

	team := &models.Team{}
	err := r.db.QueryRow(query, id).Scan(
		&team.ID, &team.Name, &team.Slug, &team.OwnerID, &team.Logo, &team.CreatedAt, &team.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}

	return team, err
}

func (r *TeamRepository) FindBySlug(slug string) (*models.Team, error) {
	query := `
		SELECT id, name, slug, owner_id, logo, created_at, updated_at
		FROM teams
		WHERE slug = $1
	`

	team := &models.Team{}
	err := r.db.QueryRow(query, slug).Scan(
		&team.ID, &team.Name, &team.Slug, &team.OwnerID, &team.Logo, &team.CreatedAt, &team.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}

	return team, err
}

func (r *TeamRepository) Update(id, name, slug string) (*models.Team, error) {
	query := `
		UPDATE teams
		SET name = $2, slug = $3, updated_at = $4
		WHERE id = $1
		RETURNING id, name, slug, owner_id, logo, created_at, updated_at
	`

	team := &models.Team{}
	now := time.Now()
	err := r.db.QueryRow(query, id, name, slug, now).Scan(
		&team.ID, &team.Name, &team.Slug, &team.OwnerID, &team.Logo, &team.CreatedAt, &team.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}

	return team, err
}

func (r *TeamRepository) Delete(id string) error {
	query := `DELETE FROM teams WHERE id = $1`
	_, err := r.db.Exec(query, id)
	return err
}

func (r *TeamRepository) AddMember(teamId, userId string, role models.TeamRole) (*models.TeamMember, error) {
	id := uuid.New().String()
	now := time.Now()

	query := `
		INSERT INTO team_members (id, team_id, user_id, role, created_at)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, team_id, user_id, role, created_at
	`

	member := &models.TeamMember{}
	err := r.db.QueryRow(query, id, teamId, userId, role, now).Scan(
		&member.ID, &member.TeamID, &member.UserID, &member.Role, &member.CreatedAt,
	)

	return member, err
}

func (r *TeamRepository) FindMember(teamId, userId string) (*models.TeamMember, error) {
	query := `
		SELECT id, team_id, user_id, role, created_at
		FROM team_members
		WHERE team_id = $1 AND user_id = $2
	`

	member := &models.TeamMember{}
	err := r.db.QueryRow(query, teamId, userId).Scan(
		&member.ID, &member.TeamID, &member.UserID, &member.Role, &member.CreatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}

	return member, err
}

func (r *TeamRepository) ListMembers(teamId string) ([]models.TeamMemberWithUser, error) {
	query := `
		SELECT tm.id, tm.team_id, tm.user_id, tm.role, tm.created_at,
		       u.id, u.email, u.name, u.image
		FROM team_members tm
		JOIN users u ON tm.user_id = u.id
		WHERE tm.team_id = $1
		ORDER BY tm.created_at ASC
	`

	rows, err := r.db.Query(query, teamId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var members []models.TeamMemberWithUser
	for rows.Next() {
		var m models.TeamMemberWithUser
		err := rows.Scan(
			&m.ID, &m.TeamID, &m.User.ID, &m.Role, &m.JoinedAt,
			&m.User.ID, &m.User.Email, &m.User.Name, &m.User.Image,
		)
		if err != nil {
			return nil, err
		}
		members = append(members, m)
	}

	return members, nil
}

func (r *TeamRepository) RemoveMember(memberId string) error {
	query := `DELETE FROM team_members WHERE id = $1`
	_, err := r.db.Exec(query, memberId)
	return err
}

func (r *TeamRepository) UpdateMemberRole(memberId string, role models.TeamRole) error {
	query := `UPDATE team_members SET role = $1 WHERE id = $2`
	_, err := r.db.Exec(query, role, memberId)
	return err
}

func (r *TeamRepository) ListUserTeams(userId string) ([]models.TeamWithRole, error) {
	query := `
		SELECT t.id, t.name, t.slug, t.owner_id, t.logo, t.created_at, t.updated_at,
		       tm.role, tm.created_at as joined_at
		FROM teams t
		JOIN team_members tm ON t.id = tm.team_id
		WHERE tm.user_id = $1
		ORDER BY tm.created_at DESC
	`

	rows, err := r.db.Query(query, userId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var teams []models.TeamWithRole
	for rows.Next() {
		var t models.TeamWithRole
		err := rows.Scan(
			&t.ID, &t.Name, &t.Slug, &t.OwnerID, &t.Logo, &t.CreatedAt, &t.UpdatedAt,
			&t.Role, &t.JoinedAt,
		)
		if err != nil {
			return nil, err
		}
		teams = append(teams, t)
	}

	return teams, nil
}
