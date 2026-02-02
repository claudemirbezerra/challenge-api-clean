package challenge

import (
	"encoding/json"
	"net/http"

	"github.com/claudemirbezerra/challenge-api-clean/internal/logger"
	"github.com/gorilla/mux"
)

// ChallengeHandler gerencia os handlers HTTP para desafios
type ChallengeHandler struct {
	service *ChallengeService
	logger  *logger.Logger
}

// NewChallengeHandler cria uma nova instância do handler
func NewChallengeHandler(service *ChallengeService, logger *logger.Logger) *ChallengeHandler {
	return &ChallengeHandler{
		service: service,
		logger:  logger,
	}
}

// CreateChallenge godoc
// @Summary      Criar um novo desafio
// @Description  Cria um novo desafio com os dados fornecidos
// @Tags         challenges
// @Accept       json
// @Produce      json
// @Param        challenge  body      CreateChallengeRequest  true  "Dados do desafio"
// @Success      201        {object}  Challenge
// @Failure      400        {object}  map[string]string
// @Failure      500        {object}  map[string]string
// @Router       /challenges [post]
func (h *ChallengeHandler) CreateChallenge(w http.ResponseWriter, r *http.Request) {
	var req CreateChallengeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Errorf("Error decoding request: %v", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	challenge, err := h.service.CreateChallenge(req.ID, req.Name, req.Description)
	if err != nil {
		h.logger.Errorf("Error creating challenge: %v", err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	h.logger.Infof("Challenge created: %s", challenge.ID)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(challenge)
}

// GetChallenge godoc
// @Summary      Obter um desafio
// @Description  Retorna um desafio pelo ID
// @Tags         challenges
// @Accept       json
// @Produce      json
// @Param        id   path      string  true  "ID do desafio"
// @Success      200  {object}  Challenge
// @Failure      404  {object}  map[string]string
// @Router       /challenges/{id} [get]
func (h *ChallengeHandler) GetChallenge(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	challenge, err := h.service.GetChallenge(id)
	if err != nil {
		h.logger.Errorf("Error getting challenge: %v", err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(challenge)
}

// ListChallenges godoc
// @Summary      Listar desafios
// @Description  Retorna todos os desafios
// @Tags         challenges
// @Accept       json
// @Produce      json
// @Success      200  {array}   Challenge
// @Router       /challenges [get]
func (h *ChallengeHandler) ListChallenges(w http.ResponseWriter, r *http.Request) {
	challenges := h.service.ListChallenges()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(challenges)
}

// UpdateChallengeStatus godoc
// @Summary      Atualizar status do desafio
// @Description  Atualiza o status de um desafio
// @Tags         challenges
// @Accept       json
// @Produce      json
// @Param        id      path      string                     true  "ID do desafio"
// @Param        status  body      UpdateStatusRequest        true  "Novo status"
// @Success      200     {object}  Challenge
// @Failure      400     {object}  map[string]string
// @Failure      404     {object}  map[string]string
// @Router       /challenges/{id}/status [put]
func (h *ChallengeHandler) UpdateChallengeStatus(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	var req UpdateStatusRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Errorf("Error decoding request: %v", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if err := h.service.UpdateChallengeStatus(id, req.Status); err != nil {
		h.logger.Errorf("Error updating challenge status: %v", err)
		w.Header().Set("Content-Type", "application/json")
		statusCode := http.StatusBadRequest
		if err.Error() == "challenge not found" {
			statusCode = http.StatusNotFound
		}
		w.WriteHeader(statusCode)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	challenge, _ := h.service.GetChallenge(id)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(challenge)
}

// CreateChallengeRequest representa a requisição para criar um desafio
type CreateChallengeRequest struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

// UpdateStatusRequest representa a requisição para atualizar o status
type UpdateStatusRequest struct {
	Status string `json:"status"`
}
