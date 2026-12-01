# Image publishing

`maas-api` is built by `.github/workflows/publish.yaml` on every push to
`main` and pushed, with the same digest, to both:

```text
quay.io/modden/enmaas-maas-api   (private, interim)
quay.io/redhat-et/enmaas-api     (public, organization namespace)
```

`quay.io/modden/enmaas-maas-api` is a **private** interim personal namespace.
`quay.io/redhat-et/enmaas-api` is the **public** organization destination.
The modden publishing is unchanged; the redhat-et repository is an additional
destination, and the workflow checks the credentials after the tests and fails
before building or publishing anything when they are missing, so a missing
mirror secret never suppresses test results.

`quay.io/redhat-et/enmaas-api` previously hosted the Python implementation of
this service. The Go image built here takes over the repository's mutable
`main` tag going forward; existing digest pins of the Python image remain
valid and unaffected.

## Workflow

- Runs the Go test suite (`go test -race`) and `go vet`.
- Fails before building or publishing if any of the four publish credentials
  is unset; the check runs after the tests so a missing secret never hides
  test results. It checks presence — an invalid token fails later, at login.
- Builds `maas-api/Dockerfile` for `linux/amd64`.
- Logs in to both registries before any push, using separate Docker
  configuration directories so neither session overwrites the other; an
  invalid credential therefore fails the run with nothing published.
- Pushes the `sha-<full 40-character commit SHA>` tags to both registries
  first, then inspects both tags and requires the digests to match. The
  mutable `main` tags move only after that verification, so a failed run can
  never advance `main` on one registry without the matching immutable tag
  already present on both; re-running the workflow converges both registries
  on the same commit. The pushes are not atomic across registries — the last
  `main` push failing leaves that registry one revision behind until re-run.
- Before the mutable `main` tags move, the run verifies its commit is still
  the `main` HEAD. Re-running an older run, or a queued dispatch for an
  older commit, fails instead of moving `main` backward; the immutable
  `sha-<commit>` tags such a run already pushed are harmless.
- Overlapping publishes of the same branch are serialized by a workflow
  concurrency group and are never cancelled mid-run.
- Records both `image@digest` references in the Actions run summary.
- Deploys must use the digest, never `:main`.

SBOM generation is intentionally deferred to a follow-up.

## Dry run

The workflow can also be dispatched manually
(`Actions → Publish → Run workflow`) once this workflow with its dispatch
trigger has landed on `main`; GitHub only offers `workflow_dispatch` for
workflows registered on the default branch, so it cannot be used to validate
the credentials before this change merges. The `dry-run` input defaults to
on: the run checks that all four credentials are set, runs the tests and the
image build, and logs in to both registries, but pushes nothing. Publishing
from the dispatch screen requires turning dry-run off on the `main` ref;
dispatching any other ref always stays a dry run.

## Credentials

- **modden build/push:** repository-scoped Quay builder robot with `Write`,
  stored as the `QUAY_USERNAME` / `QUAY_TOKEN` GitHub Actions repository
  secrets.
- **quay.io/redhat-et push:** a separate robot with `Write` on
  `quay.io/redhat-et/enmaas-api`, stored as the `QUAY_ORG_USERNAME` /
  `QUAY_ORG_TOKEN` repository secrets.
- **Pull:** `quay.io/redhat-et/enmaas-api` is public and needs no pull
  credentials. Pulling the private `quay.io/modden/enmaas-maas-api` mirror
  needs a separate read-only robot whose credentials belong in the cluster
  pull secret. The builder robots must not be used as the cluster pull
  credential.

Rotate a robot credential immediately if exposed or when a maintainer with
access leaves; otherwise rotate at least every 90 days. The same policy
applies to `QUAY_ORG_USERNAME` / `QUAY_ORG_TOKEN`.

## Release

1. Push to `main`; wait for the publish workflow.
2. Copy the digest from the run summary. Both registries carry the same
   digest, so `quay.io/modden/enmaas-maas-api@sha256:...` and
   `quay.io/redhat-et/enmaas-api@sha256:...` pin the same image; the
   redhat-et repository is public, while modden needs the pull secret.
3. Pin that digest in the deployment parameters (for example the EnMaaS Helm
   chart or the AppSRE stage parameters).
4. Validate on stage.
5. Promote the same digest to production when needed.

This workflow publishes new builds only; it does not backfill existing tags
into `quay.io/redhat-et/enmaas-api`. If the current image must appear there
immediately, run a one-off copy of the recorded digest or trigger a rebuild.
