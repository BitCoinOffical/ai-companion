package handlers

import (
	"github.com/BitCoinOffical/ai-companion/internal/api/response"
	"github.com/BitCoinOffical/ai-companion/internal/domain/dto"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type CompanionHandler struct {
	logger *zap.Logger
	apiKey string
}

func NewCompanionHandler(logger *zap.Logger, apiKey string) *CompanionHandler {
	return &CompanionHandler{logger: logger, apiKey: apiKey}
}

func (h *CompanionHandler) TellCompanion(c *gin.Context) {
	var req dto.TellCompanionDTO
	if err := c.ShouldBindBodyWithJSON(&req); err != nil {
		response.BadRequest(c, err, "invalid request body", h.logger)
		return
	}

}
