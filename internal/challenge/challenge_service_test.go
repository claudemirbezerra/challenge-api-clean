package challenge

import (
	"testing"
)

func TestNewChallenge(t *testing.T) {
	challenge := NewChallenge("1", "Test Challenge", "This is a test challenge")

	if challenge.ID != "1" {
		t.Errorf("Expected ID to be '1', got '%s'", challenge.ID)
	}

	if challenge.Name != "Test Challenge" {
		t.Errorf("Expected Name to be 'Test Challenge', got '%s'", challenge.Name)
	}

	if challenge.Status != "pending" {
		t.Errorf("Expected Status to be 'pending', got '%s'", challenge.Status)
	}
}

func TestChallengeService_CreateChallenge(t *testing.T) {
	service := NewChallengeService()

	challenge, err := service.CreateChallenge("1", "Test", "Description")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if challenge.ID != "1" {
		t.Errorf("Expected ID to be '1', got '%s'", challenge.ID)
	}
}

func TestChallengeService_CreateChallenge_Duplicate(t *testing.T) {
	service := NewChallengeService()

	_, err := service.CreateChallenge("1", "Test", "Description")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	_, err = service.CreateChallenge("1", "Test 2", "Description 2")
	if err == nil {
		t.Error("Expected error for duplicate ID, got nil")
	}
}

func TestChallengeService_GetChallenge(t *testing.T) {
	service := NewChallengeService()

	_, err := service.CreateChallenge("1", "Test", "Description")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	challenge, err := service.GetChallenge("1")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if challenge.ID != "1" {
		t.Errorf("Expected ID to be '1', got '%s'", challenge.ID)
	}
}

func TestChallengeService_GetChallenge_NotFound(t *testing.T) {
	service := NewChallengeService()

	_, err := service.GetChallenge("999")
	if err == nil {
		t.Error("Expected error for not found challenge, got nil")
	}
}

func TestChallengeService_UpdateChallengeStatus(t *testing.T) {
	service := NewChallengeService()

	_, err := service.CreateChallenge("1", "Test", "Description")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	err = service.UpdateChallengeStatus("1", "completed")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	challenge, _ := service.GetChallenge("1")
	if challenge.Status != "completed" {
		t.Errorf("Expected status to be 'completed', got '%s'", challenge.Status)
	}
}

func TestChallengeService_UpdateChallengeStatus_InvalidStatus(t *testing.T) {
	service := NewChallengeService()

	_, err := service.CreateChallenge("1", "Test", "Description")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	err = service.UpdateChallengeStatus("1", "invalid")
	if err == nil {
		t.Error("Expected error for invalid status, got nil")
	}
}
