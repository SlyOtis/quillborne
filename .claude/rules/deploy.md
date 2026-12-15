---
description: How Quillborne is built into an image, how a merge to main reaches tst, and what the scripts that make an environment's Azure resources, container app and host name do
paths:
  - "Dockerfile"
  - "deploy/*.yaml"
  - ".github/workflows/azure-deploy.yml"
  - "scripts/setup.sh"
  - "scripts/apps.sh"
  - "scripts/domains.sh"
  - "scripts/lib.sh"
  - "scripts/migrate.sh"
---

# Deploy

A merge to `main` is the only deploy, `workflow.md` 8. The login pages the deploy uploads are `registration.md`, the database the migrate job reaches `sql.md` 20, and every key `setup.md` Keys.

## The image

1. `Dockerfile` builds the web with pnpm, the service with Go, stamped with `IMAGE_VERSION` as `internal/version.Version`, and smig at the version its `smig-builder` stage pins. The final stage is the service at `/app/main` serving `/app/web/dist` on port 4290, with `SERVER_VERSION` set to `IMAGE_VERSION`.
2. The `migrate` target is a second image of smig and `database/` alone, which runs `smig upgrade` and then `smig up` against the `PG*` keys it is given.
3. `just build-docker` builds the service image locally, tagged `$APP_NAME` and stamped with the first twelve characters of `HEAD`.

## The pipeline

4. `.github/workflows/azure-deploy.yml` runs on every push to `main`, in the `tst` GitHub environment, and deploys tst only. The version is the first twelve characters of the commit.
5. `build` pushes the service image under the version and `latest`, and the migrate image under the version, to the registry in `vars.ACR_REGISTRY`.
6. `migrate` writes `.env.tst` from `secrets.DOTENV` with `SERVER_VERSION` set to the version and runs `scripts/migrate.sh tst`.
7. `page` uploads the login and redirect pages, `registration.md`.
8. `deploy`, once `build` and `migrate` pass, points the container app `vars.AZURE_APP_NAME` at the new image with a fresh revision suffix, and skips when the app does not exist. It changes the image and nothing else: a change to `deploy/quillborne.yaml` reaches the app only through `just apps`.

## The scripts

9. `scripts/lib.sh <env>` is sourced by every other script here. It loads `.env.<env>`, selects `AZURE_SUBSCRIPTION_ID`, and gives `render <name>`, which fills `deploy/<name>.yaml` with `envsubst` over the keys `.env.example` names and the resolved environment, identity and registry into `tmp/<name>.yaml`; `migrate_job`, which creates or updates the migrate job from it; and `run_job`, which starts the job, polls it every ten seconds, and prints its log and fails when it ends `Failed`, `Stopped` or `Degraded`.
10. `scripts/migrate.sh <env>` refuses while `SAUTH_DEBUG_USER_ID` is set in `.env.<env>`, then points the migrate job at the migrate image of `SERVER_VERSION` and runs it.
11. `scripts/setup.sh <env>` makes an environment and is safe to run again: the resource group, the virtual network with a subnet for the container apps and one delegated to Postgres, the private DNS zone and its link, the Postgres flexible server with pgcrypto allowed and `POSTGRES_MAX_CONNECTIONS`, the user assigned identity with `AcrPull` on the registry, the storage account and its blob container, the container apps environment and the migrate job. It then bootstraps the database through the migrate job as the Postgres admin, the `PGUSER` role, the `PGDATABASE` it owns, pgcrypto and the schema grant, removes the admin password from the job, and ends by running `apps.sh`. It stops and names the key to write when `POSTGRES_ADMIN_USER` or `POSTGRES_ADMIN_PASSWORD` is missing, when `PGHOST` is not the server's address, or when `AZURE_STORAGE_CONNECTION_STRING` is not the account's.
12. `scripts/apps.sh <env>` creates or updates the container app `<APP_PREFIX>-quillborne` from `deploy/quillborne.yaml`.
13. `scripts/domains.sh <env>` points `QUILLBORNE_HOST` at the app: the CNAME and the `asuid` TXT record in `DNS_ZONE` under `DNS_SUBSCRIPTION_ID`, then the host name added to the app and bound with a certificate validated by CNAME.
14. `just setup`, `just apps` and `just domains` run them from a machine signed in with `az`, on the owner's word. A session never runs them, and never runs `migrate.sh`.

## The manifests

15. `deploy/quillborne.yaml` is the container app: one replica on the Consumption profile, external ingress on 4290 over HTTPS only, the registry reached through the identity, `PGPASSWORD`, `SAUTH_APP_SECRET` and `AZURE_STORAGE_CONNECTION_STRING` as secrets, the other service keys as plain values with `AZURE_CLIENT_ID` and `AZURE_TENANT_ID` for the identity, and a liveness probe on `/api/status/health/liveness`. The debug keys are not in it.
16. `deploy/quillborne-migrate.yaml` is the migrate job: a manual trigger, one replica, no retry and a thirty minute timeout, the migrate image of `SERVER_VERSION`, the `PG*` keys with `PGPASSWORD` as a secret, and `SAUTH_APP_SLUG`.
17. `quillborne` is the live name of the Azure resources: the container app, its container, the migrate job, the manifests and the files `render` writes. It stays as it is.
