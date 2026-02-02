package challenge

import (
	"errors"
)

// ChallengeService gerencia a lógica de negócio dos desafios
type ChallengeService struct {
	challenges map[string]*Challenge
}

// NewChallengeService cria uma nova instância do serviço
func NewChallengeService() *ChallengeService {
	return &ChallengeService{
		challenges: make(map[string]*Challenge),
	}
}

// CreateChallenge cria um novo desafio
func (s *ChallengeService) CreateChallenge(id, name, description string) (*Challenge, error) {
	if id == "" {
		return nil, errors.New("id cannot be empty")
	}
	if name == "" {
		return nil, errors.New("name cannot be empty")
	}

	if _, exists := s.challenges[id]; exists {
		return nil, errors.New("challenge already exists")
	}

	challenge := NewChallenge(id, name, description)
	s.challenges[id] = challenge
	return challenge, nil
}

// GetChallenge retorna um desafio pelo ID
func (s *ChallengeService) GetChallenge(id string) (*Challenge, error) {
	challenge, exists := s.challenges[id]
	if !exists {
		return nil, errors.New("challenge not found")
	}
	return challenge, nil
}

// ListChallenges retorna todos os desafios
func (s *ChallengeService) ListChallenges() []*Challenge {
	challenges := make([]*Challenge, 0, len(s.challenges))
	for _, challenge := range s.challenges {
		challenges = append(challenges, challenge)
	}
	return challenges
}

// UpdateChallengeStatus atualiza o status de um desafio
func (s *ChallengeService) UpdateChallengeStatus(id, status string) error {
	challenge, exists := s.challenges[id]
	if !exists {
		return errors.New("challenge not found")
	}

	validStatuses := map[string]bool{
		"pending":     true,
		"in_progress": true,
		"completed":   true,
	}

	if !validStatuses[status] {
		return errors.New("invalid status")
	}

	challenge.Status = status
	return nil
}
