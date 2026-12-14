// Package api implements the documented Bugcrowd Hacker API 1.0.0 surface used
// by bc-export: authentication, throttling, retries, pagination, and the
// engagement resources (engagement, scope, brief, brief versions, announcements).
package api

// Pagination is the pagination block returned by every documented list endpoint.
type Pagination struct {
	Offset     int  `json:"offset"`
	Limit      *int `json:"limit"`
	TotalCount int  `json:"total_count"`
	HasMore    bool `json:"has_more"`
}

// Page is the documented list envelope: {"data": [...], "pagination": {...}}.
type Page[T any] struct {
	Data       []T        `json:"data"`
	Pagination Pagination `json:"pagination"`
}

// itemEnvelope is the documented single-resource envelope: {"data": {...}}.
type itemEnvelope[T any] struct {
	Data T `json:"data"`
}

// Links holds the absolute resource URLs an engagement advertises.
type Links struct {
	Self          string `json:"self"`
	Scope         string `json:"scope"`
	Announcements string `json:"announcements"`
	Brief         string `json:"brief"`
	BriefVersions string `json:"brief_versions"`
}

// EngagementAttributes mirrors the documented Engagement attributes.
type EngagementAttributes struct {
	Code               string  `json:"code"`
	State              string  `json:"state"`
	CancellationReason *string `json:"cancellation_reason"`
	PausedReason       *string `json:"paused_reason"`
	Name               *string `json:"name"`
	EngagementType     *string `json:"engagement_type"`
	Tagline            *string `json:"tagline"`
	SafeHarborStatus   *string `json:"safe_harbor_status"`
	Industry           *string `json:"industry"`
	IsDemo             bool    `json:"is_demo"`
	StartsAt           *string `json:"starts_at"`
	EndsAt             *string `json:"ends_at"`
	ArchivedAt         *string `json:"archived_at"`
	CreatedAt          string  `json:"created_at"`
	UpdatedAt          string  `json:"updated_at"`
}

// Engagement is a single engagement resource.
type Engagement struct {
	ID         string               `json:"id"`
	Type       string               `json:"type"`
	Attributes EngagementAttributes `json:"attributes"`
	Links      Links                `json:"links"`
}

// DisplayName returns the engagement name, falling back to its code then its ID.
func (e Engagement) DisplayName() string {
	if e.Attributes.Name != nil && *e.Attributes.Name != "" {
		return *e.Attributes.Name
	}
	if e.Attributes.Code != "" {
		return e.Attributes.Code
	}
	return e.ID
}

// RewardBounds is a minimum/maximum reward pair in cents.
type RewardBounds struct {
	MinCents *int64 `json:"min_cents"`
	MaxCents *int64 `json:"max_cents"`
}

// RewardRange is the per-priority reward table, optionally with a program maximum.
type RewardRange struct {
	P1              RewardBounds `json:"p1"`
	P2              RewardBounds `json:"p2"`
	P3              RewardBounds `json:"p3"`
	P4              RewardBounds `json:"p4"`
	P5              RewardBounds `json:"p5"`
	ProgramMaxCents *int64       `json:"program_max_cents"`
}

// ScopeTarget is one in-scope target.
type ScopeTarget struct {
	ID                     string       `json:"id"`
	Type                   string       `json:"type"`
	Value                  *string      `json:"value"`
	Description            *string      `json:"description"`
	TargetGroupName        *string      `json:"target_group_name"`
	TargetGroupDescription *string      `json:"target_group_description"`
	Categories             []string     `json:"categories"`
	RewardRange            *RewardRange `json:"reward_range"`
}

// OutOfScopeTarget is one out-of-scope entry.
type OutOfScopeTarget struct {
	Type   string  `json:"type"`
	Value  *string `json:"value"`
	Reason *string `json:"reason"`
}

// VRTRef is a VRT category id pinned to a VRT version.
type VRTRef struct {
	ID      string `json:"id"`
	Version string `json:"version"`
}

// NamedRef is an id/name pair used for vrt_exclusions targets and target groups.
type NamedRef struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// VRTExclusion is one VRT scope rule.
type VRTExclusion struct {
	ID            string     `json:"id"`
	VRTIDs        []VRTRef   `json:"vrt_ids"`
	ExclusionType string     `json:"exclusion_type"`
	AllTargets    bool       `json:"all_targets"`
	Targets       []NamedRef `json:"targets"`
	TargetGroups  []NamedRef `json:"target_groups"`
	Notes         *string    `json:"notes"`
}

// Scope is the published engagement scope.
type Scope struct {
	EngagementID  string             `json:"engagement_id"`
	VRTVersion    string             `json:"vrt_version"`
	LastUpdatedAt *string            `json:"last_updated_at"`
	InScope       []ScopeTarget      `json:"in_scope"`
	OutOfScope    []OutOfScopeTarget `json:"out_of_scope"`
	VRTExclusions []VRTExclusion     `json:"vrt_exclusions"`
}

// Resource is a brief attachment described by the API. The Hacker API documents
// no download endpoint for these files, so only this metadata is retrievable.
type Resource struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Description *string `json:"description"`
	FileType    *string `json:"file_type"`
	SizeBytes   *int64  `json:"size_bytes"`
}

// Disclosure mirrors the documented disclosure block.
type Disclosure struct {
	CoordinatedDisclosure  bool `json:"coordinated_disclosure"`
	DisplayDisclosureTerms bool `json:"display_disclosure_terms"`
}

// Brief is one published brief version.
type Brief struct {
	EngagementID          string       `json:"engagement_id"`
	VersionID             string       `json:"version_id"`
	PublishedAt           *string      `json:"published_at"`
	Name                  string       `json:"name"`
	Tagline               *string      `json:"tagline"`
	Industry              *string      `json:"industry"`
	SafeHarborStatus      *string      `json:"safe_harbor_status"`
	CollaborationEnabled  bool         `json:"collaboration_enabled"`
	Description           *string      `json:"description"`
	TargetsOverview       *string      `json:"targets_overview"`
	AdditionalInformation *string      `json:"additional_information"`
	Resources             []Resource   `json:"resources"`
	Disclosure            Disclosure   `json:"disclosure"`
	RewardRange           *RewardRange `json:"reward_range"`
}

// BriefVersion is one entry of the brief version list.
type BriefVersion struct {
	ID             string   `json:"id"`
	PublishedAt    *string  `json:"published_at"`
	PublishedLabel *string  `json:"published_label"`
	Tags           []string `json:"tags"`
	Latest         bool     `json:"latest"`
}
