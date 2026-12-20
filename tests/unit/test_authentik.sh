#!/usr/bin/env bash
# Authentik single sign-on blueprint (role authentik): the Mattermost client. The blueprint and
# the env file render with a documentation-range site and fake secrets, Mattermost has its own
# OAuth2 provider and app bound to its own mattermost-users group, the custom scope returns a numeric
# id, and the client secret reaches the container from the environment, never as a literal.
# The full blueprint, the compose file and the backup job are covered by the integration test.
# Needs ansible and python3. No lab.
set -uo pipefail
cd "$(dirname "$0")/../.." || exit 1
command -v ansible-playbook >/dev/null || { echo "FAIL ansible-playbook not found"; exit 1; }

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
fail=0
ok() { echo "ok   $1"; }
bad_() { echo "FAIL $1"; fail=1; }
check() { if eval "$2" >/dev/null 2>&1; then ok "$1"; else bad_ "$1"; fi; }
r=$PWD/ansible/roles/authentik

cat >"$tmp/play.yml" <<PLAY
- name: Authentik single sign-on blueprint
  hosts: localhost
  gather_facts: false
  vars:
    inventory_hostname: identity
    gateway_domain: lab.example.com
    site:
      # The public domain, distinct from the internal gateway domain (lab.example.com) above:
      # the public Mattermost app must use this one, the internal apps keep the gateway domain.
      domain: example.com
      email: admin@example.com
      services: []
      hosts: {identity: {ip: 192.0.2.125}, apps: {ip: 192.0.2.121}}
    # Keep the tiles loop off the homepage catalog lookup: no services, empty catalog.
    authentik_tiles_catalog: {}
    authentik_secrets:
      secret_key: test-secret-key
      postgres_password: test-postgres-password
      bootstrap_password: test-bootstrap-password
      bootstrap_token: test-bootstrap-token
      proxmox_client_secret: test-proxmox-client-secret
      grafana_client_secret: test-grafana-client-secret
      mattermost_client_secret: test-mattermost-client-secret
  vars_files:
    - $r/defaults/main.yml
  tasks:
    - ansible.builtin.template:
        src: $r/templates/{{ item }}.j2
        dest: $tmp/{{ item }}
        mode: "0600"
      loop: [anvil-sso.yaml, authentik.env, docker-compose.yaml]
PLAY
if ansible-playbook -i localhost, -c local "$tmp/play.yml" >"$tmp/render.log" 2>&1; then ok "blueprint and env render"; else
  bad_ "blueprint and env render"; cat "$tmp/render.log"; exit 1; fi

sso=$tmp/anvil-sso.yaml
env=$tmp/authentik.env
secrets='test-secret-key|test-postgres-password|test-bootstrap-password|test-bootstrap-token|test-proxmox-client-secret|test-grafana-client-secret|test-mattermost-client-secret'

