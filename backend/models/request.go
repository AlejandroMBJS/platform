package models

import "time"

type RequestStatus string

const (
	PENDING  RequestStatus = "PENDING"
	APPROVED RequestStatus = "APPROVED"
	REJECTED RequestStatus = "REJECTED"
)

type FundType string

const (
	TRAVEL  FundType = "TRAVEL"
	EQUIP   FundType = "EQUIPMENT"
	OTHER   FundType = "OTHER"
)

type Priority string

const (
	LOW    Priority = "LOW"
	MEDIUM Priority = "MEDIUM"
	HIGH   Priority = "HIGH"
	URGENT Priority = "URGENT"
)

// Vacation Request
type VacationRequest struct {
	ID           string        `gorm:"primaryKey"`
	EmployeeID   string
	StartDate    time.Time
	EndDate      time.Time
	Reason       string
	Status       RequestStatus `gorm:"default:PENDING"`
	CreatedAt    time.Time
}

// Fund Request
type FundRequest struct {
	ID           string    `gorm:"primaryKey"`
	EmployeeID   string
	FundType     FundType
	Amount       float64
	RequestType  string
	Reason       string
	Status       RequestStatus `gorm:"default:PENDING"`
	CreatedAt    time.Time
}

// General Request
type GeneralRequest struct {
	ID           string    `gorm:"primaryKey"`
	EmployeeID   string
	RequestType  string
	Subject      string
	Description  string
	Priority     Priority
	Status       RequestStatus `gorm:"default:PENDING"`
	CreatedAt    time.Time
}
