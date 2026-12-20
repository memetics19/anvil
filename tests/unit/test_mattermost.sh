#!/usr/bin/env bash
# Mattermost (role mattermost): rendered with a documentation-range site and fake Vault
# secrets. PostgreSQL is the datasource, the app is published only on the lab address, the
# open server is off, both images are pinned, and no secret reaches the compose file (it
# may reach the root-only env file). Needs no lab.
set -uo pipefail
cd "$(dirname "$0")/../.." || exit 1
command -v ansible-playbook >/dev/null || { echo "FAIL ansible-playbook not found"; exit 1; }

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
fail=0
ok() { echo "ok   $1"; }
bad_() { echo "FAIL $1"; fail=1; }
check() { if eval "$2" >/dev/null 2>&1; then ok "$1"; else bad_ "$1"; fi; }
r=$PWD/ansible/roles/mattermost
fake_db=fakedbpw0123456789abcdef0123456789abcdef

cat >"$tmp/inv.yml" <<'INV'
all:
  children:
    mattermost_servers:
      hosts: {mattermost: {}}
INV
render() { # render <name> <extra vars json>
  cat >"$tmp/play-$1.yml" <<PLAY
- name: Render Mattermost
  hosts: mattermost
  gather_facts: false
  connection: local
  vars_files: [$r/defaults/main.yml]
  vars:
    site:
      domain: example.test
      pve: {ip: 192.0.2.10}
      hosts:
        mattermost: {ip: 192.0.2.140}
    mattermost_secrets:
      db_password: $fake_db
      smtp_password: fakesmtppw0123456789
      oauth_client_id: fakeclientid
      oauth_client_secret: fakeclientsecret0123456789
  tasks:
    - ansible.builtin.template: {src: "$r/templates/docker-compose.yaml.j2", dest: "$tmp/$1-compose.yaml", mode: "0600"}
      delegate_to: localhost
    - ansible.builtin.template: {src: "$r/templates/mattermost.env.j2", dest: "$tmp/$1.env", mode: "0600"}
      delegate_to: localhost
PLAY
  ansible-playbook -i "$tmp/inv.yml" "$tmp/play-$1.yml" -e "$2" >"$tmp/render-$1.log" 2>&1
}
if render base '{}'; then ok "compose and env render"; else bad_ "compose and env render"; cat "$tmp/render-base.log"; exit 1; fi
if render on '{"mattermost_smtp_host": "smtp.example.test", "mattermost_oauth_enabled": true}'; then ok "renders with email and sign-in on"; else bad_ "renders with email and sign-in on"; cat "$tmp/render-on.log"; exit 1; fi
c=$tmp/base-compose.yaml
e=$tmp/base.env
t=$r/tasks/main.yml

# compose
check "both images pinned to a digest" "[ \$(grep -cE '^    image: .+@sha256:[0-9a-f]{64}$' '$c') = 2 ]"
check "published only on the lab address" "grep -qx '      - \"192.0.2.140:8065:8065\"' '$c' && [ \$(grep -c ':8065' '$c') = 1 ] && ! grep -q '0.0.0.0:' '$c'"
check "the database is published nowhere" "! grep -qE '^ +ports:' <(awk '/^  postgres:/{p=1;next} /^  mattermost:/{p=0} p' '$c')"
check "the app waits for a healthy database" "grep -A2 'depends_on:' '$c' | grep -q 'condition: service_healthy' && grep -q 'pg_isready' '$c'"
check "no new privileges on both" "[ \$(grep -cx '      - no-new-privileges:true' '$c') = 2 ]"
check "memory capped on both" "grep -qx '    mem_limit: 2g' '$c' && grep -qx '    mem_limit: 1g' '$c'"
check "settings come from a root-only env file" "grep -qx '      - ./mattermost.env' '$c' && grep -B3 'mattermost.env\"\$' '$t' | grep -q 'src: mattermost.env.j2' && grep -A6 'src: mattermost.env.j2' '$t' | grep -q 'mode: \"0600\"'"
check "no secret in the compose file" "! grep -qE '$fake_db|fakesmtppw|fakeclient' '$c' && ! grep -v '^ *#' '$c' | grep -qE 'POSTGRES_PASSWORD|MM_SQLSETTINGS'"

# env
check "PostgreSQL is the datasource" "grep -qx 'MM_SQLSETTINGS_DRIVERNAME=postgres' '$e' && grep -qx 'MM_SQLSETTINGS_DATASOURCE=postgres://mattermost:$fake_db@postgres:5432/mattermost?sslmode=disable&connect_timeout=10' '$e'"
check "the open server is off" "grep -qx 'MM_TEAMSETTINGS_ENABLEOPENSERVER=false' '$e'"
check "local mode is off" "grep -qx 'MM_SERVICESETTINGS_ENABLELOCALMODE=false' '$e'"
check "site URL from the domain" "grep -qx 'MM_SERVICESETTINGS_SITEURL=https://chat.example.test' '$e'"
check "email off by default" "! grep -q 'MM_EMAILSETTINGS_' '$e'"
check "sign-in through Authentik off by default" "! grep -q 'MM_GITLABSETTINGS_' '$e'"
check "email on when a host is set" "grep -qx 'MM_EMAILSETTINGS_SMTPSERVER=smtp.example.test' '$tmp/on.env' && grep -qx 'MM_EMAILSETTINGS_SMTPPASSWORD=fakesmtppw0123456789' '$tmp/on.env'"
check "sign-in on from the domain and Vault keys" "grep -qx 'MM_GITLABSETTINGS_AUTHENDPOINT=https://auth.example.test/application/o/authorize/' '$tmp/on.env' && grep -qx 'MM_GITLABSETTINGS_ID=fakeclientid' '$tmp/on.env'"
check "no secret in the compose file when on" "! grep -qE 'fakesmtppw|fakeclient|$fake_db' '$tmp/on-compose.yaml'"

# secrets
check "password generated straight into Vault" "grep -q 'openssl rand -hex 24 | tr -d' '$t' && grep -q 'db_password=-' '$t'"
check "every task that holds a secret is no_log" "[ \$(grep -c 'no_log: true' '$t') -ge 4 ]"
check "the env and password files are root-only" "[ \$(grep -c 'mode: \"0600\"' '$t') = 2 ]"
check "data directories belong to the image's user" "grep -q 'owner: \"{{ mattermost_uid }}\"' '$t' && grep -qx 'mattermost_uid: 2000' '$r/defaults/main.yml'"

# backup
check "backup dumps the database and the data, encrypted" "grep -q 'pg_dump' '$r/templates/mattermost-backup.sh.j2' && grep -q 'age -R' '$r/templates/mattermost-backup.sh.j2' && grep -q 'rclone copyto' '$r/templates/mattermost-backup.sh.j2'"
check "backup timer wired" "grep -q 'mattermost-backup.timer' '$r/tasks/backup.yml' && grep -q 'OnCalendar' '$r/templates/mattermost-backup.timer.j2'"

# wiring
check "playbook play with port_guard first" "grep -A6 '^- name: Mattermost' ansible/playbooks/vms.yml | grep -A1 'role: port_guard' | grep -q mattermost"
check "no literal address in the role" "! grep -rnE '([0-9]{1,3}\\.){3}[0-9]{1,3}' '$r'"

[ "$fail" = 0 ] && echo "PASS: mattermost" || echo "FAIL: mattermost"
exit "$fail"
