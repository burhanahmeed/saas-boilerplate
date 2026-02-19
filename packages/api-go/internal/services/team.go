package services

import (
	"errors"

	"github.com/saas-boilerplate/api-go/internal/models"
	"github.com/saas-boilerplate/api-go/internal/repository"
)

type TeamService struct {
	teamRepo *repository.TeamRepository
	userRepo *repository.UserRepository
}

func NewTeamService(
	teamRepo *repository.TeamRepository,
	userRepo *repository.UserRepository,
) *TeamService {
	return &TeamService{
		teamRepo: teamRepo,
		userRepo: userRepo,
	}
}

func (s *TeamService) ListTeams(userId string) ([]models.TeamWithRole, error) {
	return s.teamRepo.ListUserTeams(userId)
}

func (s *TeamService) CreateTeam(name, slug, ownerId string) (*models.Team, error) {
	// Check if slug is taken
	existing, _ := s.teamRepo.FindBySlug(slug)
	if existing != nil {
		return nil, errors.New("team slug already exists")
	}

	return s.teamRepo.Create(name, slug, ownerId)
}

func (s *TeamService) GetTeam(teamId, userId string) (*models.TeamWithRole, error) {
	// Check if user is member
	member, err := s.teamRepo.FindMember(teamId, userId)
	if err != nil {
		return nil, err
	}
	if member == nil {
		return nil, errors.New("team not found")
	}

	team, err := s.teamRepo.FindByID(teamId)
	if err != nil {
		return nil, err
	}

	return &models.TeamWithRole{
		Team:     *team,
		Role:     member.Role,
		JoinedAt: member.CreatedAt,
	}, nil
}

func (s *TeamService) UpdateTeam(teamId, userId, name, slug string) (*models.Team, error) {
	// Check if user is owner or admin
	member, err := s.teamRepo.FindMember(teamId, userId)
	if err != nil {
		return nil, err
	}
	if member == nil || (member.Role != models.TeamRoleOwner && member.Role != models.TeamRoleAdmin) {
		return nil, errors.New("only owners and admins can update teams")
	}

	return s.teamRepo.Update(teamId, name, slug)
}

func (s *TeamService) DeleteTeam(teamId, userId string) error {
	// Check if user is owner
	member, err := s.teamRepo.FindMember(teamId, userId)
	if err != nil {
		return err
	}
	if member == nil || member.Role != models.TeamRoleOwner {
		return errors.New("only owners can delete teams")
	}

	return s.teamRepo.Delete(teamId)
}

func (s *TeamService) ListMembers(teamId, userId string) ([]models.TeamMemberWithUser, error) {
	// Check if user is member
	member, err := s.teamRepo.FindMember(teamId, userId)
	if err != nil {
		return nil, err
	}
	if member == nil {
		return nil, errors.New("team not found")
	}

	return s.teamRepo.ListMembers(teamId)
}

func (s *TeamService) AddMember(teamId, email string, role models.TeamRole, requesterId string) (*models.TeamMemberWithUser, error) {
	// Check if requester is owner or admin
	member, err := s.teamRepo.FindMember(teamId, requesterId)
	if err != nil {
		return nil, err
	}
	if member == nil || (member.Role != models.TeamRoleOwner && member.Role != models.TeamRoleAdmin) {
		return nil, errors.New("only owners and admins can add members")
	}

	// Find user to add
	userToAdd, err := s.userRepo.FindByEmail(email)
	if err != nil {
		return nil, err
	}
	if userToAdd == nil {
		return nil, errors.New("user not found")
	}

	// Check if already a member
	existing, _ := s.teamRepo.FindMember(teamId, userToAdd.ID)
	if existing != nil {
		return nil, errors.New("user is already a member")
	}

	// Add member
	newMember, err := s.teamRepo.AddMember(teamId, userToAdd.ID, role)
	if err != nil {
		return nil, err
	}

	return &models.TeamMemberWithUser{
		ID:       newMember.ID,
		Role:     newMember.Role,
		JoinedAt: newMember.CreatedAt,
		User:     *userToAdd,
	}, nil
}

func (s *TeamService) RemoveMember(memberId, userId string) error {
	// Get member to remove
	member, err := s.teamRepo.FindMemberBy(memberId)
	// ... (implementation details)

	return s.teamRepo.RemoveMember(memberId)
}

func (s *TeamService) UpdateMemberRole(memberId string, role models.TeamRole, userId string) error {
	// Implementation would check permissions
	return s.teamRepo.UpdateMemberRole(memberId, role)
}

func (s *TeamService) SwitchTeam(teamId, userId string) (*models.TeamWithRole, error) {
	member, err := s.teamRepo.FindMember(teamId, userId)
	if err != nil {
		return nil, err
	}
	if member == nil {
		return nil, errors.New("team not found")
	}

	team, err := s.teamRepo.FindByID(teamId)
	if err != nil {
		return nil, err
	}

	return &models.TeamWithRole{
		Team:     *team,
		Role:     member.Role,
		JoinedAt: member.CreatedAt,
	}, nil
}
