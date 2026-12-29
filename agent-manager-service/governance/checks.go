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

// The checks below each read one field of AgentFacts. They are deliberately
// small, so a control is one readable fact rather than a bundle of logic. Each
// returns a tri-state Result: a check reports Pass or Fail only on a signal it can
// observe, and Unmeasured when the evidence is missing, stale, or self-attested.

// checkAIDisclosure passes only on verified evidence. A self-attested claim or no
// evidence leaves the control unmeasured, so a config flag cannot assert it.
func checkAIDisclosure(f AgentFacts) CheckOutcome {
	switch f.AIDisclosure {
	case Verified:
		return CheckOutcome{Result: Pass, Detail: ""}
	case SelfAttested:
		return CheckOutcome{Result: Unmeasured, Detail: "AI disclosure is self-attested, not verified by a product signal"}
	default:
		return CheckOutcome{Result: Unmeasured, Detail: "no evidence that the agent discloses it is an AI"}
	}
}

// checkAuditLogging reads the audit subsystem, an observed signal, so it is a
// definite pass or fail.
func checkAuditLogging(f AgentFacts) CheckOutcome {
	if f.AuditLoggingEnabled {
		return CheckOutcome{Result: Pass, Detail: ""}
	}
	return CheckOutcome{Result: Fail, Detail: "audit logging is not enabled for this agent"}
}

// checkGuardrailPresent reads the gateway, an observed signal, so absence is a
// definite fail.
func checkGuardrailPresent(f AgentFacts) CheckOutcome {
	if len(f.Guardrails) > 0 {
		return CheckOutcome{Result: Pass, Detail: ""}
	}
	return CheckOutcome{Result: Fail, Detail: "no gateway guardrail is attached to the agent"}
}

// checkActiveMonitor passes on a recent passing run under the current deployment
// config. It fails when recent runs under that config exist but none pass, and is
// unmeasured when there is no monitor, no recent result, or the only recent runs
// predate the current config (config drift), so stale-config evidence is not
// carried over.
func checkActiveMonitor(f AgentFacts) CheckOutcome {
	if len(f.Monitors) == 0 {
		return CheckOutcome{Result: Unmeasured, Detail: "no evaluation monitor is configured"}
	}
	sawRecent := false  // any recent result at all
	sawCurrent := false // a recent result under the current config
	for _, m := range f.Monitors {
		if !m.HasRecentResult {
			continue
		}
		sawRecent = true
		if !certifiesConfig(m.ConfigDigest, f.ConfigDigest) {
			continue // evidence from another config does not certify this one
		}
		sawCurrent = true
		if m.Passing {
			return CheckOutcome{Result: Pass, Detail: ""}
		}
	}
	switch {
	case sawCurrent:
		return CheckOutcome{Result: Fail, Detail: "evaluation monitors ran recently but none passed for the current deployment"}
	case sawRecent:
		return CheckOutcome{Result: Unmeasured, Detail: "latest monitor result predates the current deployment config"}
	default:
		return CheckOutcome{Result: Unmeasured, Detail: "no evaluation monitor has a recent result"}
	}
}

// certifiesConfig reports whether evidence observed under evidenceDigest certifies
// a deployment at deploymentDigest. When the deployment declares no digest, config
// scoping is off and any evidence certifies it. Otherwise the digests must match,
// so a changed endpoint or secret reference withdraws credit until re-evaluated.
func certifiesConfig(evidenceDigest, deploymentDigest string) bool {
	if deploymentDigest == "" {
		return true
	}
	return evidenceDigest == deploymentDigest
}
