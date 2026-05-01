package web

type CreateSettlementJobRequest struct {
	From string `json:"from" binding:"required"` // "2025-01-01"
	To   string `json:"to" binding:"required"`   // "2025-01-31"
}

type JobResponse struct {
	JobID       string `json:"job_id"`
	Status      string `json:"status"`
	Progress    int    `json:"progress,omitempty"`   // 0-100
	Processed   int64  `json:"processed,omitempty"`
	Total       int64  `json:"total,omitempty"`
	DownloadURL string `json:"download_url,omitempty"`
}
