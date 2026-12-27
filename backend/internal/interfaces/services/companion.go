package services

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/BitCoinOffical/ai-companion/internal/domain/dto"
	"github.com/BitCoinOffical/ai-companion/internal/domain/models"
)

const (
	model      = "openai/gpt-oss-20b"
	systemRole = "system"
	userRole   = "user"
)

type CompanionService struct {
}

func NewCompanionService() *CompanionService {
	return &CompanionService{}
}

func (s *CompanionService) TellCompanion(req *dto.TellCompanionDTO) (*models.GroqRequest, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("os.UserHomeDir: %w", err)
	}
	instructions, err := os.ReadFile(
		filepath.Join(homeDir, "backend/config/instruction/instruction.txt"),
	)
	if err != nil {
		return nil, fmt.Errorf("os.ReadFile: %w", err)
	}

	message := models.GroqRequest{
		Model: model,
		Messages: []models.Message{
			{
				Role:    systemRole,
				Content: string(instructions),
			},

			{
				Role:    userRole,
				Content: req.Message,
			},
		},
	}

	return &message, nil
}
