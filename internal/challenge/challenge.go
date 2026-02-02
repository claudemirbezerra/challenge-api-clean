package challenge

// Challenge representa um desafio de exemplo
type Challenge struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Status      string `json:"status"`
}

// NewChallenge cria uma nova instância de Challenge
func NewChallenge(id, name, description string) *Challenge {
	return &Challenge{
		ID:          id,
		Name:        name,
		Description: description,
		Status:      "pending",
	}
}
