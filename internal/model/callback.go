package model

type CallbackRequest struct {
	TaskID uint   `json:"task_id"`
	Status string `json:"status"`
	Result string `json:"result"`
}

type CallbackResponse struct {
	TaskID  uint   `json:"task_id"`
	Message string `json:"message"`
	Status  string `json:"status"`
}
