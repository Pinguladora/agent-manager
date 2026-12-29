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

// Package governance scores an agent against AI governance frameworks.
//
// A Framework is a set of Controls, and each Control is satisfied by a Check
// that reads one signal the product already collects. Evaluate runs the checks
// for an agent and rolls the results into a readiness Status.
//
// A check is tri-state: it reports Pass or Fail only on a signal it can observe,
// and Unmeasured when the evidence is missing, stale, or self-attested. An
// unmeasured control never counts as a pass, so an absent signal cannot be read
// as readiness. A report records the framework version and the evidence snapshot
// time it was scored against, so a score is reproducible and a change that comes
// from a framework revision is told apart from a change in the agent.
//
// Evidence is scoped to a deployment, not just an agent. Facts are gathered for
// one environment, so a policy enabled only in staging is never credited to
// production, and each run's evidence binds to the deployment config it was taken
// under. A changed endpoint or secret reference leaves the dependent control
// unmeasured until it is re-evaluated, rather than carrying the old credit over.
//
// This is a first-cut draft. The engine is pure and reads AgentFacts, a plain struct whose
// fields mirror real signals (the audit log, gateway guardrails, evaluation
// monitors). Wiring those fields from the live repositories is a later step, so
// nothing here touches the database, the gateway or any service. That keeps the
// model testable on its own and lets the design be judged before it is plumbed in.
package governance
