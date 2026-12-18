# ATG lab deployment — ocp-edge94

Tracked deployment configuration for the standalone ATG instance on the
`ocp-edge94` lab cluster (namespace `atg-demo-flpath-5195`, Helm release
`atg-demo-run3`, chart `deploy/standalone-atg`). These files are the canonical
source for the deployed state; the Git-ignored `.kilo/` copies are scratch and
may lag.

- `values.yaml` — Helm values: image digests, request-pinned source flags,
  worker service accounts, and the egress allow-list (DNS, the GitLab route
  VIP, `packages.redhat.com` for Lightwell artifacts, EnMaaS, Maven Central,
  GitHub).
- `profile.json` — the execution profile loaded into ConfigMap
  `atg-testgen-config` (`profile.json` key): `ssc-java17-maven@1.0.10`,
  request-pinned differential against the TSSC GitLab project.
- The generation policy is environment-neutral and lives at
  `deploy/policies/generation-enmaas-inkling.json`: EnMaaS + Inkling 2 Small
  (`reasoning_effort: low`), the approved budget (120 s per phase, at most 2
  requests per phase, 8,192 output tokens), loaded into the same ConfigMap
  (`policy.json` key). Two couplings apply when reusing it elsewhere: the
  policy's schema/context mode must match the profile's discovery mode
  (schema 2 with discovery, as here), and the deployment's egress rules must
  be able to reach the model endpoint — the allow-list IPs for EnMaaS live
  in `values.yaml` and rotate with its ROSA route.

## Deploying

```bash
# 1. The ConfigMap is NOT managed by Helm; apply profile and policy out of band.
kubectl -n atg-demo-flpath-5195 get configmap atg-testgen-config -o json \
  | python3 -c "import json,sys; cm=json.load(sys.stdin); \
    cm['data']['profile.json']=open('profile.json').read(); \
    cm['data']['policy.json']=open('../policies/generation-enmaas-inkling.json').read(); json.dump(cm,sys.stdout)" \
  | kubectl apply -f -

# 2. Upgrade the release.
helm upgrade atg-demo-run3 ../../standalone-atg -n atg-demo-flpath-5195 \
  -f values.yaml --wait

# 3. Verify readiness (probes admission, profile, policy, workers).
kubectl -n atg-demo-flpath-5195 get deployment atg-demo-run3-standalone-atg
```

## The bound-profile digest chain

The consumer pipeline (`agentic-test-generation-atg` in `tssc-app-ci`) pins
`atg-profile-digest`, which must equal the **server-bound** digest
(`f(profile, execution image ID)`) — not the raw profile digest. Never compute
it client-side. After any profile or execution-image change, probe it:

```bash
# Submit a throwaway run and read request.profile_digest from the create
# response, then update the pipeline's atg-profile-digest default to match.
curl -fsS -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -H 'Idempotency-Key: digest-probe' \
  "$ATG_URL/test-generation-runs" -d '{"revision":"<base>","candidate_revision":"<candidate>",...}'
```

## Known constraints

- **`max_files` must be at least the repository's matching discovery file
  count.** `inspectArchiveSelected` rejects (does not truncate) when matching
  files exceed the cap. The TSSC tree has 77 matching files (51 main, 25 test,
  `pom.xml`); the cap is 96. Lowering it below 77 fails every run with
  `artifact exceeds configured size limit`.
- **One model request per phase** (`max_requests: 1`). The approved budget caps
  a phase at 120 s; Inkling prefill on the ~85K-token task can exceed it, and
  a second (self-correction) request guarantees the overrun. Single-request
  attempts either fit the budget or fail cleanly; retry the pipeline run when
  EnMaaS latency is high.
- **Consumer fixes live in the pattern repo** (`testetson22/tssc-validated-pattern`,
  branch `flpath-5195-tssc-atg-integration`), synced by the `tekton-config`,
  `tekton-tasks`, `tekton-pipelines`, and `tekton-triggers` Argo applications.
  ConfigMap propagation to running pods lags by up to a minute; a fresh pod
  mounts fresh content.

## Credentials

No secrets are tracked here. The deployment references, but never contains:
`atg-testgen-caller` (API bearer token), `atg-model-credential` (EnMaaS key),
`atg-worker-artifacts` / `atg-controller-artifacts` (object-store credentials),
and `atg-api-caller` in `tssc-app-ci` (consumer token). Recreate them from
their approval-recorded sources; never commit values.
