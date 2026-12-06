package feature_test

import (
	"context"
	"encoding/json"
	"testing"

	health "github.com/spatie/laravel-health-go"

	"app/tests"
)

func TestHealthEndpointRequiresTheTokenAndRunsChecks(t *testing.T) {
	client := tests.New(t)
	client.GetJSON("/health").AssertForbidden()

	response := client.WithHeader("X-Secret-Token", "test-health-token").GetJSON("/health").AssertOK()
	var body struct {
		Healthy bool `json:"healthy"`
	}
	if err := json.Unmarshal([]byte(response.Body), &body); err != nil {
		t.Fatalf("decode health: %v (%s)", err, response.Body)
	}
	if !body.Healthy {
		t.Fatalf("health = %s", response.Body)
	}

	if err := health.From(client.Context()).Fake("Database", health.CheckFunc(func(context.Context) (health.Result, error) {
		return health.Result{Status: health.Failed}, nil
	})); err != nil {
		t.Fatalf("fake database check: %v", err)
	}
	client.WithHeader("X-Secret-Token", "test-health-token").GetJSON("/health").AssertStatus(503)
}
