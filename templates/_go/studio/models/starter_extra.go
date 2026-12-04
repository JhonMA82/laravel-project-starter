package models

import "time"

// Organization and Membership are the shared-database tenancy records.
type Organization struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Slug      string    `json:"slug"`
	OwnerID   int64     `json:"owner_id"`
	Suspended bool      `json:"suspended"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Membership struct {
	ID             int64     `json:"id"`
	OrganizationID int64     `json:"organization_id"`
	UserID         int64     `json:"user_id"`
	Role           string    `json:"role"`
	CreatedAt      time.Time `json:"created_at"`
}

type Invitation struct {
	ID             int64      `json:"id"`
	OrganizationID int64      `json:"organization_id"`
	Email          string     `json:"email"`
	Token          string     `json:"-"`
	AcceptedAt     *time.Time `json:"accepted_at"`
	CreatedAt      time.Time  `json:"created_at"`
}

// Approval and Webhook support the enterprise profile.
type Approval struct {
	ID          int64      `json:"id"`
	RequestedBy int64      `json:"requested_by"`
	Subject     string     `json:"subject"`
	Status      string     `json:"status"`
	DecisionBy  *int64     `json:"decision_by"`
	DecidedAt   *time.Time `json:"decided_at"`
	CreatedAt   time.Time  `json:"created_at"`
}

type WebhookInbox struct {
	ID          int64     `json:"id"`
	Event       string    `json:"event"`
	Payload     string    `json:"payload"`
	Signature   string    `json:"-"`
	ProcessedAt time.Time `json:"processed_at"`
	CreatedAt   time.Time `json:"created_at"`
}

func (Organization) TableName() string  { return "starter_organizations" }
func (Membership) TableName() string    { return "starter_memberships" }
func (Invitation) TableName() string    { return "starter_invitations" }
func (Approval) TableName() string      { return "starter_approvals" }
func (WebhookInbox) TableName() string  { return "starter_webhook_inbox" }
