package vps4you

import "time"

// PaginationMeta matches the API v2 list envelope meta object.
type PaginationMeta struct {
	Page       int  `json:"page"`
	PerPage    int  `json:"per_page"`
	Total      int  `json:"total"`
	TotalPages int  `json:"total_pages"`
	Truncated  bool `json:"truncated,omitempty"`
}

// ListOptions configures pagination query parameters.
type ListOptions struct {
	Page    int
	PerPage int
}

// ListResponse is a generic paginated API v2 response.
type ListResponse[T any] struct {
	Data []T            `json:"data"`
	Meta PaginationMeta `json:"meta"`
}

// SingleResponse is a generic single-resource API v2 response.
type SingleResponse[T any] struct {
	Data     T        `json:"data"`
	Warnings []string `json:"warnings,omitempty"`
}

// Action represents an asynchronous API v2 job.
type Action struct {
	ID            string         `json:"id"`
	ResourceType  string         `json:"resource_type"`
	ResourceID    *string        `json:"resource_id"`
	Command       string         `json:"command"`
	Status        string         `json:"status"`
	Progress      int            `json:"progress"`
	ProxmoxCronID *int           `json:"proxmox_cron_id,omitempty"`
	ProxmoxUPID   *string        `json:"proxmox_upid,omitempty"`
	RequestMeta   map[string]any `json:"request_meta,omitempty"`
	ResultMeta    map[string]any `json:"result_meta,omitempty"`
	Error         *ActionError   `json:"error,omitempty"`
	CreatedAt     *string        `json:"created_at,omitempty"`
	StartedAt     *string        `json:"started_at,omitempty"`
	FinishedAt    *string        `json:"finished_at,omitempty"`
	UpdatedAt     *string        `json:"updated_at,omitempty"`
	ProjectID     *int           `json:"project_id,omitempty"`
	Tags          []string       `json:"tags,omitempty"`
}

// ActionError holds failure metadata on an async Action.
type ActionError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// ActionResponse wraps the 202 async action payload (`{ "action": ... }`).
type ActionResponse struct {
	Action Action `json:"action"`
}

// WaitOptions controls polling behavior for WaitForAction and WaitForVPSReady.
type WaitOptions struct {
	PollInterval    time.Duration
	MaxPollInterval time.Duration
	Timeout         time.Duration
	OnProgress      func(any)
}

// RequestOptions configures per-call headers such as Idempotency-Key and dry_run.
type RequestOptions struct {
	IdempotencyKey string
	DryRun         bool
	Headers        map[string]string
}

// Account represents `/account`.
type Account map[string]any

// VPS represents a VPS resource.
type VPS struct {
	ID           int      `json:"id"`
	Type         string   `json:"type"`
	Name         string   `json:"name"`
	CustomName   *string  `json:"custom_name"`
	StatusCode   int      `json:"status_code"`
	Status       string   `json:"status"`
	PowerStatus  *string  `json:"power_status"`
	MainIP       *string  `json:"main_ip"`
	ReverseDNS   *string  `json:"reverse_dns"`
	CPU          *int     `json:"cpu"`
	RAMMB        *int     `json:"ram_mb"`
	SSDGB        *int     `json:"ssd_gb"`
	HDDGB        *int     `json:"hdd_gb"`
	Price        float64  `json:"price"`
	Currency     string   `json:"currency"`
	ToSSuspended bool     `json:"tos_suspended"`
	ProjectID    *int     `json:"project_id"`
	Tags         []string `json:"tags"`
}

// Domain represents a domain service.
type Domain map[string]any

// DNSRecord represents a DNS zone record.
type DNSRecord struct {
	ID        *int     `json:"id,omitempty"`
	Name      string   `json:"name"`
	Type      string   `json:"type"`
	Prio      *int     `json:"prio,omitempty"`
	Weight    *int     `json:"weight,omitempty"`
	Port      *int     `json:"port,omitempty"`
	TTL       int      `json:"ttl,omitempty"`
	Data      string   `json:"data"`
	ProjectID *int     `json:"project_id,omitempty"`
	Tags      []string `json:"tags,omitempty"`
}

// S3Bucket represents an S3 bucket.
type S3Bucket struct {
	Name      string   `json:"name"`
	QuotaMB   int      `json:"quota_mb"`
	Access    string   `json:"access"`
	CreatedAt *string  `json:"created_at,omitempty"`
	ProjectID *int     `json:"project_id,omitempty"`
	Tags      []string `json:"tags,omitempty"`
}

// VPN represents a VPN service.
type VPN map[string]any

// SSHKey represents an OpenSSH public key entry.
type SSHKey map[string]any

// CloudInitProfile represents a reusable Cloud-Init user-data profile.
type CloudInitProfile map[string]any

// Webhook represents a webhook subscription.
type Webhook map[string]any

// APIToken represents scoped token metadata (plaintext token only returned once on create).
type APIToken map[string]any

// Organization represents a Phase 2 organization resource.
type Organization map[string]any

// Project represents a Phase 2 project resource.
type Project map[string]any

// Snapshot represents a Phase 2 VPS snapshot resource.
type Snapshot map[string]any

// GoldenImage represents a Phase 2 golden image template resource.
type GoldenImage map[string]any

// FloatingIP represents a Floating / Failover IPv4+IPv6 resource.
type FloatingIP map[string]any
