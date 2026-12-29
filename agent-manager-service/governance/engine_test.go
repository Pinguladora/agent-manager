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

import (
	"testing"
	"time"
)

// passingFacts satisfies every control of the starter framework, each on verified
// or observed evidence.
func passingFacts() AgentFacts {
	return AgentFacts{
		AgentName:           "support-agent",
		ProjectName:         "billing",
		AsOf:                time.Unix(0, 0),
		AuditLoggingEnabled: true,
		AIDisclosure:        Verified,
		Guardrails:          []string{"prompt-guard"},
		Monitors:            []MonitorFact{{Name: "quality", HasRecentResult: true, Passing: true}},
	}
}

func TestEvaluate_ReadyWhenAllPass(t *testing.T) {
	report := Evaluate(EUAIActStarter(), passingFacts())

	if report.Status != Ready {
		t.Fatalf("status = %q, want %q", report.Status, Ready)
	}
	if report.Passed != report.Total || report.Failed != 0 || report.Undecided != 0 {
		t.Fatalf("counts = passed %d, failed %d, undecided %d of %d; want all passed",
			report.Passed, report.Failed, report.Undecided, report.Total)
	}
	if len(report.Missing()) != 0 {
		t.Fatalf("missing = %d, want 0", len(report.Missing()))
	}
}

func TestEvaluate_NotReadyWhenRequiredFails(t *testing.T) {
	facts := passingFacts()
	facts.AuditLoggingEnabled = false // record-keeping.audit-enabled is required and observed

	report := Evaluate(EUAIActStarter(), facts)

	if report.Status != NotReady {
		t.Fatalf("status = %q, want %q", report.Status, NotReady)
	}
	if report.Failed != 1 {
		t.Fatalf("failed = %d, want 1", report.Failed)
	}
}

func TestEvaluate_IncompleteWhenRequiredUnmeasured(t *testing.T) {
	facts := passingFacts()
	facts.AIDisclosure = SelfAttested // required, but self-attested leaves it unmeasured

	report := Evaluate(EUAIActStarter(), facts)

	if report.Status != Incomplete {
		t.Fatalf("status = %q, want %q (a self-attested required control is unmeasured, not a pass)", report.Status, Incomplete)
	}
	if report.Undecided != 1 || report.Failed != 0 {
		t.Fatalf("counts = failed %d, undecided %d; want 0 failed, 1 undecided", report.Failed, report.Undecided)
	}
}

func TestEvaluate_GapsWhenOnlyRecommendedFails(t *testing.T) {
	facts := passingFacts()
	facts.Guardrails = nil // risk.runtime-guardrail is recommended and observed as absent

	report := Evaluate(EUAIActStarter(), facts)

	if report.Status != Gaps {
		t.Fatalf("status = %q, want %q", report.Status, Gaps)
	}
}

func TestEvaluate_ConfigDriftLeavesMonitorUnmeasured(t *testing.T) {
	facts := passingFacts()
	facts.ConfigDigest = "cfg-2" // the deployment moved to a new config
	facts.Monitors = []MonitorFact{
		// a recent passing run, but it executed under the previous config
		{Name: "quality", HasRecentResult: true, Passing: true, ConfigDigest: "cfg-1"},
	}

	report := Evaluate(EUAIActStarter(), facts)

	// oversight.active-monitor is recommended, so a drifted monitor drops the agent
	// to Gaps rather than crediting the stale run.
	if report.Status != Gaps {
		t.Fatalf("status = %q, want %q", report.Status, Gaps)
	}
	if report.Undecided != 1 {
		t.Fatalf("undecided = %d, want 1 (the monitor control is unmeasured under config drift)", report.Undecided)
	}
}

func TestEvaluate_RecordsDeploymentIdentity(t *testing.T) {
	facts := passingFacts()
	facts.EnvironmentName = "production"
	facts.ConfigDigest = "cfg-9"
	// the run certifies the current config, so the agent stays Ready
	facts.Monitors = []MonitorFact{{Name: "quality", HasRecentResult: true, Passing: true, ConfigDigest: "cfg-9"}}

	report := Evaluate(EUAIActStarter(), facts)

	if report.EnvironmentName != "production" || report.ConfigDigest != "cfg-9" {
		t.Fatalf("report deployment = %q / %q, want production / cfg-9", report.EnvironmentName, report.ConfigDigest)
	}
	if report.Status != Ready {
		t.Fatalf("status = %q, want ready when the monitor certifies the current config", report.Status)
	}
}

func TestMissing_ReturnsRequiredFirst(t *testing.T) {
	facts := passingFacts()
	facts.AIDisclosure = NoEvidence // required, unmeasured
	facts.Guardrails = nil          // recommended, fails

	missing := Evaluate(EUAIActStarter(), facts).Missing()

	if len(missing) != 2 {
		t.Fatalf("missing = %d, want 2", len(missing))
	}
	if missing[0].Requirement != Required {
		t.Fatalf("first missing requirement = %q, want %q", missing[0].Requirement, Required)
	}
	if missing[0].ControlID != "transparency.ai-disclosure" {
		t.Fatalf("first missing = %q, want transparency.ai-disclosure", missing[0].ControlID)
	}
}

