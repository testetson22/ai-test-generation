# FLPATH-5195: ATG on OpenShift and the TSSC unit pipeline

Status: proposed. No runtime or cluster changes are part of this plan update.

## Fresh Demo Observations

The read-only inspection on 2026-12-10 confirmed that the live Tekton Tasks
and Pipelines were Synced/Healthy at `85fcb85`; trigger and Tekton configuration
Applications were Synced/Healthy at `8e2b6d3`. The deployed unit issue trigger
passes repository, branch, and issue context, provisions a per-run source PVC,
and binds Maven settings separately. The pipeline's optional `git-auth`
workspace is not bound by that trigger.

The live task sequence is clone, optional commit verification, Maven package,
legacy unit generation, Maven rerun, and issue-linked PR. The generator is
the replacement seam indicated by the live spec: it mutates the shared source
workspace and emits `TESTS_ADDED`, which gates both the rerun and PR tasks. The
replacement must preserve those workspace and result semantics and retain ATG
run and evidence references. Use the resolved clone commit for source binding,
not the trigger's branch name.

No baseline unit PipelineRun was retained at inspection time. Reported build,
promotion, and CVE-analysis runs establish a platform baseline, not an observed
unit-generation-to-PR trace. Capture that trace before switching the hosted
pipeline; no new run was started during this assessment.

## Direction

ATG is an independently deployable OpenShift capability. The existing
`tssc-validated-pattern` demo is its first integration use case, not a runtime
dependency or the definition of its public contracts. Replace the demo's legacy
unit-test generation path in place; do not add a parallel pipeline or a separate
Podman host for the demo. Keep the standalone ATG development flow supported.

## Ownership

| Owner | Responsibility |
| --- | --- |
| ATG controller | Admit the request against an authorized profile and immutable source; own Analyze, Plan, Code, and Execute, review and retry decisions, reconciliation, and the verified result. |
| OpenShift execution provider | Run the controller's authorized attempts as isolated workloads and report attributable observations. Tekton is the candidate because the demo already uses it; verify the provider decision and live wiring rather than assuming the existing fixtures are a backend. |
| TSSC unit pipeline | Keep the existing trigger, checkout, and issue context. Replace the legacy generator with ATG submission and result consumption. Verify and apply the test-only patch; retain the rerun and issue-linked PR gates. |

If Tekton is selected for ATG worker execution, distinguish its two roles:
the demo PipelineRun is a consumer, while ATG-dispatched TaskRuns execute
specific authorized attempts. ATG can accept a request without the demo
PipelineRun. Neither role transfers lifecycle authority to Tekton. See the
[provider decision and promotion criteria](flpath-5048-runtime.md#provisional-provider-candidate).

## Implementation Sequence

**Before choosing the replacement seam:** After the fresh demo is deployed,
inspect the live topology read-only and compare it with the deployed GitOps
revision. Trace one baseline unit PipelineRun from trigger and issue inputs
through checkout, generation, workspace changes, Maven rerun, and PR creation.
Record task and result consumers, workspace boundaries, service accounts and
credential references (not secret values), and the network paths ATG would
need. Use that evidence to decide which task or task group to replace and which
interfaces must stay intact. The legacy generator is the proposed seam, not a
decision made from repository YAML alone. This assessment does not gate
standalone ATG deployment work.

1. **Define the in-cluster ATG lane.** Confirm the provider split under
   [FLPATH-5051](https://redhat.atlassian.net/browse/FLPATH-5051) and coordinate
   deployable packaging with [FLPATH-5054](https://redhat.atlassian.net/browse/FLPATH-5054).
   Define controller, durable state/artifacts, worker images, service identity,
   and least-privilege dispatch. Close the gaps for attempt identity, deadlines,
   cancellation, recovery, and cleanup before treating the provider as usable.
   Prove this lane by submitting directly to ATG, without TSSC. No host-side
   Podman or TSSC workspace dependency belongs in this deployment.
2. **Replace the legacy unit-generation path.** Map the existing tasks to the
   replacement in the same pipeline. Submit broad unit intent with an
   idempotency key and bind the resolved checkout to an approved ATG profile.
   The current admission path derives source from the server-owned profile;
   fail closed on a repository or revision mismatch rather than substituting a
   different subject. Retain the run, result, and evidence references.
3. **Consume only a verified result.** Check terminal status, manifest and
   patch digests, source identity, and the declared test-only changes before
   applying anything. Emit a nonzero `TESTS_ADDED` only after successful patch
   application. No tests means no rerun or PR; failure or mismatch means no
   partial edits or PR, with diagnostics retained. ATG's final verification
   establishes its result; TSSC's existing Maven rerun checks the actual demo
   workspace before publication. Do not add another equivalent verification
   step or let a downstream rerun substitute for ATG's gate.

## Validation

- **Baseline ATG:** Keep the existing contract, controller, worker, and local
  execution regression lanes. No demo-specific bypass for typed Analyze
  outcomes, review, source binding, or final verification. Preserve both
  single-revision and differential behavior.
- **Standalone OpenShift:** On the fresh cluster, submit an approved run directly
  to ATG and verify execution, evidence, and terminal output. Exercise failure
  and cancellation with attributable observations and cleanup. No demo install
  should be required for this check.
- **TSSC consumer:** Use the existing focused Tekton test setup with stubbed
  ATG responses for usable patch, no tests, and failure or mismatch. Assert no
  partial changes, Maven rerun before PR on success, and preservation of the
  issue reference. Then deploy the demo at a known revision and verify the
  replacement on the approved target using the real in-cluster ATG service.

[FLPATH-5195](https://redhat.atlassian.net/browse/FLPATH-5195) owns the focused
demo replacement and its boundary tests. Track reusable OpenShift deployment
and provider work separately where needed; do not fold final-demo GitOps,
VPE/VEX, other test levels, or arbitrary target support into the unit-pipeline
ticket.
