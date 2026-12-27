// Package domain holds the CSV import job entity.
package domain

import "time"

type Job struct {
	ID            string
	TenantID      string
	CreatedBy     string
	Filename      string
	CSVContent    string
	Status        string
	TotalRows     int
	SuccessRows   int
	DuplicateRows int
	ErrorRows     int
	Attempts      int
	CreatedAt     time.Time
	CompletedAt   *time.Time
}

type RowResult struct {
	RowNumber int
	Status    string // success | duplicate | error
	Message   string
}
