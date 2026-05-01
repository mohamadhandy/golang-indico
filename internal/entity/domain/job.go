package domain

import "time"

type JobStatus string

const (
	JobStatusQueued    JobStatus = "QUEUED"
	JobStatusRunning   JobStatus = "RUNNING"
	JobStatusDone      JobStatus = "DONE"
	JobStatusCancelled JobStatus = "CANCELLED"
	JobStatusFailed    JobStatus = "FAILED"
)

type Job struct {
	ID          string    `db:"id"`
	Status      JobStatus `db:"status"`
	FromDate    time.Time `db:"from_date"`
	ToDate      time.Time `db:"to_date"`
	Total       int64     `db:"total"`
	Processed   int64     `db:"processed"`
	ResultPath  string    `db:"result_path"`
	CreatedAt   time.Time `db:"created_at"`
	UpdatedAt   time.Time `db:"updated_at"`
}
