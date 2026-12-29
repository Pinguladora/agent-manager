// Copyright (c) 2026, WSO2 LLC. (https://www.wso2.com).
//
// WSO2 LLC. licenses this file to you under the Apache License,
// Version 2.0 (the "License"); you may not use this file except
// in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing,
// software distributed under the License is distributed on an
// "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY
// KIND, either express or implied.  See the License for the
// specific language governing permissions and limitations
// under the License.

package factsource

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/wso2/agent-manager/agent-manager-service/governance"
	"github.com/wso2/agent-manager/agent-manager-service/models"
)

// fakeMonitors is a hand-rolled monitorReader, so the adapter can be tested
// without a database. The real repositories.MonitorRepository satisfies the same
// interface (see the note on monitorReader), but importing it here would pull in
// the config package, whose init exits the test binary when DB env vars are unset.
type fakeMonitors struct {
	monitors []models.Monitor
	runs     map[uuid.UUID]models.MonitorRun
	listErr  error
	runsErr  error
	gotEnv   *string // records the environment the adapter queried, when set
}

func (f fakeMonitors) ListMonitorsByAgentEnvironment(_, _, _, environmentName string) ([]models.Monitor, error) {
	if f.gotEnv != nil {
		*f.gotEnv = environmentName
	}
	return f.monitors, f.listErr
}

func (f fakeMonitors) GetLatestMonitorRuns(_ []uuid.UUID) (map[uuid.UUID]models.MonitorRun, error) {
	return f.runs, f.runsErr
}

func TestMonitorFacts_MapsLatestRun(t *testing.T) {
	now := time.Now()
	quality := uuid.New()
	safety := uuid.New()
	stale := uuid.New()
	recentRun := now.Add(-time.Hour)
	oldRun := now.Add(-48 * time.Hour)

	src := fakeMonitors{
		monitors: []models.Monitor{
			{ID: quality, Name: "quality"},
			{ID: safety, Name: "safety"},
			{ID: stale, Name: "stale"},
		},
		runs: map[uuid.UUID]models.MonitorRun{
			quality: {Status: models.RunStatusSuccess, CompletedAt: &recentRun},
			safety:  {Status: models.RunStatusFailed, CompletedAt: &recentRun},
			stale:   {Status: models.RunStatusSuccess, CompletedAt: &oldRun},
		},
	}

	facts, err := MonitorFacts(src, "ou", "proj", "agent", "production", now, DefaultLookback)
	if err != nil {
		t.Fatalf("MonitorFacts returned error: %v", err)
	}
	if len(facts) != 3 {
		t.Fatalf("facts = %d, want 3", len(facts))
	}

	byName := make(map[string]governance.MonitorFact, len(facts))
	for _, f := range facts {
		byName[f.Name] = f
	}

	if f := byName["quality"]; !f.HasRecentResult || !f.Passing {
		t.Fatalf("quality = %+v, want recent and passing", f)
	}
	if f := byName["safety"]; !f.HasRecentResult || f.Passing {
		t.Fatalf("safety = %+v, want recent and not passing", f)
	}
	if f := byName["stale"]; f.HasRecentResult {
		t.Fatalf("stale = %+v, want no recent result", f)
	}
}

func TestMonitorFacts_ScopesToEnvironment(t *testing.T) {
	var queried string
	src := fakeMonitors{gotEnv: &queried}

	if _, err := MonitorFacts(src, "ou", "proj", "agent", "staging", time.Now(), DefaultLookback); err != nil {
		t.Fatalf("MonitorFacts returned error: %v", err)
	}

	// The adapter must query one environment, so a monitor in another environment
	// cannot be credited to this deployment.
	if queried != "staging" {
		t.Fatalf("queried environment = %q, want staging", queried)
	}
}

func TestMonitorFacts_FeedsActiveMonitorCheck(t *testing.T) {
	now := time.Now()
	id := uuid.New()
	ran := now.Add(-time.Minute)

	src := fakeMonitors{
		monitors: []models.Monitor{{ID: id, Name: "quality"}},
		runs: map[uuid.UUID]models.MonitorRun{
			id: {Status: models.RunStatusSuccess, CompletedAt: &ran},
		},
	}

	facts, err := MonitorFacts(src, "ou", "proj", "agent", "production", now, DefaultLookback)
	if err != nil {
		t.Fatalf("MonitorFacts returned error: %v", err)
	}

	report := governance.Evaluate(governance.EUAIActStarter(), governance.AgentFacts{
		AgentName:           "agent",
		ProjectName:         "proj",
		EnvironmentName:     "production",
		AuditLoggingEnabled: true,
		AIDisclosure:        governance.Verified,
		Guardrails:          []string{"prompt-guard"},
		Monitors:            facts,
	})

	if report.Status != governance.Ready {
		t.Fatalf("status = %q, want ready once the sourced monitor satisfies the active-monitor control", report.Status)
	}
}

func TestMonitorFacts_NoMonitors(t *testing.T) {
	facts, err := MonitorFacts(fakeMonitors{}, "ou", "proj", "agent", "production", time.Now(), DefaultLookback)
	if err != nil {
		t.Fatalf("MonitorFacts returned error: %v", err)
	}
	if facts != nil {
		t.Fatalf("facts = %v, want nil when the agent has no monitors", facts)
	}
}

func TestMonitorFacts_ListError(t *testing.T) {
	_, err := MonitorFacts(fakeMonitors{listErr: errors.New("db unavailable")}, "ou", "proj", "agent", "production", time.Now(), DefaultLookback)
	if err == nil {
		t.Fatal("MonitorFacts returned nil error, want the repository error surfaced")
	}
}
