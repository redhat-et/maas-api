# Image publishing

`maas-api` is built by `.github/workflows/publish.yaml` on every push to
`main` and pushed to:

```text
quay.io/redhat-et/enmaas-api   (public, organization namespace)
```

The build and publish mechanics mirror `redhat-et/praxis-ai`'s
`publish-quay` workflow. maas-api has a single destination, so the
registry-side mirror step is omitted; per-branch concurrency and the
project-specific Go test gate are kept.

## Workflow

- Runs the Go test suite (`go test -race ./...`) and `go vet ./...` before
  anything is built or published.
- Fails before building or publishing if either publish credential is unset;
  the check runs after the tests so a missing secret never hides test
  results. It checks presence — an invalid token fails later, at login.
- Builds `maas-api/Dockerfile` for `linux/amd64` with
  `docker/build-push-action`, pushing directly from the builder (the image
  never passes through the daemon image store) with the GitHub Actions
  build cache.
- Pushes the commit-addressed `sha-<full 40-character commit SHA>` tag; the
  tag is a convenience pointer and may be rebuilt to a new digest (see
  "Digest form"). The mutable `main` tag is published only when the built
  commit is still the tip of `main` at publish time (verified against the
  live ref via the GitHub API). A re-run of an older push, or a superseded
  queued run, therefore cannot move `main` backward — it publishes the
  `sha-` tag only, with a notice.
- Publishes of the same branch are serialized by a workflow concurrency
  group and are never cancelled mid-run; a newer push replaces a pending
  (not running) publish, and the superseded commit is built via the manual
  dispatch path.
- Generates SPDX JSON SBOMs for the source tree (`maas-api/`) and the pushed
  image, verifies both are non-empty valid SPDX documents, and uploads them
  as the `maas-api-sbom-<sha>` workflow artifact (90-day retention).
- Records the `image@digest` reference in the Actions run summary. Deploys
  must use the digest, never `:main`.

## Manual dispatch

The workflow can be dispatched manually (`Actions → Publish → Run workflow`)
from any branch, with an optional full commit SHA reachable from the selected
branch, defaulting to the branch tip. A dispatch publishes the `sha-<commit>`
tag (and SBOM artifact) only — it never moves the mutable `main` tag. The
dispatched commit must be a full lowercase SHA reachable from the selected
branch, verified against the full clone before anything runs. Only users with
write access to the repository can dispatch; use `main` for release
candidates.

## Digest form

`docker/build-push-action` adds provenance attestations by default for public
repositories, so the published digest is an OCI **index** digest (image plus
attestation manifests), not a single-platform manifest digest. This matches
what praxis-ai publishes and what EnMaaS deploys pin. Rebuilds of the same
commit are not guaranteed to be byte-reproducible, so a re-run may publish a
different digest for the same `sha-` tag; tags are pointers, the digest
recorded in the run summary is authoritative. Verify the first image pulls
and runs on stage before repinning any production deployment.

## Tag expiration

`quay.io/redhat-et/enmaas-api` is configured with `tag_expiration_s=1209600`
(14 days). Tags, including `:main` and `:sha-<commit>`, may be removed after
the repository's tag-expiration window, so tags are convenience pointers
only. Deploy by the digest recorded in the run summary; digest-addressed
pulls remain the durable reference. If a tag must be retained, adjust the
repository setting (Quay admin) or re-push it.

## History

`quay.io/redhat-et/enmaas-api` previously hosted the Python implementation
of this service. The Go image built here takes over the repository's
mutable `main` tag; existing digest pins of the Python image remain valid
and unaffected. Nothing should consume the Python image by **tag**.

## Credentials

- **Build/push:** a Quay robot with `Write` on
  `quay.io/redhat-et/enmaas-api`, stored as the `QUAY_ORG_USERNAME` /
  `QUAY_ORG_TOKEN` GitHub Actions repository secrets.
- **Pull:** the repository is public and needs no pull credentials. No
  cluster pull secret is required to deploy the image.
- Any previously used `QUAY_USERNAME` / `QUAY_TOKEN` repository secrets are
  unused once this workflow lands; remove them after the first successful
  redhat-et publish.

Rotate a robot credential immediately if exposed or when a maintainer with
access leaves; otherwise rotate at least every 90 days.

## Release

1. Push to `main`; wait for the publish workflow.
2. Copy the `quay.io/redhat-et/enmaas-api@sha256:...` digest from the run
   summary and confirm the `maas-api-sbom-<sha>` artifact was uploaded. Tags
   may expire after 14 days; the digest is the durable reference.
3. Pull and run that digest on stage before any production repin.
4. Pin that digest in the deployment parameters (for example the EnMaaS Helm
   chart or the AppSRE stage parameters).

## Before the first publish

- Confirm nothing consumes the existing Python image by **tag** at
  `quay.io/redhat-et/enmaas-api:main`; digest pins are unaffected.
- Tag immutability is disabled so `main` can move; tag expiration is 14 days
  and accepted (see "Tag expiration").
- First run: verify the run-summary digest, pull and run that digest on
  stage, and confirm the SBOM artifact before repinning prod.
