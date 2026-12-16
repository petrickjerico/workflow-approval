package model

type WorkflowStep struct {
	ID         string `json:"id"`
	WorkflowID string `json:"workflow_id"`
	Level      int    `json:"level"`
	Actor      string `json:"actor"`
	Conditions string `json:"conditions"`
}
