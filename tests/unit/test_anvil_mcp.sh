#!/usr/bin/env bash
# anvil_mcp: anvil's commands served to Hermes over MCP as a separate HTTP service on Hermes'
# docker network. Only the media and read-only commands are exposed, nothing is published to the
# lab, and the Vault token it carries is read-only. Uses documentation-range addresses only.
set -uo pipefail
cd "$(dirname "$0")/../.." || exit 1

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
fail=0
ok() { echo "ok   $1"; }
bad_() { echo "FAIL $1"; fail=1; }
check() { if eval "$2" >/dev/null 2>&1; then ok "$1"; else bad_ "$1"; fi; }

cat >"$tmp/play.yml" <<PLAY
- name: Render anvil_mcp
  hosts: localhost
  gather_facts: false
  vars_files:
    - $PWD/ansible/roles/anvil_mcp/defaults/main.yml
  vars:
    anvil_mcp_token: s3cr3t-read-only-token
    site:
      domain: example.test
      pve: {ip: 192.0.2.10}
      hosts:
        apps: {ip: 192.0.2.121}
  tasks:
    - ansible.builtin.template:
        src: $PWD/ansible/roles/anvil_mcp/templates/docker-compose.yaml.j2
        dest: $tmp/compose.yaml
        mode: "0644"
    - ansible.builtin.template:
        src: $PWD/ansible/roles/anvil_mcp/templates/vault.env.j2
        dest: $tmp/vault.env
        mode: "0600"
PLAY
if ansible-playbook -i localhost, -c local "$tmp/play.yml" >"$tmp/log" 2>&1; then ok "the templates render"; else
  bad_ "the templates render"; cat "$tmp/log"; exit 1; fi

c=$tmp/compose.yaml
check "serves over HTTP on the agent's network, port 8099" "grep -qE '0.0.0.0:8099' '$c'"
check "only the media and read-only commands are exposed" "grep -qE -- '--only.*media' '$c' && ! grep -q 'provision' '$c'"
check "it never publishes a port to the lab" "! grep -qE '^[[:space:]]*ports:' '$c'"
check "it joins Hermes' existing network, not a new one" "grep -q 'name: hermes_default' '$c' && grep -q 'external: true' '$c'"
check "it resolves vault.internal to the gateway" "grep -q 'vault.internal.example.test:192.0.2.121' '$c'"
check "a token change recreates it (hash label, never the token itself)" "grep -q 'anvil_mcp.env_sha' '$c' && ! grep -q 's3cr3t-read-only-token' '$c'"
check "no new privileges" "grep -q 'no-new-privileges:true' '$c'"

e=$tmp/vault.env
check "the env carries the read-only token and the gateway Vault address" \
  "grep -q 's3cr3t-read-only-token' '$e' && grep -q 'HOMELAB_VAULT_ADDR=https://vault.internal.example.test' '$e'"
check "both build and runtime base images are pinned by digest" \
  "[ \$(grep -cE 'anvil_mcp_(builder|runtime)_image:.*@sha256:[a-f0-9]{64}' ansible/roles/anvil_mcp/defaults/main.yml) = 2 ]"

[ "$fail" = 0 ] && echo "PASS: anvil mcp" || echo "FAIL: anvil mcp"
exit "$fail"
