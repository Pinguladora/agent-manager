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

package governance

// Evaluate runs every control of a framework against an agent's facts and rolls
// the results into a readiness report.
//
// The status is: Ready when all controls pass, NotReady when any required
// control fails, and Gaps when only recommended controls fail. A required
// failure always outranks a recommended one.
func Evaluate(fw Framework, facts AgentFacts) ReadinessReport {
	report := ReadinessReport{
		FrameworkID:   fw.ID,
		FrameworkName: fw.Name,
		AgentName:     facts.AgentName,
		ProjectName:   facts.ProjectName,
		Total:         len(fw.Controls),
		Controls:      make([]ControlReport, 0, len(fw.Controls)),
	}

	requiredFailed := false
	recommendedFailed := false

	for _, c := range fw.Controls {
		outcome := c.Check(facts)
		report.Controls = append(report.Controls, ControlReport{
			ControlID:   c.ID,
			Description: c.Description,
			Requirement: c.Requirement,
			Pass:        outcome.Pass,
			Detail:      outcome.Detail,
		})
		if outcome.Pass {
			report.Passed++
			continue
		}
		if c.Requirement == Required {
			requiredFailed = true
		} else {
			recommendedFailed = true
		}
	}

	switch {
	case requiredFailed:
		report.Status = NotReady
	case recommendedFailed:
		report.Status = Gaps
	default:
		report.Status = Ready
	}
	return report
}

// Transition describes a change in readiness between two runs for the same agent
// and framework. It is the payload a governance.readiness.changed event carries,
// so it covers an improvement and a regression alike: Regressed marks the drop
// from a more ready status (the compliant to non-compliant case), and Severity
// grades where it landed. Flipped names the controls behind the move, which a
// caller can turn into the event's cause.
type Transition struct {
	From      Status
	To        Status
	Regressed bool     // true when readiness dropped to a less ready status
	Severity  Severity // grades the destination status for routing the event
	Flipped   []string // control ids whose pass or fail changed
}

// Changed reports whether the status moved between two reports. The reports are
// expected to be for the same agent and framework.
func Changed(previous, current ReadinessReport) (Transition, bool) {
	if previous.Status == current.Status {
		return Transition{}, false
	}
	return Transition{
		From:      previous.Status,
		To:        current.Status,
		Regressed: current.Status.rank() < previous.Status.rank(),
		Severity:  severityOf(current.Status),
		Flipped:   flippedControls(previous, current),
	}, true
}

// flippedControls lists the controls whose pass state differs between two runs.
func flippedControls(previous, current ReadinessReport) []string {
	was := make(map[string]bool, len(previous.Controls))
	for _, c := range previous.Controls {
		was[c.ControlID] = c.Pass
	}
	var flipped []string
	for _, c := range current.Controls {
		if prev, seen := was[c.ControlID]; seen && prev != c.Pass {
			flipped = append(flipped, c.ControlID)
		}
	}
	return flipped
}
