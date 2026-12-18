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

// Requirement states how much a control weighs on the rolled-up status.
type Requirement string

const (
	// Required controls must pass, or the agent is NotReady.
	Required Requirement = "required"
	// Recommended controls lower the agent to Gaps when they fail.
	Recommended Requirement = "recommended"
)

// Status is an agent's readiness for one framework. A required control that
// fails always outranks a recommended one, so a failing required control is
// NotReady even when recommended controls still pass.
type Status string

const (
	// Ready means every control passed.
	Ready Status = "ready"
	// Gaps means every required control passed but a recommended one failed.
	Gaps Status = "gaps"
	// NotReady means at least one required control failed.
	NotReady Status = "not_ready"
)

// Label is the status in words, for display and for the readiness event.
func (s Status) Label() string {
	switch s {
	case Ready:
		return "Ready"
	case Gaps:
		return "Gaps"
	case NotReady:
		return "Not ready"
	default:
		return "Unknown"
	}
}

// rank orders statuses from least to most ready, so a transition can tell a
// regression from an improvement. An unknown status ranks below all others.
func (s Status) rank() int {
	switch s {
	case Ready:
		return 2
	case Gaps:
		return 1
	case NotReady:
		return 0
	default:
		return -1
	}
}

// Severity grades how much a readiness status should concern a governance owner.
// It follows the destination status, so a transition into NotReady is always
// critical whatever it came from, and the readiness event can route or filter
// on it.
type Severity string

const (
	// SeverityInfo marks a Ready status: no required or recommended gap.
	SeverityInfo Severity = "info"
	// SeverityWarning marks a Gaps status: a recommended control fails.
	SeverityWarning Severity = "warning"
	// SeverityCritical marks a NotReady status: a required control fails.
	SeverityCritical Severity = "critical"
)

// severityOf grades a status for the readiness event.
func severityOf(s Status) Severity {
	switch s {
	case NotReady:
		return SeverityCritical
	case Gaps:
		return SeverityWarning
	default:
		return SeverityInfo
	}
}

// CheckOutcome is the result of one Check. Detail says why it failed and is
// empty when it passes.
type CheckOutcome struct {
	Pass   bool
	Detail string
}

// Check reads the facts for an agent and reports whether a control is satisfied.
type Check func(AgentFacts) CheckOutcome

// Control is one requirement of a framework, satisfied by a single Check.
type Control struct {
	ID          string
	Description string
	Requirement Requirement
	Check       Check
}

// Framework is a named, versioned set of controls.
type Framework struct {
	ID       string
	Name     string
	Version  string
	Controls []Control
}

// MonitorFact is one evaluation monitor and its latest outcome. It mirrors
// models.Monitor paired with its most recent models.Score.
type MonitorFact struct {
	Name            string
	HasRecentResult bool
	Passing         bool
}

// AgentFacts is the evidence the checks read. Each field mirrors a signal the
// product already collects, so a later adapter can fill it from the real
// repositories without changing any check.
type AgentFacts struct {
	// AgentName and ProjectName identify the agent (models.Agent).
	AgentName   string
	ProjectName string

	// AuditLoggingEnabled reflects whether the agent's operations are recorded
	// (agent-manager-service/audit).
	AuditLoggingEnabled bool

	// DisclosesAI is true when the agent tells users it is an AI, for example
	// through a disclosure guardrail or a system-prompt check.
	DisclosesAI bool

	// Guardrails lists the gateway guardrail or policy ids on the agent's route
	// (modules/aigateway).
	Guardrails []string

	// Monitors are the agent's evaluation monitors and their latest results
	// (models.Monitor, models.Score).
	Monitors []MonitorFact
}

// ControlReport is one control's outcome within a readiness report.
type ControlReport struct {
	ControlID   string
	Description string
	Requirement Requirement
	Pass        bool
	Detail      string
}

// ReadinessReport is an agent's result for one framework.
type ReadinessReport struct {
	FrameworkID   string
	FrameworkName string
	AgentName     string
	ProjectName   string
	Status        Status
	Passed        int
	Total         int
	Controls      []ControlReport
}

// Missing returns the failing controls, required ones first, each keeping the
// order they hold in the framework.
func (r ReadinessReport) Missing() []ControlReport {
	var required, recommended []ControlReport
	for _, c := range r.Controls {
		if c.Pass {
			continue
		}
		if c.Requirement == Required {
			required = append(required, c)
		} else {
			recommended = append(recommended, c)
		}
	}
	return append(required, recommended...)
}
