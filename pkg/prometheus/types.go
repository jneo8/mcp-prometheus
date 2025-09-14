package prometheus

import "time"

type RulesParams struct {
	Type       string   `json:"type,omitempty"`
	RuleGroups []string `json:"rule_groups,omitempty"`
	RuleNames  []string `json:"rule_names,omitempty"`
	Files      []string `json:"files,omitempty"`
}

type RulesResponse struct {
	Status string    `json:"status"`
	Data   RulesData `json:"data"`
}

type RulesData struct {
	Groups []RuleGroup `json:"groups"`
}

type RuleGroup struct {
	Name     string `json:"name"`
	File     string `json:"file"`
	Rules    []Rule `json:"rules"`
	Interval int    `json:"interval"`
}

type Rule struct {
	Name        string            `json:"name"`
	Query       string            `json:"query"`
	Duration    interface{}       `json:"duration,omitempty"`
	Labels      map[string]string `json:"labels,omitempty"`
	Annotations map[string]string `json:"annotations,omitempty"`
	State       string            `json:"state,omitempty"`
	ActiveAt    *time.Time        `json:"activeAt,omitempty"`
	Value       string            `json:"value,omitempty"`
	Type        string            `json:"type"`
}

type GetAlertRulesParams struct {
	RuleGroup string `json:"rule_group,omitempty"`
	RuleName  string `json:"rule_name,omitempty"`
	State     string `json:"state,omitempty"`
	Format    string `json:"format,omitempty"`
}