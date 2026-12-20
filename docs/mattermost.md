# Mattermost

Team chat for 10 to 20 people now, room to grow to about 100. Mattermost Team
Edition (free) with its own PostgreSQL, on a dedicated VM on pve2, reached from
anywhere through the Cloudflare tunnel, with sign in through Authentik.

This is the design and the runbook. It is built by role `mattermost`.

## Topology

- A new VM `mattermost` on pve2 (Terraform `vm_mattermost.tf`, the `ubuntu_vm`
  module, like `vm_dispatcharr.tf`). Start at 2 vCPU, 4 GB RAM, 60 GB disk.
- Role `mattermost` runs two containers with `compose_project` on that VM:
  - `mattermost-team-edition`, pinned by digest, serving on 8065.
  - `postgres` 16, pinned by digest, its data on the VM disk.
- Both images are pinned by digest in the role defaults, so the nightly Trivy
  scan picks them up.

## Access

- Public at `chat.shreeda.xyz` through the existing Cloudflare tunnel into the
  gateway (role caddy), which proxies to the Mattermost VM on 8065. Caddy passes
  the WebSocket upgrade Mattermost needs for live messages.
- The app port binds the VM's enclave address, so only the gateway reaches it,
  as role vaultwarden does. Nothing on the lab talks to it directly.
- Also resolvable inside the lab at `chat.internal.shreeda.xyz`.

## Sign in (Authentik)

- Users sign in with their homelab account. Mattermost Team Edition has one
  OAuth option, GitLab, whose endpoints are configurable, so it points at
  Authentik.
- Codified in the `anvil-sso` Authentik blueprint: an OAuth2 provider and an
  application for Mattermost. The provider issues a client id and secret, kept
  in Vault.
- Mattermost's GitLab userinfo parse wants a numeric `id`, a `username` and an
  `email`. Authentik's default userinfo returns a UUID `sub`, so the blueprint
  adds a property mapping that emits a numeric `id` (the user's pk) plus
  `username` and `email`. This mapping is the one fiddly part and the main risk,
  checked end to end during the build.
- One native email and password admin is kept as a break-glass login. Open
  signup stays off: accounts come from Authentik only.

## Secrets (Vault)

In `kv/homelab/mattermost`, read at deploy time, never written in the repo:

- `postgres_password`, generated.
- `oauth_client_id` and `oauth_client_secret`, shared with the Authentik
  blueprint.
- `smtp_*`, optional (see Email).

## Email (off at first)

A team chat wants email for invites, password resets and notifications. There is
no SMTP relay wired yet, so email starts off: people arrive through Authentik SSO
and the admin invites them in the app. The SMTP settings are templated and turn
on the moment `smtp_host` and friends appear in Vault. No redeploy of the role
is needed beyond re-running it.

## Data and backups

- Uploads and the Postgres data live on the VM disk under `/opt/mattermost`.
- A nightly job dumps Postgres and tars the data directory to the Ceph S3
  bucket, the way roles vaultwarden and authentik back themselves up.

## Scale

Team Edition serves hundreds of users at this size. Toward 100 users, bump the
VM to 4 vCPU and 8 GB in `vm_mattermost.tf` and give Postgres a little more
shared buffer. Nothing in the architecture changes.

## What gets built

- `terraform/vm_mattermost.tf`: the VM on pve2.
- `ansible/inventory/host_vars/mattermost.yml` and a `mattermost_servers`
  group, joined to the lab like the other service VMs.
- `ansible/roles/mattermost`: defaults, tasks (Vault read, folders, the backup
  job, `compose_project`), templates (`docker-compose.yaml.j2`, the Mattermost
  env, the backup script).
- Role caddy: a `chat` route, internal and through the tunnel.
- Role cloudflared: `chat.shreeda.xyz` added to the tunnel ingress.
- Authentik `anvil-sso` blueprint: the Mattermost OAuth2 provider, application
  and the numeric-id property mapping.
- Role homepage: a Mattermost tile.
- `tests/unit/test_mattermost.sh`: the compose renders, Postgres is wired, the
  OAuth endpoints point at Authentik, no secret is inline, the images are
  pinned.

## Apply

```
make tf-plan && make tf-apply        # the VM
make vm HOST=mattermost              # the role, once the VM is up
```

The first admin is created in the app on first load, then Authentik sign in is
enabled. Everyone else arrives through Authentik.
