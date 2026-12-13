package ynab

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
)

// ListPlans returns the user's plans (GET /plans).
func (c *Client) ListPlans(ctx context.Context) ([]PlanSummary, error) {
	var out struct {
		Plans []PlanSummary `json:"plans"`
	}
	if err := c.do(ctx, http.MethodGet, "/plans", nil, &out); err != nil {
		return nil, err
	}
	return out.Plans, nil
}

// GetPlan returns the plan export (GET /plans/{id}) and the server knowledge
// it reflects. With since nil it is a full load; otherwise it is a delta of
// changes after that server knowledge.
func (c *Client) GetPlan(ctx context.Context, planID string, since *int64) (PlanDetail, int64, error) {
	path := "/plans/" + url.PathEscape(planID)
	if since != nil {
		path += "?" + url.Values{
			"last_knowledge_of_server": {strconv.FormatInt(*since, 10)},
		}.Encode()
	}
	var out struct {
		Plan            PlanDetail `json:"plan"`
		ServerKnowledge int64      `json:"server_knowledge"`
	}
	if err := c.do(ctx, http.MethodGet, path, nil, &out); err != nil {
		return PlanDetail{}, 0, err
	}
	return out.Plan, out.ServerKnowledge, nil
}
