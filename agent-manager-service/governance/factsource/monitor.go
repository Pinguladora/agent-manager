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
	"time"

	"github.com/google/uuid"

	"github.com/wso2/agent-manager/agent-manager-service/governance"
	"github.com/wso2/agent-manager/agent-manager-service/models"
)

// DefaultLookback is how recent a monitor run must be to count as a current
// result when the caller has no monitor interval of its own to use.
const DefaultLookback = 24 * time.Hour

// monitorReader is the slice of repositories.MonitorRepository this adapter uses.
// The real repository satisfies it structurally, so a wiring step passes it
// directly. It is declared here rather than imported so the adapter and its unit
// tests stay free of the config package, whose init exits when DB env is unset.
type monitorReader interface {
	ListMonitorsByAgent(ouID, projectName, agentName string) ([]models.Monitor, error)
	GetLatestMonitorRuns(monitorIDs []uuid.UUID) (map[uuid.UUID]models.MonitorRun, error)
}

// MonitorFacts gathers an agent's evaluation monitors and their latest runs into
// governance.MonitorFact values for AgentFacts.Monitors. A monitor has a recent
// result when its latest run reached a terminal state within lookback of now, and
// it passes when that run succeeded. A richer notion of passing (scores within
// their thresholds, read from monitor alerts) is a later refinement.
func MonitorFacts(r monitorReader, ouID, projectName, agentName string, now time.Time, lookback time.Duration) ([]governance.MonitorFact, error) {
	monitors, err := r.ListMonitorsByAgent(ouID, projectName, agentName)
	if err != nil {
		return nil, err
	}
	if len(monitors) == 0 {
		return nil, nil
	}

	ids := make([]uuid.UUID, 0, len(monitors))
	for _, m := range monitors {
		ids = append(ids, m.ID)
	}
	latest, err := r.GetLatestMonitorRuns(ids)
	if err != nil {
		return nil, err
	}

	facts := make([]governance.MonitorFact, 0, len(monitors))
	for _, m := range monitors {
		run, ok := latest[m.ID]
		facts = append(facts, governance.MonitorFact{
			Name:            m.Name,
			HasRecentResult: ok && isTerminal(run.Status) && recent(run, now, lookback),
			Passing:         ok && run.Status == models.RunStatusSuccess,
		})
	}
	return facts, nil
}

// isTerminal reports whether a run has finished, successfully or not.
func isTerminal(status string) bool {
	return status == models.RunStatusSuccess || status == models.RunStatusFailed
}

// recent reports whether a run finished within lookback of now. It uses the
// completion time when set and falls back to the creation time.
func recent(run models.MonitorRun, now time.Time, lookback time.Duration) bool {
	finished := run.CreatedAt
	if run.CompletedAt != nil {
		finished = *run.CompletedAt
	}
	return !finished.Before(now.Add(-lookback))
}
