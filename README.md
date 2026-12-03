# maas-api

Dedicated public repository for the standalone `maas-api` service used by EnMaaS.

The service source lives under [`maas-api/`](maas-api/). It was extracted from
the `maas-api` subtree of
[`opendatahub-io/models-as-a-service`](https://github.com/opendatahub-io/models-as-a-service),
preserving the original commit history and the upstream-relative `maas-api/`
path so changes can be cherry-picked back upstream.

## Base

This repository starts from
[`yossiovadia/models-as-a-service:feat/standalone-api-key-mode`](https://github.com/yossiovadia/models-as-a-service/tree/feat/standalone-api-key-mode)
at commit `5fc83feb` (`feat: support standalone api key mode`).

The EnMaaS deployment profile is being added on top of that base while keeping
the upstream default behavior available.

## EnMaaS profile

Set `MAAS_DEPLOYMENT_PROFILE=enmaas` with
`MAAS_SUBSCRIPTION_MODE=standalone` to run without Kubernetes/CRD access. This
profile reads `DATABASE_URL` or `DB_CONNECTION_URL` from the environment,
serves plain HTTP metrics, and exposes only the EnMaaS key-management API.
The default `upstream` profile preserves the full old maas-api behavior.

## Layout

- `maas-api/` — Go service, schema, API contract, and container build
- `LICENSE` — Apache License 2.0
- `NOTICE` — upstream attribution

## Image

The image is published by `.github/workflows/publish.yaml` to the public
organization repository:

```text
quay.io/redhat-et/enmaas-api
```

The workflow pushes `sha-<full-commit>` and, when the built commit is still
the tip of `main`, the mutable `main` tag, and records the digest in the run
summary. Deploys must pin the digest. The build and publish mechanics mirror
`redhat-et/praxis-ai`'s publish workflow (single destination, GitHub Actions
build cache, SPDX SBOM artifacts). See
[docs/image-publishing.md](docs/image-publishing.md).

`quay.io/redhat-et/enmaas-api` previously hosted the Python implementation of
this service; this Go image takes over its mutable `main` tag going forward,
while existing digest pins of the Python image remain valid. The earlier
interim `quay.io/modden/enmaas-maas-api` repository is no longer published to;
its existing tags and digest pins remain pullable.

## Upstream references

- `upstream` — `opendatahub-io/models-as-a-service`
- `yossi` — `yossiovadia/models-as-a-service`

EnMaaS-specific changes should remain inside `maas-api/` and stay compatible
with cherry-picking to the upstream repository.

## Secret scanning

`maas-api/vendor/` contains upstream dependency documentation, including
example database connection strings. These are not credentials and are excluded
from repository secret scanning. First-party source under `maas-api/` remains
in scope for secret scanning.
