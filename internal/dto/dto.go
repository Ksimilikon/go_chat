package dto

type UserDTO struct {
	ID    uint
	Name  string
	Email string
}

type ChatDTO struct {
	ID        uint
	Name      string
	CreatedAt string
}

type ChatRequest struct {
	ID uint `json:"ChatID" binding:"required,numeric"`
}
type MessageRequest struct {
	Message string `json:"message" binding:"required"`
	ChatID  uint   `json:"ChatID" binding:"required,numeric"`
}
