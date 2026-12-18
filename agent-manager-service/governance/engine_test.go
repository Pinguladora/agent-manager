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

import "testing"

// passingFacts satisfies every control of the starter framework.
func passingFacts() AgentFacts {
	return AgentFacts{
		AgentName:           "support-agent",
		ProjectName:         "billing",
		AuditLoggingEnabled: true,
		DisclosesAI:         true,
		Guardrails:          []string{"prompt-guard"},
		Monitors:            []MonitorFact{{Name: "quality", HasRecentResult: true, Passing: true}},
	}
}

func TestEvaluate_ReadyWhenAllPass(t *testing.T) {
	report := Evaluate(EUAIActStarter(), passingFacts())

	if report.Status != Ready {
		t.Fatalf("status = %q, want %q", report.Status, Ready)
	}
	if report.Passed != report.Total {
		t.Fatalf("passed = %d, want %d", report.Passed, report.Total)
	}
	if len(report.Missing()) != 0 {
		t.Fatalf("missing = %d, want 0", len(report.Missing()))
	}
}

func TestEvaluate_NotReadyWhenRequiredFails(t *testing.T) {
	facts := passingFacts()
	facts.DisclosesAI = false // transparency.ai-disclosure is required

	report := Evaluate(EUAIActStarter(), facts)

	if report.Status != NotReady {
		t.Fatalf("status = %q, want %q", report.Status, NotReady)
	}
	if report.Passed != report.Total-1 {
		t.Fatalf("passed = %d, want %d", report.Passed, report.Total-1)
	}
}

func TestEvaluate_GapsWhenOnlyRecommendedFails(t *testing.T) {
	facts := passingFacts()
	facts.Guardrails = nil // risk.runtime-guardrail is recommended
	facts.Monitors = nil   // oversight.active-monitor is recommended

	report := Evaluate(EUAIActStarter(), facts)

	if report.Status != Gaps {
		t.Fatalf("status = %q, want %q", report.Status, Gaps)
	}
}

func TestMissing_ReturnsRequiredFirst(t *testing.T) {
	facts := passingFacts()
	facts.DisclosesAI = false // required fails
	facts.Guardrails = nil    // recommended fails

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
	if transition.Severity != SeverityCritical {
		t.Fatalf("transition.Severity = %q, want %q", transition.Severity, SeverityCritical)
	}
}

func TestChanged_ImprovementIsNotRegression(t *testing.T) {
	broken := passingFacts()
	broken.DisclosesAI = false // required fails, so the agent starts NotReady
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

func TestChanged_NoTransitionWhenStatusHolds(t *testing.T) {
	report := Evaluate(EUAIActStarter(), passingFacts())

	if _, ok := Changed(report, report); ok {
		t.Fatal("Changed returned true for an unchanged status")
	}
}
