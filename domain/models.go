package domain

import "time"

type Role string

const (
	RoleStudent Role = "student"
	RoleTeacher Role = "teacher"
	RoleMentor  Role = "mentor"
	RoleSafety  Role = "safety"
	RoleAdmin   Role = "admin"
)

type PlacementStatus string

const (
	PlacementDraft      PlacementStatus = "draft"
	PlacementSigned     PlacementStatus = "signed"
	PlacementTraining   PlacementStatus = "training"
	PlacementActive     PlacementStatus = "active"
	PlacementCompleted  PlacementStatus = "completed"
	PlacementTerminated PlacementStatus = "terminated"
)

type EvidenceStatus string

const (
	EvidenceSubmitted EvidenceStatus = "submitted"
	EvidenceAccepted  EvidenceStatus = "accepted"
	EvidenceRejected  EvidenceStatus = "rejected"
)

type User struct {
	ID           int64
	Username     string
	DisplayName  string
	Role         Role
	PasswordHash string
	Active       bool
	CreatedAt    time.Time
}
type Session struct {
	ID        string
	UserID    int64
	ExpiresAt time.Time
	RevokedAt *time.Time
}
type Company struct {
	ID        int64
	Name      string
	City      string
	Active    bool
	CreatedAt time.Time
}
type Position struct {
	ID        int64
	CompanyID int64
	Title     string
	Capacity  int
	Filled    int
	Version   int
	Active    bool
}
type Student struct {
	ID       int64
	UserID   int64
	Name     string
	Major    string
	Credits  int
	Eligible bool
}
type Placement struct {
	ID           int64
	StudentID    int64
	PositionID   int64
	Status       PlacementStatus
	StartDate    time.Time
	EndDate      *time.Time
	Version      int
	AgreementRef string
}
type Training struct {
	ID          int64
	PlacementID int64
	Title       string
	Passed      bool
	CompletedAt *time.Time
}
type Attendance struct {
	ID          int64
	PlacementID int64
	WorkDate    time.Time
	Location    string
	Minutes     int
	Verified    bool
}
type Evidence struct {
	ID          int64
	PlacementID int64
	Kind        string
	Summary     string
	Status      EvidenceStatus
	SubmittedBy int64
	ReviewedBy  *int64
	SubmittedAt time.Time
}
type SafetyEvent struct {
	ID           int64
	PlacementID  int64
	Severity     string
	Description  string
	ReportedAt   time.Time
	ResolvedAt   *time.Time
	Confidential bool
}
type AuditEvent struct {
	ID        int64
	ActorID   *int64
	Action    string
	Entity    string
	EntityID  int64
	Result    string
	RequestID string
	CreatedAt time.Time
}
type Job struct {
	ID          int64
	Kind        string
	Payload     string
	Attempts    int
	AvailableAt time.Time
	CompletedAt *time.Time
	LastError   string
}
