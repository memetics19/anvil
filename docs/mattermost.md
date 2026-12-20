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

- Public at `chat.<domain>` through the Cloudflare tunnel into the gateway (role
  caddy), which proxies to the Mattermost VM on 8065. Caddy passes the WebSocket
  upgrade Mattermost needs for live messages.
- The gateway is private and serves only `<name>.<gateway-domain>` with its
  wildcard certificate. So the tunnel ingress rewrites the Host header to
  `chat.<gateway-domain>` before the request reaches Caddy. This is the same way
  `pass` (Vaultwarden) is public. See [Live apply](#live-apply).
- Because the host is rewritten to the internal name, Anubis cannot front the
  route. Its clearance cookie would be set for the internal name and the public
  browser at `chat.<domain>` would never send it back. So `chat` is Anubis-exempt,
  the `pass` precedent. It is also out of single sign-on and keeps its own login.
- The app port binds the VM's lab address, so only the gateway reaches it, as
  role vaultwarden does. Nothing on the lab talks to it directly.
- Also resolvable inside the lab at `chat.<gateway-domain>`.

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
- Chat has its own Authentik group, `mattermost-users`, not the admin group the
  other apps share. Add the chat people to that group. A chat account is not a
  lab admin. Add an admin to it only if they also want chat.
- Mattermost is public, so a user's browser is off the VPN. Its OAuth endpoints
  and the registered redirect use the public names `auth.<domain>` and
  `chat.<domain>`, not the internal gateway name. Authentik is therefore exposed
  publicly too, at `auth.<domain>` through the same tunnel. Authentik's session
  cookie is scoped to `<domain>`, so one login holds at both the internal gateway
  name and the public name. The internal apps keep the gateway name.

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
- Role caddy: a `chat` route, out of single sign-on and Anubis-exempt, and the
  `auth` route kept public too.
- Cloudflare tunnel (dashboard, not code): `chat.<domain>` and `auth.<domain>`
  added to the tunnel ingress, pointing at the gateway. See [Live apply](#live-apply).
- Authentik `anvil-sso` blueprint: the Mattermost OAuth2 provider, application
  and the numeric-id property mapping.
- Role homepage: a Mattermost tile.
- `tests/unit/test_mattermost.sh`: the compose renders, Postgres is wired, the
  OAuth endpoints point at Authentik, no secret is inline, the images are
  pinned.

## Apply

```
make tf-plan && make tf-apply        # the VM
make ceph ARGS="--tags rgw"          # the backup S3 user, bucket and keys in Vault
make vm HOST=identity                # Authentik: the OAuth client and its secret, read next
make vm HOST=mattermost              # the role, once the VM is up and the secret exists
make vm HOST=apps                    # the gateway route for chat.<domain>
```

Order matters. The mattermost role reads the sign-in client secret that the
authentik role writes, so identity runs first. The backup job asserts the Ceph
S3 keys, so ceph runs before the role.

The first admin is created in the app on first load, then Authentik sign in is
enabled. Everyone else arrives through Authentik.

## Live apply

The Cloudflare tunnel ingress is managed in the Cloudflare Zero Trust dashboard,
not in this repo. The `cloudflared` role only runs a token-based connector. After
the roles run, add two public hostnames to the tunnel by hand, both pointing at
the gateway (the `apps` VM, the Caddy origin on 443):

- `chat.<domain>` so people reach Mattermost.
- `auth.<domain>` so a public Mattermost user can sign in through Authentik.

For each hostname set the origin to the gateway and set the HTTP Host header to
the internal gateway name, `chat.<gateway-domain>` and `auth.<gateway-domain>`.
Caddy serves only `<name>.<gateway-domain>` and holds the wildcard certificate for
it, so the origin request must carry that name. This host rewrite is the reason
both routes are Anubis-exempt. An Anubis clearance cookie set for the internal
name never returns from the public name. That is the cookie-domain mismatch, the
`pass` precedent.

The operator also adds the `chat` and `auth` entries to Vault `kv/homelab/site`
under `site.services`. The repo ships them in `site/site.example.yml`. The `auth`
entry is already there.

Nothing else in public DNS points at the gateway, and there is no port forward.
The tunnel is the only public path in.

## Security note

Exposing Authentik publicly puts the lab's identity provider on the open
internet. That is the keys to every single-sign-on app. The mitigations are
Cloudflare in front, the per-user second factor the blueprint enforces, the
`lab-admins` group gate on every app, and signups staying off. The widened
session cookie scope (`<domain>`) lets any host under the domain read the
Authentik session cookie, so keep the domain's other public names trusted.
