package feature_test

import (
	"testing"

	"app/tests"
)

func TestTheDashboardPageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/dashboard").AssertOK().AssertInertia("Dashboard")
}
