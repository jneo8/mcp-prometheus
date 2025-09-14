package prometheus

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

type Adapter struct {
	baseURL    string
	httpClient *http.Client
}

func NewAdapter(baseURL string, timeoutSeconds int) (*Adapter, error) {
	if baseURL == "" {
		return nil, fmt.Errorf("prometheus URL cannot be empty")
	}

	client := &http.Client{
		Timeout: time.Duration(timeoutSeconds) * time.Second,
	}

	return &Adapter{
		baseURL:    baseURL,
		httpClient: client,
	}, nil
}

func (a *Adapter) GetRules(params RulesParams) (*RulesResponse, error) {
	reqURL, err := url.Parse(a.baseURL + "/api/v1/rules")
	if err != nil {
		return nil, fmt.Errorf("failed to parse URL: %w", err)
	}

	query := reqURL.Query()
	if params.Type != "" {
		query.Set("type", params.Type)
	}
	for _, group := range params.RuleGroups {
		query.Add("rule_group[]", group)
	}
	for _, name := range params.RuleNames {
		query.Add("rule_name[]", name)
	}
	for _, file := range params.Files {
		query.Add("file[]", file)
	}
	reqURL.RawQuery = query.Encode()

	resp, err := a.httpClient.Get(reqURL.String())
	if err != nil {
		return nil, fmt.Errorf("failed to make request to Prometheus: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("prometheus API returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	var result RulesResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return &result, nil
}

func (a *Adapter) GetAlertRules(params GetAlertRulesParams) (interface{}, error) {
	promParams := RulesParams{
		Type: "alert",
	}

	if params.RuleGroup != "" {
		promParams.RuleGroups = []string{params.RuleGroup}
	}
	if params.RuleName != "" {
		promParams.RuleNames = []string{params.RuleName}
	}

	rules, err := a.GetRules(promParams)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch alert rules: %w", err)
	}

	if params.State != "" {
		rules = filterByState(rules, params.State)
	}

	switch params.Format {
	case "table":
		return formatAsTable(rules), nil
	case "summary":
		return formatAsSummary(rules), nil
	default:
		return rules, nil
	}
}

func filterByState(rules *RulesResponse, state string) *RulesResponse {
	filtered := &RulesResponse{
		Status: rules.Status,
		Data: RulesData{
			Groups: make([]RuleGroup, 0),
		},
	}

	for _, group := range rules.Data.Groups {
		filteredRules := make([]Rule, 0)
		for _, rule := range group.Rules {
			if rule.State == state {
				filteredRules = append(filteredRules, rule)
			}
		}
		if len(filteredRules) > 0 {
			filteredGroup := group
			filteredGroup.Rules = filteredRules
			filtered.Data.Groups = append(filtered.Data.Groups, filteredGroup)
		}
	}

	return filtered
}

func formatAsTable(rules *RulesResponse) interface{} {
	type TableRow struct {
		Group       string `json:"group"`
		Name        string `json:"name"`
		State       string `json:"state"`
		Severity    string `json:"severity"`
		Description string `json:"description"`
	}

	var rows []TableRow
	for _, group := range rules.Data.Groups {
		for _, rule := range group.Rules {
			severity := rule.Labels["severity"]
			description := rule.Annotations["description"]

			rows = append(rows, TableRow{
				Group:       group.Name,
				Name:        rule.Name,
				State:       rule.State,
				Severity:    severity,
				Description: description,
			})
		}
	}

	return map[string]interface{}{
		"format": "table",
		"rows":   rows,
	}
}

func formatAsSummary(rules *RulesResponse) interface{} {
	totalRules := 0
	stateCount := make(map[string]int)
	severityCount := make(map[string]int)

	for _, group := range rules.Data.Groups {
		for _, rule := range group.Rules {
			totalRules++
			if rule.State != "" {
				stateCount[rule.State]++
			}
			if severity, ok := rule.Labels["severity"]; ok {
				severityCount[severity]++
			}
		}
	}

	return map[string]interface{}{
		"format":             "summary",
		"total_rules":        totalRules,
		"total_groups":       len(rules.Data.Groups),
		"state_breakdown":    stateCount,
		"severity_breakdown": severityCount,
	}
}