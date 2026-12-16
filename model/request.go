package model

type WorkflowRequest struct {
	ID          string `json:"id"`
	WorkflowID  string `json:"workflow_id"`
	CurrentStep string `json:"current_step"`
	Status      string `json:"status"`
	Amount      string `json:"amount"`
	CreatedAt   string `json:"created_at"`
}
