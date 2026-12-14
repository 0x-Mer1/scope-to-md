// Package web reads the public engagement page data that the Hacker API does
// not expose, such as each target's URI and the program statistics.
package web

// ChangelogList is GET /engagements/{code}/changelog.json.
type ChangelogList struct {
	Changelogs []ChangelogRef `json:"changelogs"`
}

// ChangelogRef is one published brief version in the public changelog list.
type ChangelogRef struct {
	ID             string `json:"id"`
	PublishedAt    string `json:"publishedAt"`
	Tags           string `json:"tags"`
	ChangelogState string `json:"changelogState"`
	PublishedBy    string `json:"publishedBy"`
}

// Changelog is GET /engagements/{code}/changelog/{version}.json.
type Changelog struct {
	ID               string `json:"id"`
	Data             Data   `json:"data"`
	StatusLabel      string `json:"statusLabel"`
	LastTransitionAt string `json:"lastTransitionAt"`
	Announcements    int    `json:"announcementsCount"`
}

// Data holds the parts of a changelog this tool reads.
type Data struct {
	Brief      Brief        `json:"brief"`
	Scope      []ScopeGroup `json:"scope"`
	Engagement Engagement   `json:"engagement"`
}

type Brief struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	Tagline         string `json:"tagline"`
	Description     string `json:"description"`
	TargetsOverview string `json:"targetsOverview"`
}

type Engagement struct {
	ID       string  `json:"id"`
	Code     string  `json:"code"`
	State    string  `json:"state"`
	StartsAt *string `json:"startsAt"`
	EndsAt   *string `json:"endsAt"`
}

// ScopeGroup is one target group with its targets.
type ScopeGroup struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description *string  `json:"description"`
	InScope     bool     `json:"inScope"`
	SortOrder   int      `json:"sortOrder"`
	Targets     []Target `json:"targets"`
}

// Target carries the URI the public page shows under each target name.
type Target struct {
	ID          string  `json:"id"`
	URI         string  `json:"uri"`
	Name        string  `json:"name"`
	Category    string  `json:"category"`
	IPAddress   string  `json:"ipAddress"`
	Description *string `json:"description"`
	Tags        []Tag   `json:"tags"`
	SortOrder   int     `json:"sortOrder"`
}

type Tag struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Statistics is GET /engagements/{code}/statistics.
type Statistics struct {
	RewardedVulnerabilities int    `json:"rewardedVulnerabilities"`
	AveragePayout           string `json:"averagePayout"`
	ValidationWithin        string `json:"validationWithin"`
}
