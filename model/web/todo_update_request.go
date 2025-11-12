package web

type TodoUpdateRequest struct {
	Id          int     `validate:"required"`
	Title       *string `validate:"required" json:"title"`
	IsCompleted *bool   `json:"is_completed"`
}
