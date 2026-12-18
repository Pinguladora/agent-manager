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
// small, so a control is one readable fact rather than a bundle of logic.

// checkAIDisclosure passes when the agent discloses it is an AI.
func checkAIDisclosure(f AgentFacts) CheckOutcome {
	if f.DisclosesAI {
		return CheckOutcome{Pass: true}
	}
	return CheckOutcome{Detail: "agent does not disclose it is an AI"}
}

// checkAuditLogging passes when the agent's operations are recorded.
func checkAuditLogging(f AgentFacts) CheckOutcome {
	if f.AuditLoggingEnabled {
		return CheckOutcome{Pass: true}
	}
	return CheckOutcome{Detail: "audit logging is not enabled for this agent"}
}

// checkGuardrailPresent passes when a gateway guardrail is attached.
func checkGuardrailPresent(f AgentFacts) CheckOutcome {
	if len(f.Guardrails) > 0 {
		return CheckOutcome{Pass: true}
	}
	return CheckOutcome{Detail: "no gateway guardrail is attached to the agent"}
}

// checkActiveMonitor passes when at least one evaluation monitor has a recent
// passing result.
func checkActiveMonitor(f AgentFacts) CheckOutcome {
	for _, m := range f.Monitors {
		if m.HasRecentResult && m.Passing {
			return CheckOutcome{Pass: true}
		}
	}
	return CheckOutcome{Detail: "no evaluation monitor with a recent passing result"}
}
