package models

import "time"

// Organization and Membership are the shared-database tenancy records.
type Organization struct {
	ID                int64      `json:"id"`
	Name              string     `json:"name"`
	Slug              string     `json:"slug"`
	OwnerID           int64      `json:"owner_id"`
	Timezone          string     `json:"timezone"`
	Locale            string     `json:"locale"`
	PlanKey           string     `json:"plan_key"`
	SubscriptionState string     `json:"subscription_state"`
	PeriodEndsAt      *time.Time `json:"period_ends_at"`
	Suspended         bool       `json:"suspended"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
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
	ExpiresAt      *time.Time `json:"expires_at"`
	CreatedAt      time.Time  `json:"created_at"`
}

// Approval and Webhook support the enterprise profile.
type Approval struct {
	ID             int64      `json:"id"`
	OrganizationID int64      `json:"organization_id"`
	RequestedBy    int64      `json:"requested_by"`
	Subject        string     `json:"subject"`
	Status         string     `json:"status"`
	DecisionBy     *int64     `json:"decision_by"`
	DecidedAt      *time.Time `json:"decided_at"`
	CreatedAt      time.Time  `json:"created_at"`
}

type Export struct {
	ID             int64     `json:"id"`
	OrganizationID int64     `json:"organization_id"`
	UserID         int64     `json:"user_id"`
	Resource       string    `json:"resource"`
	Status         string    `json:"status"`
	Path           string    `json:"path"`
	RowCount       int64     `json:"row_count"`
	Truncated      bool      `json:"truncated"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type WebhookInbox struct {
	ID             int64      `json:"id"`
	OrganizationID int64      `json:"organization_id"`
	TokenID        string     `json:"token_id"`
	EventID        string     `json:"event_id"`
	Topic          string     `json:"topic"`
	Event          string     `json:"event"`
	Payload        string     `json:"payload"`
	Signature      string     `json:"-"`
	ReceivedAt     time.Time  `json:"received_at"`
	ProcessedAt    *time.Time `json:"processed_at"`
	CreatedAt      time.Time  `json:"created_at"`
}

func (Organization) TableName() string { return "starter_organizations" }
func (Membership) TableName() string   { return "starter_memberships" }
func (Invitation) TableName() string   { return "starter_invitations" }
func (Approval) TableName() string     { return "starter_approvals" }
func (WebhookInbox) TableName() string { return "starter_webhook_inbox" }

type WebhookEndpoint struct {
	ID             int64     `json:"id"`
	OrganizationID int64     `json:"organization_id"`
	URL            string    `json:"url"`
	Secret         string    `json:"-"`
	Active         bool      `json:"active"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type WebhookDelivery struct {
	ID             int64      `json:"id"`
	EndpointID     int64      `json:"endpoint_id"`
	OrganizationID int64      `json:"organization_id"`
	EventID        string     `json:"event_id"`
	Topic          string     `json:"topic"`
	Payload        string     `json:"payload"`
	Status         string     `json:"status"`
	Attempts       int        `json:"attempts"`
	NextAttemptAt  *time.Time `json:"next_attempt_at"`
	LastError      string     `json:"last_error"`
	CreatedAt      time.Time  `json:"created_at"`
	DeliveredAt    *time.Time `json:"delivered_at"`
}

func (WebhookEndpoint) TableName() string { return "starter_webhook_endpoints" }
func (WebhookDelivery) TableName() string { return "starter_webhook_deliveries" }
