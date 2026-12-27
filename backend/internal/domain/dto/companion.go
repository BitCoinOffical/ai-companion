package dto

type TellCompanionDTO struct {
	Message string `json:"message" binding:"required"`
}
