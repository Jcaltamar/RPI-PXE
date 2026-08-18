package domain

import (
	"sort"
	"strings"
	"time"
)

type Effect string

const (
	ReadFacts    Effect = "read-facts"
	ReportLegacy Effect = "report-legacy"
)

func (e Effect) Valid() bool { return e == ReadFacts || e == ReportLegacy }

type Plan struct {
	ID           string
	Effects      []Effect
	Rollback     string
	FactRevision string
	Findings     []string
	CreatedAt    time.Time
}

func (p Plan) Validate() error {
	if p.ID == "" || p.Rollback == "" || len(p.Effects) == 0 {
		return NewError("validation", "invalid plan")
	}
	for _, effect := range p.Effects {
		if !effect.Valid() {
			return NewError("validation", "invalid plan effect")
		}
	}
	return nil
}
func (p Plan) Canonical() ([]byte, string, error) {
	if err := p.Validate(); err != nil {
		return nil, "", err
	}
	effects := append([]Effect(nil), p.Effects...)
	findings := append([]string(nil), p.Findings...)
	sort.Slice(effects, func(i, j int) bool { return effects[i] < effects[j] })
	sort.Strings(findings)
	return canonical(struct {
		ID           string   `json:"id"`
		Effects      []Effect `json:"effects"`
		Rollback     string   `json:"rollback"`
		FactRevision string   `json:"fact_revision,omitempty"`
		Findings     []string `json:"findings,omitempty"`
	}{p.ID, effects, p.Rollback, p.FactRevision, findings})
}

func (p Plan) Summary() string {
	parts := make([]string, len(p.Effects))
	for i, e := range p.Effects {
		parts[i] = string(e)
	}
	return p.ID + ": " + strings.Join(parts, ",")
}
