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

import "time"

// Requirement states how much a control weighs on the rolled-up status.
type Requirement string

const (
	// Required controls must pass, or the agent is not Ready.
	Required Requirement = "required"
	// Recommended controls lower the agent to Gaps when they do not pass.
	Recommended Requirement = "recommended"
)

// Result is the tri-state outcome of a control's check. A control is Pass only
// when a product signal shows it holds and Fail only when a signal shows it does
// not. When the evidence is missing, stale, or self-attested only, the result is
// Unmeasured, never Pass, so readiness is not manufactured from an absent signal.
type Result string

const (
	// Pass means a product signal shows the control holds.
	Pass Result = "pass"
	// Fail means a product signal shows the control does not hold.
	Fail Result = "fail"
	// Unmeasured means the evidence is missing, stale, or self-attested only.
	Unmeasured Result = "unmeasured"
)

// EvidenceSource says how an observation was obtained, so a self-attested claim
// is not read as a verified one. Self-attested or absent evidence is the reason a
// control is Unmeasured rather than Pass.
type EvidenceSource string

const (
	// NoEvidence means nothing was observed for the signal.
	NoEvidence EvidenceSource = ""
	// SelfAttested means an operator asserted the signal, unverified.
	SelfAttested EvidenceSource = "self_attested"
	// Verified means the signal was observed from the product.
	Verified EvidenceSource = "verified"
)

// Status is an agent's readiness for one framework. It never claims readiness on
// an absent signal: a required control that is Unmeasured keeps the agent out of
// Ready just as a failing one does, but lands in Incomplete rather than NotReady
// so operators can tell "could not check" from "is broken".
type Status string

const (
	// Ready means every control passed.
	Ready Status = "ready"
	// Gaps means every required control passed but a recommended one did not.
	Gaps Status = "gaps"
	// Incomplete means a required control is unmeasured and none failed.
	Incomplete Status = "incomplete"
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
	case Incomplete:
		return "Incomplete"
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
		return 3
	case Gaps:
		return 2
	case Incomplete:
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
	// SeverityInfo marks a Ready status: no required or recommended shortfall.
	SeverityInfo Severity = "info"
	// SeverityWarning marks a Gaps or Incomplete status: a recommended control
	// does not pass, or a required control is unmeasured.
	SeverityWarning Severity = "warning"
	// SeverityCritical marks a NotReady status: a required control failed.
	SeverityCritical Severity = "critical"
)

// severityOf grades a status for the readiness event.
func severityOf(s Status) Severity {
	switch s {
	case NotReady:
		return SeverityCritical
	case Gaps, Incomplete:
		return SeverityWarning
	default:
		return SeverityInfo
	}
}

// CheckOutcome is the result of one Check: a tri-state Result and a human detail.
// Detail says what was observed, including why a control is Unmeasured.
type CheckOutcome struct {
	Result Result
	Detail string
}

// Check reads the facts for an agent and reports a control's outcome.
type Check func(AgentFacts) CheckOutcome

// Control is one requirement of a framework, satisfied by a single Check.
type Control struct {
	ID          string
	Description string
	Requirement Requirement
	Check       Check
}

// Framework is a named, versioned set of controls. The version binds a readiness
// report to the exact control set it was scored against.
type Framework struct {
	ID       string
	Name     string
	Version  string
	Controls []Control
}

// MonitorFact is one evaluation monitor and its latest outcome. It mirrors
// models.Monitor paired with its most recent run.
type MonitorFact struct {
	Name            string
	HasRecentResult bool
	Passing         bool

	// ConfigDigest is the deployment config the run executed under. When the
	// deployment declares a digest and this differs, the run predates the current
	// config and does not certify it, so the result is unmeasured rather than
	// carried over. Empty means the run recorded no digest.
	ConfigDigest string
}

// AgentFacts is the evidence the checks read. Each field mirrors a signal the
// product already collects, so a later adapter can fill it from the real
// repositories without changing any check.
type AgentFacts struct {
	// AgentName and ProjectName identify the agent (models.Agent).
	AgentName   string
	ProjectName string

	// EnvironmentName is the deployment being scored. Evidence is gathered for this
	// environment, so a signal from another environment (staging vs production) is
	// never credited here (models.Monitor.EnvironmentName, the agent's gateway
	// route).
	EnvironmentName string

	// AsOf is when this snapshot of the facts was gathered. It binds a readiness
	// report to the evidence it was computed from.
	AsOf time.Time

	// ConfigDigest identifies the deployment's current configuration (gateway
	// endpoint, secret references, policy set). Evidence computed under a different
	// digest does not certify this deployment. Empty turns config scoping off, for
	// a caller that does not supply a digest.
	ConfigDigest string

	// AuditLoggingEnabled is observed from the audit subsystem
	// (agent-manager-service/audit).
	AuditLoggingEnabled bool

	// AIDisclosure is how the agent's AI disclosure is evidenced: Verified from a
	// product signal such as a disclosure guardrail, SelfAttested from an operator
	// claim, or NoEvidence. Self-attested or absent evidence leaves the control
	// Unmeasured rather than Pass.
	AIDisclosure EvidenceSource

	// Guardrails lists the gateway guardrail or policy ids on the agent's route
	// (modules/aigateway). Their presence is observed, so absence is a definite
	// fail.
	Guardrails []string

	// Monitors are the agent's evaluation monitors and their latest results
	// (models.Monitor, models.MonitorRun).
	Monitors []MonitorFact
}

// ControlReport is one control's outcome within a readiness report.
type ControlReport struct {
	ControlID   string
	Description string
	Requirement Requirement
	Result      Result
	Detail      string
}

// ReadinessReport is an agent's result for one framework. It carries the counts
// that separate evidenced passes from failures and unmeasured controls, and binds
// the score to the framework version and the evidence snapshot it came from.
type ReadinessReport struct {
	FrameworkID      string
	FrameworkName    string
	FrameworkVersion string
	AgentName        string
	ProjectName      string
	EnvironmentName  string
	EvidenceAsOf     time.Time
	ConfigDigest     string
	Status           Status
	Passed           int
	Failed           int
	Undecided        int
	Total            int
	Controls         []ControlReport
}

// Missing returns the controls that did not pass, whether they failed or are
// unmeasured, required ones first, each keeping the order it holds in the
// framework.
func (r ReadinessReport) Missing() []ControlReport {
	var required, recommended []ControlReport
	for _, c := range r.Controls {
		if c.Result == Pass {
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
