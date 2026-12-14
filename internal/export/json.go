package export

import (
	"encoding/json"

	"scope-to-md/internal/api"
	"scope-to-md/internal/program"
)

// RawDocument is the single optional JSON file written by --raw-json. It keeps
// the API's own shapes so nothing is lost in rendering.
type RawDocument struct {
	ExportedAt    string             `json:"exported_at"`
	APIBase       string             `json:"api_base"`
	Engagement    api.Engagement     `json:"engagement"`
	Scope         *api.Scope         `json:"scope,omitempty"`
	CurrentBrief  *api.Brief         `json:"current_brief,omitempty"`
	BriefVersions []api.BriefVersion `json:"brief_versions"`
	// BriefBodies maps version ID to the full brief document.
	BriefBodies     map[string]api.Brief `json:"brief_bodies"`
	MissingVersions []string             `json:"missing_brief_versions,omitempty"`
	Notes           []string             `json:"notes,omitempty"`
}

// RawJSON renders the document as indented JSON.
func RawJSON(b *program.Bundle, apiBase string) ([]byte, error) {
	doc := RawDocument{
		ExportedAt:      b.FetchedAt,
		APIBase:         apiBase,
		Engagement:      b.Engagement,
		Scope:           b.Scope,
		CurrentBrief:    b.CurrentBrief,
		BriefVersions:   b.BriefVersions,
		BriefBodies:     b.Briefs,
		MissingVersions: b.MissingVersions,
		Notes:           b.Notes,
	}
	if doc.BriefVersions == nil {
		doc.BriefVersions = []api.BriefVersion{}
	}
	if doc.BriefBodies == nil {
		doc.BriefBodies = map[string]api.Brief{}
	}
	return json.MarshalIndent(doc, "", "  ")
}
