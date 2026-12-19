package model

type Response struct {
	Success bool        `json:"success" example:"true"`
	Data    interface{} `json:"data"`
	Error   *string     `json:"error" example:"Invalid request"`
}