# Authentik's tags (!Find, !KeyOf, !Env) load as [tag, args...], as in the integration test.
# shellcheck disable=SC2329  # called through check's eval
bpy() { python3 -c "
import yaml
class L(yaml.SafeLoader): pass
def tag(l, t, n):
    return ['!' + t] + (l.construct_sequence(n) if isinstance(n, yaml.SequenceNode) else [l.construct_scalar(n)])
L.add_multi_constructor('!', tag)
e=yaml.load(open('$sso'), Loader=L)['entries']
by=lambda m: [x for x in e if x['model']==m]
$1"; }

check "blueprint: the Mattermost provider is confidential, code and refresh only, by user name" \
  "bpy 'p=[x for x in by(\"authentik_providers_oauth2.oauth2provider\") if x[\"identifiers\"][\"name\"]==\"anvil-mattermost\"][0][\"attrs\"]
assert p[\"client_type\"]==\"confidential\" and p[\"client_id\"]==\"mattermost\"
assert p[\"grant_types\"]==[\"authorization_code\",\"refresh_token\"]
assert p[\"sub_mode\"]==\"user_username\" and p[\"include_claims_in_id_token\"] is True'"
check "blueprint: Mattermost redirects only to its exact GitLab callback at the public domain (site.domain, not the gateway domain)" \
  "bpy 'p=[x for x in by(\"authentik_providers_oauth2.oauth2provider\") if x[\"identifiers\"][\"name\"]==\"anvil-mattermost\"][0][\"attrs\"]
assert p[\"redirect_uris\"]==[{\"matching_mode\":\"strict\",\"url\":\"https://team.example.com/signup/gitlab/complete\"}], p[\"redirect_uris\"]'"
check "blueprint: the Mattermost provider maps openid, email and the custom numeric-id scope" \
  "bpy 'p=[x for x in by(\"authentik_providers_oauth2.oauth2provider\") if x[\"identifiers\"][\"name\"]==\"anvil-mattermost\"][0][\"attrs\"]
pm=p[\"property_mappings\"]; assert [\"!KeyOf\",\"mattermost-scope\"] in pm
f=[m[2][1] for m in pm if m[0]==\"!Find\"]; assert sorted(f)==[\"goauthentik.io/providers/oauth2/scope-email\",\"goauthentik.io/providers/oauth2/scope-openid\"], f
assert len(pm)==3'"
check "blueprint: the custom scope returns a numeric id, a user name and an email" \
  "bpy 'm=[x for x in by(\"authentik_providers_oauth2.scopemapping\")][0]; a=m[\"attrs\"]
assert a[\"scope_name\"]==\"mattermost\"
x=a[\"expression\"]; assert \"request.user.pk\" in x and \"\\\"id\\\"\" in x and \"request.user.username\" in x and \"request.user.email\" in x'"
check "blueprint: the Mattermost app is slugged by the client id, uses its provider and launches at the public domain" \
  "bpy 'a=[x for x in by(\"authentik_core.application\") if x[\"identifiers\"][\"slug\"]==\"mattermost\"][0]
assert a[\"attrs\"][\"name\"]==\"Mattermost\" and a[\"attrs\"][\"provider\"]==[\"!KeyOf\",\"mattermost-provider\"]
assert a[\"attrs\"][\"meta_launch_url\"]==\"https://team.example.com\"'"
check "blueprint: the Mattermost app is bound to its own group, not the admin group" \
  "bpy 'b=[x for x in by(\"authentik_policies.policybinding\") if x[\"identifiers\"][\"target\"]==[\"!KeyOf\",\"mattermost-app\"]]
assert len(b)==1 and b[0][\"identifiers\"][\"group\"]==[\"!KeyOf\",\"mattermost-users-group\"]'"
check "blueprint: no secret value in it, the Mattermost secret comes from the environment" \
  "! grep -qE '$secrets' '$sso' && grep -q 'client_secret: !Env \[ANVIL_MATTERMOST_CLIENT_SECRET, \"\"\]' '$sso'"

check "env: the Mattermost client secret reaches the container for the blueprint" \
  "grep -qx 'ANVIL_MATTERMOST_CLIENT_SECRET=test-mattermost-client-secret' '$env'"

# The internal apps are unchanged: the gateway forward-auth stays on the internal gateway domain.
check "blueprint: the internal gateway forward-auth keeps the gateway domain" \
  "bpy 'p=[x for x in by(\"authentik_providers_proxy.proxyprovider\") if x[\"identifiers\"][\"name\"]==\"anvil-gateway\"][0][\"attrs\"]
assert p[\"external_host\"]==\"https://auth.lab.example.com\" and p[\"cookie_domain\"]==\"lab.example.com\"'"

# Authentik accepts the public host: its session cookie is scoped to site.domain, so one login
# holds at both the internal gateway name and the public name (auth.<site.domain>).
check "compose: the session cookie is scoped to site.domain so the public auth host works" \
  "grep -qE '^  AUTHENTIK_COOKIE_DOMAIN: \"example.com\"\$' '$tmp/docker-compose.yaml'"

# Defaults: the authentik role owns and generates the secret, and names the client.
check "defaults: the public auth URL and the session cookie domain use site.domain, not the gateway domain" \
  "python3 -c 'import yaml; d=yaml.safe_load(open(\"$r/defaults/main.yml\"))
assert \"site.domain\" in d[\"authentik_public_url\"] and \"gateway_domain\" not in d[\"authentik_public_url\"]
assert \"site.domain\" in d[\"authentik_cookie_domain\"]
assert \"gateway_domain\" in d[\"authentik_external_url\"]'"
check "defaults: the role generates mattermost_client_secret into Vault" \
  "python3 -c 'import yaml; d=yaml.safe_load(open(\"$r/defaults/main.yml\")); assert \"mattermost_client_secret\" in d[\"authentik_secret_keys\"]'"
check "defaults: the Mattermost client id is the fixed string, on by default" \
  "python3 -c 'import yaml; d=yaml.safe_load(open(\"$r/defaults/main.yml\"))
assert d[\"authentik_mattermost_client_id\"]==\"mattermost\" and d[\"authentik_mattermost_name\"]==\"team\"'"

# The consumer role (mattermost) reads the same id and Vault location the authentik role owns.
check "mattermost: the consumer reads the authentik role's client id and Vault key" \
  "python3 -c 'import yaml; a=yaml.safe_load(open(\"$r/defaults/main.yml\")); m=yaml.safe_load(open(\"$PWD/ansible/roles/mattermost/defaults/main.yml\"))
assert m[\"mattermost_oauth_client_id\"]==a[\"authentik_mattermost_client_id\"]
assert m[\"mattermost_oauth_vault_path\"]==\"homelab/identity/authentik\" and m[\"mattermost_oauth_vault_key\"]==\"mattermost_client_secret\"'"

[ "$fail" = 0 ] && echo "PASS: authentik" || echo "FAIL: authentik"
exit "$fail"
