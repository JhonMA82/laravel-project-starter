package models

import "time"

// Role is a named set of permissions.
type Role struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Protected   bool      `json:"protected"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	Permissions []string  `json:"permissions" db:"-"`
}

// RolePermission links a role to one permission.
type RolePermission struct {
	RoleID     int64  `json:"role_id"`
	Permission string `json:"permission"`
}

// RoleAssignment links a user to a role.
type RoleAssignment struct {
	RoleID int64 `json:"role_id"`
	UserID int64 `json:"user_id"`
}

// AuditEvent is one functional audit record.
type AuditEvent struct {
	ID             int64     `json:"id"`
	ActorID        int64     `json:"actor_id"`
	OrganizationID int64     `json:"organization_id"`
	Action         string    `json:"action"`
	Resource       string    `json:"resource"`
	ResourceID     int64     `json:"resource_id"`
	Outcome        string    `json:"outcome"`
	Changes        string    `json:"changes"`
	CorrelationID  string    `json:"correlation_id"`
	IP             string    `json:"ip"`
	OccurredAt     time.Time `json:"occurred_at"`
}

// Notification is a persistent user notification.
type Notification struct {
	ID             string     `json:"id"`
	UserID         int64      `json:"user_id"`
	OrganizationID int64      `json:"organization_id"`
	Title          string     `json:"title"`
	Body           string     `json:"body"`
	Category       string     `json:"category"`
	ReadAt         *time.Time `json:"read_at"`
	CreatedAt      time.Time  `json:"created_at"`
}

// Document is an uploaded private file.
type Document struct {
	ID             int64     `json:"id"`
	UserID         int64     `json:"user_id"`
	OrganizationID int64     `json:"organization_id"`
	Name           string    `json:"name"`
	Path           string    `json:"path"`
	Mime           string    `json:"mime"`
	Size           int64     `json:"size"`
	CreatedAt      time.Time `json:"created_at"`
}

// APIToken is a hashed personal access token or webhook signing key.
type APIToken struct {
	ID             string     `json:"id"`
	UserID         int64      `json:"user_id"`
	OrganizationID int64      `json:"organization_id"`
	Label          string     `json:"label"`
	Purpose        string     `json:"purpose"`
	TokenHash      string     `json:"-"`
	SigningSecret  string     `json:"-"`
	ExpiresAt      time.Time  `json:"expires_at"`
	RevokedAt      *time.Time `json:"revoked_at"`
	CreatedAt      time.Time  `json:"created_at"`
}

// Preference stores per-user appearance and email settings.
type Preference struct {
	UserID             int64     `json:"user_id"`
	Theme              string    `json:"theme"`
	Locale             string    `json:"locale"`
	Timezone           string    `json:"timezone"`
	EmailNotifications bool      `json:"email_enabled"`
	UpdatedAt          time.Time `json:"updated_at"`
}

func (Role) TableName() string           { return "access_roles" }
func (RolePermission) TableName() string { return "access_permissions" }
func (RoleAssignment) TableName() string { return "access_assignments" }
func (AuditEvent) TableName() string     { return "audit_events" }
func (Notification) TableName() string   { return "starter_notifications" }
func (Document) TableName() string       { return "starter_documents" }
func (APIToken) TableName() string       { return "starter_api_tokens" }
func (Preference) TableName() string     { return "starter_preferences" }