func TestChanged_DetectsRegressionWithFlippedControl(t *testing.T) {
	before := Evaluate(EUAIActStarter(), passingFacts())

	regressed := passingFacts()
	regressed.AuditLoggingEnabled = false // e.g. a later update turned it off
	after := Evaluate(EUAIActStarter(), regressed)

	transition, ok := Changed(before, after)
	if !ok {
		t.Fatal("Changed returned false, want a transition")
	}
	if transition.From != Ready || transition.To != NotReady {
		t.Fatalf("transition = %q -> %q, want ready -> not_ready", transition.From, transition.To)
	}
	if len(transition.Flipped) != 1 || transition.Flipped[0] != "record-keeping.audit-enabled" {
		t.Fatalf("flipped = %v, want [record-keeping.audit-enabled]", transition.Flipped)
	}
	if !transition.Regressed {
		t.Fatal("transition.Regressed = false, want true for a drop to not_ready")
	}
	if transition.FrameworkChanged {
		t.Fatal("transition.FrameworkChanged = true, want false when the framework version held")
	}
	if transition.Severity != SeverityCritical {
		t.Fatalf("transition.Severity = %q, want %q", transition.Severity, SeverityCritical)
	}
}

func TestChanged_ImprovementIsNotRegression(t *testing.T) {
	broken := passingFacts()
	broken.AuditLoggingEnabled = false // required fails, so the agent starts NotReady
	before := Evaluate(EUAIActStarter(), broken)

	after := Evaluate(EUAIActStarter(), passingFacts())

	transition, ok := Changed(before, after)
	if !ok {
		t.Fatal("Changed returned false, want a transition")
	}
	if transition.From != NotReady || transition.To != Ready {
		t.Fatalf("transition = %q -> %q, want not_ready -> ready", transition.From, transition.To)
	}
	if transition.Regressed {
		t.Fatal("transition.Regressed = true, want false for a recovery to ready")
	}
	if transition.Severity != SeverityInfo {
		t.Fatalf("transition.Severity = %q, want %q", transition.Severity, SeverityInfo)
	}
}

func TestChanged_SeverityWarningOnDropToGaps(t *testing.T) {
	before := Evaluate(EUAIActStarter(), passingFacts())

	gapped := passingFacts()
	gapped.Guardrails = nil // only a recommended control fails
	after := Evaluate(EUAIActStarter(), gapped)

	transition, ok := Changed(before, after)
	if !ok {
		t.Fatal("Changed returned false, want a transition")
	}
	if transition.To != Gaps {
		t.Fatalf("transition.To = %q, want %q", transition.To, Gaps)
	}
	if !transition.Regressed {
		t.Fatal("transition.Regressed = false, want true for a drop from ready to gaps")
	}
	if transition.Severity != SeverityWarning {
		t.Fatalf("transition.Severity = %q, want %q", transition.Severity, SeverityWarning)
	}
}

func TestChanged_FlagsFrameworkRevision(t *testing.T) {
	// Same agent, no change on its side: the status moves only because the
	// framework was revised. The transition must say so, so a quiet improvement is
	// not read as real progress.
	previous := ReadinessReport{FrameworkVersion: "0.1", Status: NotReady}
	current := ReadinessReport{FrameworkVersion: "0.2", Status: Ready}

	transition, ok := Changed(previous, current)
	if !ok {
		t.Fatal("Changed returned false, want a transition")
	}
	if !transition.FrameworkChanged {
		t.Fatal("transition.FrameworkChanged = false, want true across a version bump")
	}
	if transition.Regressed {
		t.Fatal("transition.Regressed = true, want false for a move to a more ready status")
	}
}

func TestChanged_FiresOnControlFlipWithinSameStatus(t *testing.T) {
	before := passingFacts()
	before.AuditLoggingEnabled = false // required fails, status is not_ready
	prev := Evaluate(EUAIActStarter(), before)

	after := before
	after.Guardrails = nil // a recommended control also fails now, status holds at not_ready
	cur := Evaluate(EUAIActStarter(), after)

	transition, ok := Changed(prev, cur)
	if !ok {
		t.Fatal("Changed returned false, want a transition for a control flip within the same status")
	}
	if transition.StatusChanged {
		t.Fatal("transition.StatusChanged = true, want false when the status held")
	}
	if transition.From != NotReady || transition.To != NotReady {
		t.Fatalf("transition = %q -> %q, want not_ready -> not_ready", transition.From, transition.To)
	}
	if len(transition.Flipped) != 1 || transition.Flipped[0] != "risk.runtime-guardrail" {
		t.Fatalf("flipped = %v, want [risk.runtime-guardrail]", transition.Flipped)
	}
}

func TestChanged_NoTransitionWhenStatusHolds(t *testing.T) {
	report := Evaluate(EUAIActStarter(), passingFacts())

	if _, ok := Changed(report, report); ok {
		t.Fatal("Changed returned true for an unchanged status")
	}
}
