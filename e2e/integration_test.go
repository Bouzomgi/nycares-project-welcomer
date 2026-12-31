//go:build e2e

package e2e

import (
	"os"
	"testing"

	"github.com/cucumber/godog"
)

const (
	testProjectName  = "Test Project"
	testProjectId    = "a1Bxx0000001XYZAAA"
	failingProjectId = "a1Bxx0000001XYZBBB"
)

func TestFeatures(t *testing.T) {
	suite := godog.TestSuite{
		ScenarioInitializer: InitializeScenario,
		Options: &godog.Options{
			Format:   "pretty",
			Paths:    []string{"features"},
			TestingT: t,
		},
	}

	if suite.Run() != 0 {
		t.Fatal("non-zero status returned, failed to run feature tests")
	}
}

func TestMain(m *testing.M) {
	os.Exit(m.Run())
}
