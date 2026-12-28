package model

import "time"

const (
	SectionAI     = "ai"
	SectionACG    = "acg"
	SectionFollow = "follow_up"

	SectionReady   = "ready"
	SectionPartial = "partial"
	SectionFailed  = "failed"

	ContentComplete = "complete"
	ContentPartial  = "partial"
	ContentFailed   = "failed"

	VersionDraft     = "draft"
	VersionPartial   = "partial"
	VersionPublished = "published"
	VersionFailed    = "failed"

	FollowOnce       = "once"
	FollowContinuous = "continuous"

	FollowPending   = "pending"
	FollowActive    = "active"
	FollowPaused    = "paused"
	FollowCompleted = "completed"
	FollowCancelled = "cancelled"

	RunPending   = "pending"
	RunCompleted = "completed"
	RunNoUpdate  = "no_update"
	RunFailed    = "failed"

	ActionUpdateNote = "update_note"
	ActionPause      = "pause"
	ActionResume     = "resume"
	ActionCancel     = "cancel"
)

type User struct {
	ID       string `json:"id"`
	Username string `json:"username"`
}

type Session struct {
	UserID    string
	Username  string
	CSRFToken string
	ExpiresAt time.Time
}

// UploadPayload mirrors the Foundation edition upload contract.
type UploadPayload struct {
	SchemaVersion int             `json:"schema_version"`
	GenerationID  string          `json:"generation_id"`
	EditionDate   string          `json:"edition_date"`
	Sections      []UploadSection `json:"sections"`
}

type UploadSection struct {
	Kind          string       `json:"kind"`
	Status        string       `json:"status"`
	BriefMarkdown string       `json:"brief_markdown"`
	ErrorSummary  string       `json:"error_summary,omitempty"`
	Items         []UploadItem `json:"items"`
}

type UploadItem struct {
	ClientItemKey  string         `json:"client_item_key"`
	Title          string         `json:"title"`
	Summary        string         `json:"summary"`
	DetailMarkdown string         `json:"detail_markdown"`
	PublishedAt    *time.Time     `json:"published_at"`
	EventKey       string         `json:"event_key"`
	FollowRunID    *string        `json:"follow_run_id"`
	Importance     int            `json:"importance,omitempty"`
	SortOrder      int            `json:"sort_order,omitempty"`
	Sources        []UploadSource `json:"sources"`
}

type UploadSource struct {
	SourceKey     string     `json:"source_key"`
	Title         string     `json:"title"`
	URL           string     `json:"url"`
	NormalizedURL string     `json:"normalized_url,omitempty"`
	SiteName      string     `json:"site_name"`
	PublishedAt   *time.Time `json:"published_at"`
	Provider      string     `json:"provider"`
}

type NormalizedSource struct {
	SourceKey     string     `json:"source_key"`
	Title         string     `json:"title"`
	URL           string     `json:"url"`
	NormalizedURL string     `json:"normalized_url"`
	SiteName      string     `json:"site_name"`
	PublishedAt   *time.Time `json:"published_at"`
	Provider      string     `json:"provider"`
	SortOrder     int        `json:"sort_order"`
}

type NormalizedItem struct {
	ClientItemKey  string             `json:"client_item_key"`
	Title          string             `json:"title"`
	Summary        string             `json:"summary"`
	DetailMarkdown string             `json:"detail_markdown"`
	PublishedAt    *time.Time         `json:"published_at"`
	EventKey       string             `json:"event_key"`
	FollowRunID    *string            `json:"follow_run_id"`
	Importance     int                `json:"importance"`
	SortOrder      int                `json:"sort_order"`
	Sources        []NormalizedSource `json:"sources"`
}

type NormalizedSection struct {
	Kind          string           `json:"kind"`
	Status        string           `json:"status"`
	BriefMarkdown string           `json:"brief_markdown"`
	ErrorSummary  string           `json:"error_summary,omitempty"`
	SortOrder     int              `json:"sort_order"`
	Items         []NormalizedItem `json:"items"`
}

type NormalizedEdition struct {
	SchemaVersion int                 `json:"schema_version"`
	GenerationID  string              `json:"generation_id"`
	EditionDate   string              `json:"edition_date"`
	Sections      []NormalizedSection `json:"sections"`
	ContentHash   string              `json:"-"`
	ContentStatus string              `json:"-"`
	LeadTitle     string              `json:"-"`
	LeadSummary   string              `json:"-"`
}

type UploadResult struct {
	EditionDate   string `json:"edition_date"`
	GenerationID  string `json:"generation_id"`
	Status        string `json:"status"`
	ContentStatus string `json:"content_status"`
	Created       bool   `json:"created"`
}

type PublishResult struct {
	EditionDate    string `json:"edition_date"`
	GenerationID   string `json:"generation_id"`
	Status         string `json:"status"`
	ContentStatus  string `json:"content_status"`
	AlreadyCurrent bool   `json:"already_current"`
}

type EditionSummary struct {
	EditionDate   string     `json:"edition_date"`
	GenerationID  string     `json:"generation_id"`
	Status        string     `json:"status"`
	ContentStatus string     `json:"content_status"`
	SchemaVersion int        `json:"schema_version"`
	PublishedAt   *time.Time `json:"published_at"`
	CreatedAt     time.Time  `json:"created_at"`
	LeadTitle     string     `json:"lead_title"`
	LeadSummary   string     `json:"lead_summary"`
	ItemCount     int        `json:"item_count"`
	AICount       int        `json:"ai_count"`
	ACGCount      int        `json:"acg_count"`
	FollowCount   int        `json:"follow_count"`
	SourceCount   int        `json:"source_count"`
	IssueNumber   int        `json:"issue_number"`
}

