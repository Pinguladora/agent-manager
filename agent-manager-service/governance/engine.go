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
// the results into a readiness report. It records the framework version and the
// evidence snapshot time, so a score is reproducible and tied to what produced it.
//
// The status is Ready when all controls pass, NotReady when a required control
// fails, Incomplete when a required control is unmeasured and none fail, and Gaps
// when only recommended controls fall short. A required failure outranks a
// required unmeasured, which outranks a recommended shortfall. An unmeasured
// control never counts as a pass, so readiness is not manufactured from an absent
// signal.
func Evaluate(fw Framework, facts AgentFacts) ReadinessReport {
	report := ReadinessReport{
		FrameworkID:      fw.ID,
		FrameworkName:    fw.Name,
		FrameworkVersion: fw.Version,
		AgentName:        facts.AgentName,
		ProjectName:      facts.ProjectName,
		EnvironmentName:  facts.EnvironmentName,
		EvidenceAsOf:     facts.AsOf,
		ConfigDigest:     facts.ConfigDigest,
		Total:            len(fw.Controls),
		Controls:         make([]ControlReport, 0, len(fw.Controls)),
	}

	requiredFailed := false
	requiredUnmeasured := false
	recommendedShort := false

	for _, c := range fw.Controls {
		outcome := c.Check(facts)
		report.Controls = append(report.Controls, ControlReport{
			ControlID:   c.ID,
			Description: c.Description,
			Requirement: c.Requirement,
			Result:      outcome.Result,
			Detail:      outcome.Detail,
		})

		switch outcome.Result {
		case Pass:
			report.Passed++
		case Fail:
			report.Failed++
			if c.Requirement == Required {
				requiredFailed = true
			} else {
				recommendedShort = true
			}
		case Unmeasured:
			report.Undecided++
			if c.Requirement == Required {
				requiredUnmeasured = true
			} else {
				recommendedShort = true
			}
		}
	}

	report.Status = rollUp(requiredFailed, requiredUnmeasured, recommendedShort)
	return report
}

// rollUp turns the per-requirement tallies into a status. A required failure
// outranks a required unmeasured, which outranks a recommended shortfall.
func rollUp(requiredFailed, requiredUnmeasured, recommendedShort bool) Status {
	switch {
	case requiredFailed:
		return NotReady
	case requiredUnmeasured:
		return Incomplete
	case recommendedShort:
		return Gaps
	default:
		return Ready
	}
}

// Transition describes a change in readiness between two runs for the same agent
// and framework. It is the payload a governance.readiness.changed event carries,
// so it covers an improvement and a regression alike: Regressed marks a drop to a
// less ready status, Severity grades where it landed, and Flipped names the
// controls behind the move, which a caller can turn into the event's cause.
//
// FrameworkChanged is set when the two runs scored against different framework
// versions. A status that moves because the framework was revised is a goalpost
// change, not an agent change, so a consumer can keep a silent "improvement" from
// reading as real progress.
type Transition struct {
	From             Status
	To               Status
	StatusChanged    bool
	Regressed        bool
	FrameworkChanged bool
	Severity         Severity
	Flipped          []string // control ids whose result changed
}

// Changed reports whether readiness moved between two reports, for the same agent
// and framework. It returns a transition when the rolled-up status flips or when a
// control changes result underneath an unchanged status. StatusChanged tells the
// two apart, so a consumer can subscribe to status flips alone or to every change.
func Changed(previous, current ReadinessReport) (Transition, bool) {
	flipped := flippedControls(previous, current)
	statusChanged := previous.Status != current.Status
	if !statusChanged && len(flipped) == 0 {
		return Transition{}, false
	}
	return Transition{
		From:             previous.Status,
		To:               current.Status,
		StatusChanged:    statusChanged,
		Regressed:        current.Status.rank() < previous.Status.rank(),
		FrameworkChanged: previous.FrameworkVersion != current.FrameworkVersion,
		Severity:         severityOf(current.Status),
		Flipped:          flipped,
	}, true
}

// flippedControls lists the controls whose result differs between two runs.
func flippedControls(previous, current ReadinessReport) []string {
	was := make(map[string]Result, len(previous.Controls))
	for _, c := range previous.Controls {
		was[c.ControlID] = c.Result
	}
	var flipped []string
	for _, c := range current.Controls {
		if prev, seen := was[c.ControlID]; seen && prev != c.Result {
			flipped = append(flipped, c.ControlID)
		}
	}
	return flipped
}
