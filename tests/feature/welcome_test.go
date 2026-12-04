package feature_test

import (
	"testing"

	"app/tests"
)

func TestTheRootRedirectsToTheDashboard(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertRedirect("/dashboard")
}