type Source struct {
	ID            string     `json:"id"`
	SourceKey     string     `json:"source_key"`
	Title         string     `json:"title"`
	URL           string     `json:"url"`
	NormalizedURL string     `json:"normalized_url"`
	SiteName      string     `json:"site_name"`
	PublishedAt   *time.Time `json:"published_at"`
	Provider      string     `json:"provider"`
}

type Item struct {
	ID             string     `json:"id"`
	ClientItemKey  string     `json:"client_item_key"`
	Title          string     `json:"title"`
	Summary        string     `json:"summary"`
	DetailMarkdown string     `json:"detail_markdown"`
	PublishedAt    *time.Time `json:"published_at"`
	EventKey       string     `json:"event_key"`
	FollowRunID    string     `json:"follow_run_id,omitempty"`
	Importance     int        `json:"importance"`
	SortOrder      int        `json:"sort_order"`
	Sources        []Source   `json:"sources"`
}

type Section struct {
	ID            string `json:"id"`
	Kind          string `json:"kind"`
	Status        string `json:"status"`
	BriefMarkdown string `json:"brief_markdown"`
	ErrorSummary  string `json:"error_summary,omitempty"`
	SortOrder     int    `json:"sort_order"`
	Items         []Item `json:"items"`
}

type EditionDetail struct {
	EditionSummary
	Sections []Section `json:"sections"`
}

type SearchResult struct {
	ID          string `json:"id"`
	VersionID   string `json:"version_id"`
	EditionDate string `json:"edition_date"`
	SectionKind string `json:"section_kind"`
	Title       string `json:"title"`
	Summary     string `json:"summary"`
	Importance  int    `json:"importance"`
	SourceCount int    `json:"source_count"`
}

// FollowTask is the task shape consumed by Foundation's cloud client.
type FollowTask struct {
	FollowRunID       string    `json:"follow_run_id"`
	FollowUpID        string    `json:"follow_up_id"`
	Mode              string    `json:"mode"`
	TargetEditionDate string    `json:"target_edition_date"`
	SelectedText      string    `json:"selected_text"`
	Prefix            string    `json:"prefix"`
	Suffix            string    `json:"suffix"`
	Note              string    `json:"note"`
	SourceEditionDate string    `json:"source_edition_date"`
	SourceItemTitle   string    `json:"source_item_title"`
	History           []string  `json:"history"`
	Status            string    `json:"status"`
	AckStatus         string    `json:"ack_status"`
	AttemptNumber     int       `json:"attempt_number"`
	PulledAt          time.Time `json:"pulled_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

type LatestRun struct {
	ID                 string     `json:"id"`
	TargetEditionDate  string     `json:"target_edition_date"`
	Status             string     `json:"status"`
	ResultItemKey      string     `json:"result_item_key,omitempty"`
	ResultGenerationID string     `json:"result_generation_id,omitempty"`
	ResultItemID       string     `json:"result_item_id,omitempty"`
	ResultTitle        string     `json:"result_title,omitempty"`
	AttemptNumber      int        `json:"attempt_number"`
	LastError          string     `json:"last_error,omitempty"`
	CompletedAt        *time.Time `json:"completed_at,omitempty"`
}

type FollowUpSummary struct {
	ID                string     `json:"id"`
	DocumentVersionID string     `json:"document_version_id"`
	ItemID            string     `json:"item_id"`
	ItemTitle         string     `json:"item_title"`
	EditionDate       string     `json:"edition_date"`
	SelectedText      string     `json:"selected_text"`
	Prefix            string     `json:"prefix"`
	Suffix            string     `json:"suffix"`
	StartOffset       int        `json:"start_offset"`
	EndOffset         int        `json:"end_offset"`
	Note              string     `json:"note"`
	Mode              string     `json:"mode"`
	Status            string     `json:"status"`
	ClientRequestID   string     `json:"client_request_id"`
	RetryRequested    bool       `json:"retry_requested"`
	LastCheckedAt     *time.Time `json:"last_checked_at"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
	RunCount          int        `json:"run_count"`
	ResultCount       int        `json:"result_count"`
	LatestRun         *LatestRun `json:"latest_run,omitempty"`
}

type FollowRun struct {
	ID                 string     `json:"id"`
	FollowUpID         string     `json:"follow_up_id"`
	Mode               string     `json:"mode"`
	TargetEditionDate  string     `json:"target_edition_date"`
	Status             string     `json:"status"`
	ResultItemKey      string     `json:"result_item_key,omitempty"`
	ResultGenerationID string     `json:"result_generation_id,omitempty"`
	AttemptNumber      int        `json:"attempt_number"`
	LastError          string     `json:"last_error,omitempty"`
	PullCount          int        `json:"pull_count"`
	LastPulledAt       *time.Time `json:"last_pulled_at"`
	CreatedAt          time.Time  `json:"created_at"`
	StartedAt          *time.Time `json:"started_at"`
	CompletedAt        *time.Time `json:"completed_at"`
	ResultItem         *Item      `json:"result_item,omitempty"`
}

type FollowUpDetail struct {
	FollowUp FollowUpSummary `json:"follow_up"`
	Runs     []FollowRun     `json:"runs"`
}

type FollowUpStats struct {
	Total            int `json:"total"`
	ContinuousActive int `json:"continuous_active"`
	OncePending      int `json:"once_pending"`
	TodayUpdates     int `json:"today_updates"`
	FailedOnce       int `json:"failed_once"`
}

type FollowUpList struct {
	Items []FollowUpSummary `json:"items"`
	Stats FollowUpStats     `json:"stats"`
}
