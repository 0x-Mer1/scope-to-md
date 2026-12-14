package web

// ChangelogList is GET /engagements/{code}/changelog.json.
type ChangelogList struct {
	Changelogs []ChangelogRef `json:"changelogs"`
}

// ChangelogRef is one published brief version in the public changelog list.
type ChangelogRef struct {
	ID             string `json:"id"`
	ChangelogState string `json:"changelogState"`
}

// Changelog is GET /engagements/{code}/changelog/{version}.json.
type Changelog struct {
	Data             Data   `json:"data"`
	StatusLabel      string `json:"statusLabel"`
	LastTransitionAt string `json:"lastTransitionAt"`
}

// Data holds the parts of a changelog this tool reads.
type Data struct {
	Scope []ScopeGroup `json:"scope"`
}

// ScopeGroup is one target group with its targets.
type ScopeGroup struct {
	Targets []Target `json:"targets"`
}

// Target carries the URI the public page shows under each target name.
type Target struct {
	ID  string `json:"id"`
	URI string `json:"uri"`
}

// Statistics is GET /engagements/{code}/statistics.
type Statistics struct {
	RewardedVulnerabilities int    `json:"rewardedVulnerabilities"`
	AveragePayout           string `json:"averagePayout"`
	ValidationWithin        string `json:"validationWithin"`
}
