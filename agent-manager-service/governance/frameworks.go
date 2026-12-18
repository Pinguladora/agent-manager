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

// EUAIActStarter is a small, illustrative subset of EU AI Act obligations mapped
// to signals the product already has. It is not the full framework and makes no
// claim of legal conformance. In the real feature a framework like this is
// authored as data, not Go.
func EUAIActStarter() Framework {
	return Framework{
		ID:      "eu-ai-act",
		Name:    "EU AI Act (starter subset)",
		Version: "0.1",
		Controls: []Control{
			{
				ID:          "transparency.ai-disclosure",
				Description: "Users are told they are interacting with an AI",
				Requirement: Required,
				Check:       checkAIDisclosure,
			},
			{
				ID:          "record-keeping.audit-enabled",
				Description: "The agent's operations are recorded in the audit log",
				Requirement: Required,
				Check:       checkAuditLogging,
			},
			{
				ID:          "risk.runtime-guardrail",
				Description: "A runtime guardrail is enforced at the gateway",
				Requirement: Recommended,
				Check:       checkGuardrailPresent,
			},
			{
				ID:          "oversight.active-monitor",
				Description: "An evaluation monitor runs and recently passed",
				Requirement: Recommended,
				Check:       checkActiveMonitor,
			},
		},
	}
}
