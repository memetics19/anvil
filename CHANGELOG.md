# Changelog

## [0.38.0](https://github.com/memetics19/anvil/compare/v0.37.0...v0.38.0) (2026-12-12)


### Features

* **cli:** anvil mcp, run anvil's commands as agent tools (plus reboot and upgrade) ([#280](https://github.com/memetics19/anvil/issues/280)) ([3709ff7](https://github.com/memetics19/anvil/commit/3709ff77a46a6247f880b69fd18993dd046bbd28))

## [0.37.0](https://github.com/memetics19/anvil/compare/v0.36.0...v0.37.0) (2026-12-11)


### Features

* **jellyfin:** front via the gateway (internal DNS, homepage), port-guarded ([#278](https://github.com/memetics19/anvil/issues/278)) ([964dede](https://github.com/memetics19/anvil/commit/964dede00d7cfc99a3ecfe948d97bc9fdd729f2e))
* **jellyfin:** media server on ragnarok, VPN-only ([#274](https://github.com/memetics19/anvil/issues/274)) ([1edf73a](https://github.com/memetics19/anvil/commit/1edf73af5a233c6845419195ddd1aa79cdb8b70b))


### Bug Fixes

* **caddy:** exempt Vaultwarden (pass) from Anubis so Bitwarden clients work ([#272](https://github.com/memetics19/anvil/issues/272)) ([47019ce](https://github.com/memetics19/anvil/commit/47019ce736ed3df5e877e14cc0f9c313da801dd8))
* **iptv:** stop mpegts.js padding audio gaps (A/V desync) ([#275](https://github.com/memetics19/anvil/issues/275)) ([5bc8e17](https://github.com/memetics19/anvil/commit/5bc8e178c6cf7df71663835d4b833450a70d6a9c))
* **port_guard:** let anvil media reach ragnarok's arr ports over the VPN ([#277](https://github.com/memetics19/anvil/issues/277)) ([1d3f9e9](https://github.com/memetics19/anvil/commit/1d3f9e9f9bcc08be134de6fb153c9b2bd472231d))

## [0.36.0](https://github.com/memetics19/anvil/compare/v0.35.0...v0.36.0) (2026-11-26)


### Features

* **frigate:** ONVIF PTZ for the Tapo cameras ([#271](https://github.com/memetics19/anvil/issues/271)) ([d64ffa8](https://github.com/memetics19/anvil/commit/d64ffa83bf095fd13ade0a790806b6b16830f4e3))

## [0.35.0](https://github.com/memetics19/anvil/compare/v0.34.0...v0.35.0) (2026-11-22)


### Features

* **caddy:** publish the pass route publicly behind Anubis ([#261](https://github.com/memetics19/anvil/issues/261)) ([6ff1c52](https://github.com/memetics19/anvil/commit/6ff1c527e392628c7eb1ac6ddabce9c8d6980723))
* **homeassistant:** local-first smart-home hub on the assistant VM ([#258](https://github.com/memetics19/anvil/issues/258)) ([60991b2](https://github.com/memetics19/anvil/commit/60991b21c6ac524ccb591427c5e4bfeb73432f2c))
* **media:** anvil media unstick clears stalled downloads ([#262](https://github.com/memetics19/anvil/issues/262)) ([5e3a374](https://github.com/memetics19/anvil/commit/5e3a3749fabeaeabc4670eea15de7b6e5f34455b))


### Bug Fixes

* **backup:** terraform init before the state pull ([#266](https://github.com/memetics19/anvil/issues/266)) ([ca12b95](https://github.com/memetics19/anvil/commit/ca12b952d72274c4bbdc968f94d3c1c2b8a90264))
* **hermes:** Switchy's address cache keeps the container user's ownership ([#264](https://github.com/memetics19/anvil/issues/264)) ([50ba39f](https://github.com/memetics19/anvil/commit/50ba39f3ab7505e3cb1048da5668de69afad4b76))
* **media:** get --season monitors the series and season, not only episodes ([#267](https://github.com/memetics19/anvil/issues/267)) ([b222937](https://github.com/memetics19/anvil/commit/b222937ada7858ddb3eb2979a0359003382f31ae))

## [0.34.0](https://github.com/memetics19/anvil/compare/v0.33.0...v0.34.0) (2026-11-21)


### Features

* **hermes:** the operator's assistant on WhatsApp ([#257](https://github.com/memetics19/anvil/issues/257)) ([331e244](https://github.com/memetics19/anvil/commit/331e244c8ec4304d1626eea3fb03d2f377716311))
* **monitoring:** lab map, the whole lab as a live diagram ([#252](https://github.com/memetics19/anvil/issues/252)) ([43515f7](https://github.com/memetics19/anvil/commit/43515f7b2e075a2778b94666fbc4e0e0b5403f6f))
* **monitoring:** NetBird dashboard for the self-hosted server ([#249](https://github.com/memetics19/anvil/issues/249)) ([672528e](https://github.com/memetics19/anvil/commit/672528e2f82d214a5ed6dbcbf19f52689bb25ae5))
* **monitoring:** uptime calendar, 90 days at a glance ([#251](https://github.com/memetics19/anvil/issues/251)) ([ce15474](https://github.com/memetics19/anvil/commit/ce1547400082c17ae7e764508200ffb76c88c008))
* **security:** GeoIP in Caddy, the public port in Wazuh, and an attack map ([#253](https://github.com/memetics19/anvil/issues/253)) ([b0a014e](https://github.com/memetics19/anvil/commit/b0a014ea420fab816bcb3d7b59b1972c4a4bc1c4))
* **terraform:** the assistant VM on the second node ([#255](https://github.com/memetics19/anvil/issues/255)) ([7222a38](https://github.com/memetics19/anvil/commit/7222a3890475bdf22fcc1c51331a0648e3d7d06d))
* **watchers:** GPU prices and Yakshagana shows in Bengaluru to Gotify ([#256](https://github.com/memetics19/anvil/issues/256)) ([3f73dd1](https://github.com/memetics19/anvil/commit/3f73dd1026b462d6c82aab02163f7954d74d147d))


### Bug Fixes

* **enclave:** no egress at all for Vaultwarden without an SMTP login ([#254](https://github.com/memetics19/anvil/issues/254)) ([6318072](https://github.com/memetics19/anvil/commit/6318072b4b5f5e3e06e5b9918dc55bcef500b6f9))

## [0.33.0](https://github.com/memetics19/anvil/compare/v0.32.0...v0.33.0) (2026-11-20)


### Features

* **monitoring:** hourly internet speed test ([#245](https://github.com/memetics19/anvil/issues/245)) ([cf9fa42](https://github.com/memetics19/anvil/commit/cf9fa4250cda367af5c693097b0b4ff000e33bcc))
* **monitoring:** SLA dashboard for every service, on the home page too ([#246](https://github.com/memetics19/anvil/issues/246)) ([e34e23d](https://github.com/memetics19/anvil/commit/e34e23d31c4cf94f5185b94702ad535a7ddb1c68))
* **netbird:** self-hosted server reachable without Cloudflare, with policies ([#247](https://github.com/memetics19/anvil/issues/247)) ([c91dfa1](https://github.com/memetics19/anvil/commit/c91dfa19d24629319934d57b194359a1c8ea9cd6))
* **tetragon:** runtime security in the kernel, in audit, into Wazuh ([#243](https://github.com/memetics19/anvil/issues/243)) ([84a6449](https://github.com/memetics19/anvil/commit/84a6449c56232fbc0bf72fc0db0b94ca5d19df19))


### Bug Fixes

* **security:** build the CLI with Go 1.27.4 and Caddy with Go 1.26.11 (CVE-2026-97054) ([#248](https://github.com/memetics19/anvil/issues/248)) ([28e2b31](https://github.com/memetics19/anvil/commit/28e2b31c1fb648f160c704111b8c433ecd290550))
* **wazuh_agent, pve_lab_route:** agents on every host ([#242](https://github.com/memetics19/anvil/issues/242)) ([b020c23](https://github.com/memetics19/anvil/commit/b020c233bbec7a1e8c394a8dab93e89dadf7eceb))

## [0.32.0](https://github.com/memetics19/anvil/compare/v0.31.0...v0.32.0) (2026-11-16)


### Features

* **arr_stack:** Bazarr times every subtitle to the audio ([#239](https://github.com/memetics19/anvil/issues/239)) ([47e2305](https://github.com/memetics19/anvil/commit/47e23052b665c7b89631faafc2ae733400653a7d))
* **caddy:** Anubis in front of the gateway's routes ([#227](https://github.com/memetics19/anvil/issues/227)) ([47debe3](https://github.com/memetics19/anvil/commit/47debe35d887d8ee4637d79f5c64a50a01be1dca))
* **cli:** anvil media delete ([#235](https://github.com/memetics19/anvil/issues/235)) ([9868912](https://github.com/memetics19/anvil/commit/9868912cc2e77b81fd78c3de690787b57a68dcde))
* **dispatcharr:** Dispatcharr on its own VM on pve2 ([#236](https://github.com/memetics19/anvil/issues/236)) ([8c6473e](https://github.com/memetics19/anvil/commit/8c6473e0f748231a6144bf04053b6b2a6b441c16))
* **monitoring:** SMART disk health dashboard and alerts ([#237](https://github.com/memetics19/anvil/issues/237)) ([f2ccb1a](https://github.com/memetics19/anvil/commit/f2ccb1a28e0869ded46602817c07f26bf014b029))
* **netbird_server, pve_network:** live TV away from home over NetBird ([#232](https://github.com/memetics19/anvil/issues/232)) ([bef4aac](https://github.com/memetics19/anvil/commit/bef4aac7ec099c9ccb1defef87acffba4d0e1b23))
* Pinchflat on ragnarok and anvil youtube ([#238](https://github.com/memetics19/anvil/issues/238)) ([e72194d](https://github.com/memetics19/anvil/commit/e72194db20910610782af22c3edd3eee4dc12757))


### Bug Fixes

* **iptv:** one playlist Android TV players can play ([#234](https://github.com/memetics19/anvil/issues/234)) ([ff307d2](https://github.com/memetics19/anvil/commit/ff307d28e3d08298092cfb95a7fa6daa5f8c1d6d))
* **monitoring:** vmagent and blackbox read their configs from mounted folders ([#231](https://github.com/memetics19/anvil/issues/231)) ([c885058](https://github.com/memetics19/anvil/commit/c885058932315784677f7c0ca1c90d1b256b87ad))

## [0.31.0](https://github.com/memetics19/anvil/compare/v0.30.0...v0.31.0) (2026-11-07)


### Features

* **monitoring:** an Internet dashboard in plain terms ([#229](https://github.com/memetics19/anvil/issues/229)) ([530dc85](https://github.com/memetics19/anvil/commit/530dc85429c0721508c57a586de78e89cf2882d6))
* **pihole, monitoring:** Pi-hole dashboard and alerts ([#228](https://github.com/memetics19/anvil/issues/228)) ([38e251e](https://github.com/memetics19/anvil/commit/38e251ecf7046c399bb574842861deb6ad8fbf0f))

## [0.30.0](https://github.com/memetics19/anvil/compare/v0.29.4...v0.30.0) (2026-11-05)


### Features

* **monitoring:** Frigate dashboard and alerts ([#221](https://github.com/memetics19/anvil/issues/221)) ([1e21019](https://github.com/memetics19/anvil/commit/1e2101908c78ffab6bd4f193e6d943ab66c30729))
* **monitoring:** Lab dashboard, the whole homelab on one page ([#225](https://github.com/memetics19/anvil/issues/225)) ([1da4fee](https://github.com/memetics19/anvil/commit/1da4fee891de8f138907536e55460b0f7213b055))


### Bug Fixes

* **canary:** quiet the tripwire, and start its fake MySQL ([#220](https://github.com/memetics19/anvil/issues/220)) ([fbb5912](https://github.com/memetics19/anvil/commit/fbb5912d66fac53a74c7a664e72de535a2fa1d33))

## [0.29.4](https://github.com/memetics19/anvil/compare/v0.29.3...v0.29.4) (2026-11-05)


### Bug Fixes

* **inventory:** the monitoring VM can scrape node_exporter on apps ([#218](https://github.com/memetics19/anvil/issues/218)) ([e7e867a](https://github.com/memetics19/anvil/commit/e7e867a124b7eaedf74155ea998db0ec22cf0f70))
* **monitoring:** Alertmanager serves its API at the root ([#217](https://github.com/memetics19/anvil/issues/217)) ([d6ab4ea](https://github.com/memetics19/anvil/commit/d6ab4ea7edf8ebe0a22dd3ffe138b5ba7d3d1160))

## [0.29.3](https://github.com/memetics19/anvil/compare/v0.29.2...v0.29.3) (2026-11-05)


### Bug Fixes

* **monitoring:** Grafana reaches Authentik through the gateway ([#215](https://github.com/memetics19/anvil/issues/215)) ([d18200a](https://github.com/memetics19/anvil/commit/d18200a86808995443f5588ea64c1a119ab33865))
* **wazuh_server, compose_project:** the dry run on a new VM works ([#212](https://github.com/memetics19/anvil/issues/212)) ([b19258c](https://github.com/memetics19/anvil/commit/b19258cf96d75dfab99b79625c9d46ba8c2bb014))
* **wazuh_server:** the indexer and dashboard can read their password files ([#214](https://github.com/memetics19/anvil/issues/214)) ([badd314](https://github.com/memetics19/anvil/commit/badd314834c0300715612cab6cc8cd9d5b04d3bc))

## [0.29.2](https://github.com/memetics19/anvil/compare/v0.29.1...v0.29.2) (2026-11-05)


### Bug Fixes

* **authentik:** retry the blueprint apply when Postgres picks it in a deadlock ([#207](https://github.com/memetics19/anvil/issues/207)) ([0780590](https://github.com/memetics19/anvil/commit/0780590961a3a91edb520d0f0b557a8930c61ad5))
* **canary, wazuh_agent:** skip the restart handlers in check mode ([#211](https://github.com/memetics19/anvil/issues/211)) ([32439d9](https://github.com/memetics19/anvil/commit/32439d90377af9baeab834cb37c877454c0f7af0))
* **inventory:** canary, wazuh and monitoring log in as ubuntu ([#208](https://github.com/memetics19/anvil/issues/208)) ([52ea51b](https://github.com/memetics19/anvil/commit/52ea51b2df931967551475be92dca73ecceacbd8))

## [0.29.1](https://github.com/memetics19/anvil/compare/v0.29.0...v0.29.1) (2026-11-05)


### Bug Fixes

* **authentik:** Postgres gets 512 MB, it was killed applying a blueprint ([#205](https://github.com/memetics19/anvil/issues/205)) ([8b7cdb4](https://github.com/memetics19/anvil/commit/8b7cdb4d0e8134167c4cf0994557644b8b853f68))

## [0.29.0](https://github.com/memetics19/anvil/compare/v0.28.0...v0.29.0) (2026-11-05)


### Features

* **canary:** an OpenCanary tripwire that alerts on ntfy ([#194](https://github.com/memetics19/anvil/issues/194)) ([591a190](https://github.com/memetics19/anvil/commit/591a190d86180bf04d15e79d2a6b1704a0fc59a2))
* **monitoring:** Grafana, alerts, Wazuh and the internet line, one pane of glass ([#201](https://github.com/memetics19/anvil/issues/201)) ([51e8363](https://github.com/memetics19/anvil/commit/51e83639670afd022e9fba8efb24a63a8ae870ff))
* **pve:** repositories by release, and the Proxmox VE 9 runbook ([#193](https://github.com/memetics19/anvil/issues/193)) ([3696c68](https://github.com/memetics19/anvil/commit/3696c68990266b5a77005deb6c89b9a298efea68))
* **wazuh:** the Wazuh server on its own VM ([#195](https://github.com/memetics19/anvil/issues/195)) ([17034ae](https://github.com/memetics19/anvil/commit/17034ae5ab609abfe7eb9a4c3911418d8857a56e))


### Bug Fixes

* **pihole:** a check run counts pending deny regexes as a change ([#199](https://github.com/memetics19/anvil/issues/199)) ([6e47e8d](https://github.com/memetics19/anvil/commit/6e47e8d6ac2f3cb9bf2c2526a7e190c37ca5e62a))
* **smb:** a read-only user for VLC on Android ([#200](https://github.com/memetics19/anvil/issues/200)) ([b35c383](https://github.com/memetics19/anvil/commit/b35c3835461df63ebacd526320b243735017b0fa))

## [0.28.0](https://github.com/memetics19/anvil/compare/v0.27.1...v0.28.0) (2026-11-04)


### Features

* **cameras:** a network wall, the cameras reach nothing outside ([#198](https://github.com/memetics19/anvil/issues/198)) ([b3af60b](https://github.com/memetics19/anvil/commit/b3af60b504f0373c0615ce227ce87d78428145dd))
* **hardening:** no msr, no rpcbind on the nodes, security updates on the nodes ([#189](https://github.com/memetics19/anvil/issues/189)) ([57ab841](https://github.com/memetics19/anvil/commit/57ab841617c4b4a550051710d5adcfece47ddccd))
* **pihole:** block TP-Link's cloud, the cameras stay local ([#197](https://github.com/memetics19/anvil/issues/197)) ([928fefc](https://github.com/memetics19/anvil/commit/928fefc4a1dbb1a6d52d26d7e6f8382088b17c40))
* **ssh:** SSH by key only on every VM and Proxmox node ([#188](https://github.com/memetics19/anvil/issues/188)) ([4b58d06](https://github.com/memetics19/anvil/commit/4b58d06908e05707c67fba6a6c993ce782c1dafc))
* **wazuh:** agents on every VM and Proxmox node ([#196](https://github.com/memetics19/anvil/issues/196)) ([daeff61](https://github.com/memetics19/anvil/commit/daeff617442cc2b40dc9676c1ba1e2cc9830f330))


### Bug Fixes

* **frigate:** not privileged ([#190](https://github.com/memetics19/anvil/issues/190)) ([861a90b](https://github.com/memetics19/anvil/commit/861a90b2a9bb4756c3261522d121ddb175ea45f0))
* **media:** NFS and SMB over the VPN through either routing peer ([#185](https://github.com/memetics19/anvil/issues/185)) ([3f65310](https://github.com/memetics19/anvil/commit/3f653106a46c388680e1fbbe755be4226b47b031))

## [0.27.1](https://github.com/memetics19/anvil/compare/v0.27.0...v0.27.1) (2026-11-02)


### Bug Fixes

* **port_guard:** check the gateway only on ports something listens on ([#183](https://github.com/memetics19/anvil/issues/183)) ([b68060a](https://github.com/memetics19/anvil/commit/b68060aea57ed71e9dd5894b068aff83666d7bf5))

## [0.27.0](https://github.com/memetics19/anvil/compare/v0.26.0...v0.27.0) (2026-11-02)


### Features

* **arr:** Bazarr for subtitles, set up as code ([#180](https://github.com/memetics19/anvil/issues/180)) ([4656428](https://github.com/memetics19/anvil/commit/46564284e74af5aa3b7cefca4b933cd945617c85))


### Bug Fixes

* **arr:** --tags arr no longer runs the API key rotation ([#181](https://github.com/memetics19/anvil/issues/181)) ([214b9a6](https://github.com/memetics19/anvil/commit/214b9a6822e9a4fd954746518f55e826b82babb0))
* **pihole:** update Pi-hole to 2026.10.1 ([#179](https://github.com/memetics19/anvil/issues/179)) ([0659f97](https://github.com/memetics19/anvil/commit/0659f97f1f585072b4df5fdd0497cde6ef1bfdd8))

## [0.26.0](https://github.com/memetics19/anvil/compare/v0.25.2...v0.26.0) (2026-11-01)


### Features

* **media:** the wider search for movies, and the policy profile before a search ([#176](https://github.com/memetics19/anvil/issues/176)) ([40ec5f4](https://github.com/memetics19/anvil/commit/40ec5f46ca3af1f220f2466f9f107af39e5fdf3f))
* **pihole:** DNS over TLS from Unbound to Quad9 and Cloudflare ([#177](https://github.com/memetics19/anvil/issues/177)) ([bc9183f](https://github.com/memetics19/anvil/commit/bc9183f3981152ebe9d2384d9f64202586ba8478))


### Bug Fixes

* **arr:** Nyaa on a mirror, and Radarr's old Jackett indexers off ([#175](https://github.com/memetics19/anvil/issues/175)) ([9b7e44e](https://github.com/memetics19/anvil/commit/9b7e44e7e709595bc1b4e3b8cee13c8d3595e376))

## [0.25.2](https://github.com/memetics19/anvil/compare/v0.25.1...v0.25.2) (2026-10-31)


### Bug Fixes

* **smb_media:** admit the VPN's routing peer, NetBird masquerades the lab route ([#173](https://github.com/memetics19/anvil/issues/173)) ([680db12](https://github.com/memetics19/anvil/commit/680db12e6f4ebb3d90fcb1ca5bdd04cebfe6948b))

## [0.25.1](https://github.com/memetics19/anvil/compare/v0.25.0...v0.25.1) (2026-10-31)


### Bug Fixes

* **smb_media:** let the operator's NetBird peers open the shares ([#171](https://github.com/memetics19/anvil/issues/171)) ([fb6eaa0](https://github.com/memetics19/anvil/commit/fb6eaa03bf648a81b6c25fd0d5acf026488c1444))

## [0.25.0](https://github.com/memetics19/anvil/compare/v0.24.0...v0.25.0) (2026-10-31)


### Features

* **frigate:** more cameras from the site dict ([#170](https://github.com/memetics19/anvil/issues/170)) ([55492b9](https://github.com/memetics19/anvil/commit/55492b9bceb33b0f3cc6e3d6eaf5a2bd680cf4ae))


### Bug Fixes

* **tests:** read command output in full before matching it in the converge test ([#168](https://github.com/memetics19/anvil/issues/168)) ([8e53dca](https://github.com/memetics19/anvil/commit/8e53dca7d5ec142bbec960780cb8adbfb8ca395b))

## [0.24.0](https://github.com/memetics19/anvil/compare/v0.23.1...v0.24.0) (2026-10-31)


### Features

* **arr:** Prowlarr's indexers as code, plus Knaben and 1337x ([#164](https://github.com/memetics19/anvil/issues/164)) ([2cf2a47](https://github.com/memetics19/anvil/commit/2cf2a477d9b9da081f0d831cca94fe411fd176d5))
* **pihole:** strict ad blocking lists ([#166](https://github.com/memetics19/anvil/issues/166)) ([0aab61c](https://github.com/memetics19/anvil/commit/0aab61c455fa6e6256c991dda2f9deb8b1f4b83c))


### Bug Fixes

* **media:** a wider season search when Sonarr finds nothing it takes ([#165](https://github.com/memetics19/anvil/issues/165)) ([6ca68f3](https://github.com/memetics19/anvil/commit/6ca68f37ff707f6e9a3471bbc3879c3e478f6d1a))

## [0.23.1](https://github.com/memetics19/anvil/compare/v0.23.0...v0.23.1) (2026-10-30)


### Bug Fixes

* **enclave:** clear a failed fwupd timer after masking it ([#160](https://github.com/memetics19/anvil/issues/160)) ([be580d7](https://github.com/memetics19/anvil/commit/be580d789c4dac14401602a04d9648998aacf287))
* **security:** drop IPv4 TCP with IP options on every host (CVE-2026-98432) ([#161](https://github.com/memetics19/anvil/issues/161)) ([f38ab66](https://github.com/memetics19/anvil/commit/f38ab6627f1aa1671305c9207e4d81462c94fd7d))

## [0.23.0](https://github.com/memetics19/anvil/compare/v0.22.0...v0.23.0) (2026-10-30)


### Features

* **cli:** anvil test, and smoke tests after an apply and every night ([#159](https://github.com/memetics19/anvil/issues/159)) ([780eebe](https://github.com/memetics19/anvil/commit/780eebe4af978c295d349803e8004aed7c744af0))


### Bug Fixes

* **enclave:** stop fwupd's metadata refresh, it needs the internet ([#157](https://github.com/memetics19/anvil/issues/157)) ([b841864](https://github.com/memetics19/anvil/commit/b841864c82852c29ca0c914e2ddcee4ecbcb55e8))

## [0.22.0](https://github.com/memetics19/anvil/compare/v0.21.0...v0.22.0) (2026-10-30)


### Features

* **node_exporter:** upgrade to 1.12.1, lab address only, on every host ([#151](https://github.com/memetics19/anvil/issues/151)) ([8431a6d](https://github.com/memetics19/anvil/commit/8431a6d703464d235e306ed3f669ec656b70881d))

## [0.21.0](https://github.com/memetics19/anvil/compare/v0.20.0...v0.21.0) (2026-10-30)


### Features

* **arr_stack:** prefer 1080p, take 4K only when no 1080p exists ([#147](https://github.com/memetics19/anvil/issues/147)) ([f77c9ac](https://github.com/memetics19/anvil/commit/f77c9ac3ee227d4b1b534b87aba2fa38d928f5a1))

## [0.20.0](https://github.com/memetics19/anvil/compare/v0.19.0...v0.20.0) (2026-10-30)


### Features

* stream media to home devices (home address + SMB share) ([#144](https://github.com/memetics19/anvil/issues/144)) ([df5f4db](https://github.com/memetics19/anvil/commit/df5f4db005b74e1b716b67040c4cdab1255184da))


### Bug Fixes

* **llm:** let the first admin account be created behind the gateway SSO ([#143](https://github.com/memetics19/anvil/issues/143)) ([506f10b](https://github.com/memetics19/anvil/commit/506f10bbc8fae8e893b4f2add1b9c867923574ad))
* **media:** wait for Sonarr to load episodes before searching a season ([#142](https://github.com/memetics19/anvil/issues/142)) ([b143779](https://github.com/memetics19/anvil/commit/b143779ab97b5c930ca1dca6a9facd197a4c57f5))

## [0.19.0](https://github.com/memetics19/anvil/compare/v0.18.0...v0.19.0) (2026-10-29)


### Features

* **media:** anvil media get asks which season of a series ([#139](https://github.com/memetics19/anvil/issues/139)) ([5566499](https://github.com/memetics19/anvil/commit/5566499022db891e1addfbe07fe8651cb896de73))

## [0.18.0](https://github.com/memetics19/anvil/compare/v0.17.0...v0.18.0) (2026-10-29)


### Features

* **authentik:** app tiles for every gateway service, and the Ceph SAML app ([#131](https://github.com/memetics19/anvil/issues/131)) ([8d81873](https://github.com/memetics19/anvil/commit/8d81873c6ea289592d7b5190d5f6a9db37e73298))
* **proxmox:** Ceph dashboard login through Authentik ([#132](https://github.com/memetics19/anvil/issues/132)) ([7cd070c](https://github.com/memetics19/anvil/commit/7cd070ce9765535bc56e7fac34139f87897fbcf1))

## [0.17.0](https://github.com/memetics19/anvil/compare/v0.16.0...v0.17.0) (2026-10-29)


### Features

* **nfs_media:** stream the library on the LAN for VLC, no NetBird needed ([#136](https://github.com/memetics19/anvil/issues/136)) ([f5f54ad](https://github.com/memetics19/anvil/commit/f5f54ad0bc827fcd832a0e16f62219868b4d56f2))


### Bug Fixes

* **media:** anvil media reaches the arr API directly, not through the SSO gateway ([#135](https://github.com/memetics19/anvil/issues/135)) ([82bcbe6](https://github.com/memetics19/anvil/commit/82bcbe66c46715ccf41af76419ee62de5fcf0855))

## [0.16.0](https://github.com/memetics19/anvil/compare/v0.15.0...v0.16.0) (2026-10-29)


### Features

* **llm:** a local language model VM (Ollama + Open WebUI) ([#133](https://github.com/memetics19/anvil/issues/133)) ([5976293](https://github.com/memetics19/anvil/commit/59762933a4ca861f9fb3190c3e49349d46b20e9b))

## [0.15.0](https://github.com/memetics19/anvil/compare/v0.14.0...v0.15.0) (2026-10-29)


### Features

* ARR app logins off behind single sign-on, with a port guard ([#128](https://github.com/memetics19/anvil/issues/128)) ([3922f4d](https://github.com/memetics19/anvil/commit/3922f4dc7a1b82afab67cba5cb01f51e58877035))
* **authentik:** require a second factor on every login ([#129](https://github.com/memetics19/anvil/issues/129)) ([f8b397d](https://github.com/memetics19/anvil/commit/f8b397df7f6699c0d1535f35b16d1fc3404100fc))


### Bug Fixes

* **authentik:** let the Proxmox client use the login code flow ([#127](https://github.com/memetics19/anvil/issues/127)) ([5dc9b0f](https://github.com/memetics19/anvil/commit/5dc9b0f68a2dc8592777b2f8eaebeab21ae9072d))

## [0.14.0](https://github.com/memetics19/anvil/compare/v0.13.2...v0.14.0) (2026-10-29)


### Features

* **authentik:** single sign-on as code with a blueprint ([#123](https://github.com/memetics19/anvil/issues/123)) ([82d92ab](https://github.com/memetics19/anvil/commit/82d92abbcc5736ad0e38789ba78326cf26148a12))
* **caddy:** single sign-on in front of the gateway's apps ([#124](https://github.com/memetics19/anvil/issues/124)) ([2ab848a](https://github.com/memetics19/anvil/commit/2ab848a5e367efe73f40ffeadfca87a231adfd37))
* **proxmox:** single sign-on realm through Authentik ([#125](https://github.com/memetics19/anvil/issues/125)) ([cadc6e6](https://github.com/memetics19/anvil/commit/cadc6e6a1c73d098caa89ecbeeca461e23f0c2bd))

## [0.13.2](https://github.com/memetics19/anvil/compare/v0.13.1...v0.13.2) (2026-10-28)


### Bug Fixes

* VMs keep their SSH host keys after a host reboot ([#121](https://github.com/memetics19/anvil/issues/121)) ([01a5f2f](https://github.com/memetics19/anvil/commit/01a5f2f02539e61f245ff8c247255047c0e267d6))

## [0.13.1](https://github.com/memetics19/anvil/compare/v0.13.0...v0.13.1) (2026-10-28)


### Bug Fixes

* **terraform:** refuse a two-NIC VM whose NICs share one MAC ([#118](https://github.com/memetics19/anvil/issues/118)) ([da489da](https://github.com/memetics19/anvil/commit/da489da2085b04c76d0885d929d3c2b323d093a3))

## [0.13.0](https://github.com/memetics19/anvil/compare/v0.12.0...v0.13.0) (2026-10-28)


### Features

* **authentik:** nightly encrypted backups of the Authentik database ([#114](https://github.com/memetics19/anvil/issues/114)) ([49eb517](https://github.com/memetics19/anvil/commit/49eb517e7bc1cec0f954488943a8fa844dd6f413))
* **authentik:** nightly encrypted backups of the Authentik database ([#116](https://github.com/memetics19/anvil/issues/116)) ([c73efff](https://github.com/memetics19/anvil/commit/c73efff21200c5222df40be2f9fa5cdb4f356a4e))

## [0.12.0](https://github.com/memetics19/anvil/compare/v0.11.0...v0.12.0) (2026-10-28)


### Features

* **authentik:** single sign-on on the identity VM ([#111](https://github.com/memetics19/anvil/issues/111)) ([77a18c3](https://github.com/memetics19/anvil/commit/77a18c3195e1e323aae0d0e84eb64b6641ad64d7))
* **terraform:** an identity VM on the second Proxmox node ([#108](https://github.com/memetics19/anvil/issues/108)) ([c8beabe](https://github.com/memetics19/anvil/commit/c8beabeef1ef6d523b348ffa7ca752f3a7b87ecd))

## [0.11.0](https://github.com/memetics19/anvil/compare/v0.10.2...v0.11.0) (2026-10-28)


### Features

* **frigate_stack:** build the camera stream URL from its address and login ([#105](https://github.com/memetics19/anvil/issues/105)) ([97e5c1f](https://github.com/memetics19/anvil/commit/97e5c1f83da8055e93da31b1019f76efbba7ec1b))

## [0.10.2](https://github.com/memetics19/anvil/compare/v0.10.1...v0.10.2) (2026-10-28)


### Bug Fixes

* **security:** bump Filestash to the 2026-10-28 build (1 fixable CVE) ([#101](https://github.com/memetics19/anvil/issues/101)) ([8c2eb8a](https://github.com/memetics19/anvil/commit/8c2eb8ad7f73d8f1e109193f1f899e704e205713))
* **security:** one code scanning category per image, fixable CVEs only ([#102](https://github.com/memetics19/anvil/issues/102)) ([0ae1048](https://github.com/memetics19/anvil/commit/0ae104886695ad0ab543184c18641e64ef982915))

## [0.10.1](https://github.com/memetics19/anvil/compare/v0.10.0...v0.10.1) (2026-10-28)


### Bug Fixes

* **security:** bump Docmost to 0.97.0 (163 fixable CVEs) ([#94](https://github.com/memetics19/anvil/issues/94)) ([2ec7f5e](https://github.com/memetics19/anvil/commit/2ec7f5e07adfe6e4316dcd5d69fd6cbd9bddcad0))
* **security:** bump Gotify to 3.1.1 (34 fixable CVEs) ([#92](https://github.com/memetics19/anvil/issues/92)) ([51f072a](https://github.com/memetics19/anvil/commit/51f072aa41516059b299a3a9c0f15346e579c25a))
* **security:** bump Homepage to v2.7.0 (11 fixable CVEs) ([#98](https://github.com/memetics19/anvil/issues/98)) ([90b5ac8](https://github.com/memetics19/anvil/commit/90b5ac8d97e6c03ed5b4296eb13c5224137844e1))
* **security:** bump mkdocs-material to 9.8.0 (158 fixable CVEs) ([#100](https://github.com/memetics19/anvil/issues/100)) ([5e125a9](https://github.com/memetics19/anvil/commit/5e125a9e2e07f88e101fa7f80eae1c706258023f))
* **security:** bump NetBird server to 0.81.5 and dashboard to v2.96.0 (80 fixable CVEs) ([#97](https://github.com/memetics19/anvil/issues/97)) ([0607fc2](https://github.com/memetics19/anvil/commit/0607fc249e20b8c6f845246d0abef4538ad3441a))
* **zfs_pools:** --wipe takes several pools, comma separated ([#93](https://github.com/memetics19/anvil/issues/93)) ([00212f6](https://github.com/memetics19/anvil/commit/00212f6a7e1a2e666c00ef2349518e19e55eb66e))

## [0.10.0](https://github.com/memetics19/anvil/compare/v0.9.0...v0.10.0) (2026-10-28)


### Features

* anvil apply cluster joins a provisioned server to the Proxmox cluster ([#85](https://github.com/memetics19/anvil/issues/85)) ([badb5ff](https://github.com/memetics19/anvil/commit/badb5ff37b0d2fcf57ceca7480f740c71c6b701d))
* **homepage,caddy:** pve2 on the gateway and the dashboard ([#86](https://github.com/memetics19/anvil/issues/86)) ([acd846e](https://github.com/memetics19/anvil/commit/acd846e5f9e035077c540520a3a6586011f66da6))


### Bug Fixes

* **docs:** the anvil picture on the docs site ([#90](https://github.com/memetics19/anvil/issues/90)) ([1ae2a28](https://github.com/memetics19/anvil/commit/1ae2a28527819f6153b94324307028b87b530a3a))
* **security:** bump eclipse-mosquitto to 2.0.22 (101 fixable CVEs) ([#84](https://github.com/memetics19/anvil/issues/84)) ([635b1e5](https://github.com/memetics19/anvil/commit/635b1e5243f05442e76e39e21f1e5bdf3b4a67c0))
* **security:** bump frigate-notify to v0.5.4 (19 fixable CVEs) ([#89](https://github.com/memetics19/anvil/issues/89)) ([bb62ca6](https://github.com/memetics19/anvil/commit/bb62ca6e675b2075cfe42e66920e3068b657fdd4))
* **security:** bump patched Caddy modules x/net, go-jose and chi (4 fixable CVEs) ([#83](https://github.com/memetics19/anvil/issues/83)) ([2fa0ffa](https://github.com/memetics19/anvil/commit/2fa0ffa2ae4c6612b56f015e41674a1e63dd268d))

## [0.9.0](https://github.com/memetics19/anvil/compare/v0.8.1...v0.9.0) (2026-10-28)


### Features

* **arr_stack:** the quality policy as code, 1080p and up ([#78](https://github.com/memetics19/anvil/issues/78)) ([cb63a90](https://github.com/memetics19/anvil/commit/cb63a908173789a32d6ac199a0e222b5494622da))
* **network_switch:** DHCP snooping, so only real DHCP servers answer ([#80](https://github.com/memetics19/anvil/issues/80)) ([3001f4c](https://github.com/memetics19/anvil/commit/3001f4c482cce5488c160ee9952391c34597b5e8))

## [0.8.1](https://github.com/memetics19/anvil/compare/v0.8.0...v0.8.1) (2026-10-27)


### Bug Fixes

* **provision:** two fixes from the first real install run ([#76](https://github.com/memetics19/anvil/issues/76)) ([93778b2](https://github.com/memetics19/anvil/commit/93778b2e269c58ddf8eac4a40f2a47327094f410))

## [0.8.0](https://github.com/memetics19/anvil/compare/v0.7.0...v0.8.0) (2026-10-27)


### Features

* anvil pools creates the ZFS data pools of a provisioned host ([#71](https://github.com/memetics19/anvil/issues/71)) ([c8ecd17](https://github.com/memetics19/anvil/commit/c8ecd1715f15400791645bcfd35b480de0c050aa))
* **provision:** power off the target and set Dell disks to Non-RAID ([#74](https://github.com/memetics19/anvil/issues/74)) ([6b16603](https://github.com/memetics19/anvil/commit/6b166031a40003e86dfb81b0bc84ec7712c5f252))

## [0.7.0](https://github.com/memetics19/anvil/compare/v0.6.4...v0.7.0) (2026-10-25)


### Features

* anvil rotate gives Radarr, Sonarr and Prowlarr new API keys ([#63](https://github.com/memetics19/anvil/issues/63)) ([57538cc](https://github.com/memetics19/anvil/commit/57538cc33c5dc7ff9abc769b3cf4d185df58b192))
* **cli:** anvil doctor --fix removes lab routes that hide the VPN ([#59](https://github.com/memetics19/anvil/issues/59)) ([879ec2b](https://github.com/memetics19/anvil/commit/879ec2bbac4c782518336967f1d89962a5a4531a))
* **cli:** anvil drift, the nightly check with a push to ntfy ([#64](https://github.com/memetics19/anvil/issues/64)) ([d5caab1](https://github.com/memetics19/anvil/commit/d5caab1373168e48f60a7700a874c037acf731d2))
* **pihole:** HaGeZi Multi PRO and deny regexes as code ([#54](https://github.com/memetics19/anvil/issues/54)) ([0f68b40](https://github.com/memetics19/anvil/commit/0f68b40fa74d97dba2745d5c8816a4f44dd77182))

## [0.6.4](https://github.com/memetics19/anvil/compare/v0.6.3...v0.6.4) (2026-10-24)


### Bug Fixes

* clearer increase-disk errors, each env.sh note once per run ([#52](https://github.com/memetics19/anvil/issues/52)) ([76a76df](https://github.com/memetics19/anvil/commit/76a76dfae2613db80053a028b9970c8f247a1dee))

## [0.6.3](https://github.com/memetics19/anvil/compare/v0.6.2...v0.6.3) (2026-10-24)


### Bug Fixes

* reach Vault, Radarr and Sonarr through the gateway when away from home ([#50](https://github.com/memetics19/anvil/issues/50)) ([0e1307b](https://github.com/memetics19/anvil/commit/0e1307bc1169044286ce851eba71c577c4c94534))

## [0.6.2](https://github.com/memetics19/anvil/compare/v0.6.1...v0.6.2) (2026-10-24)


### Bug Fixes

* **cli:** say why anvil media cannot load its settings, quiet git on fetch ([#48](https://github.com/memetics19/anvil/issues/48)) ([78d748d](https://github.com/memetics19/anvil/commit/78d748d7cdd6cdef992fd71a3e0861a37f195a45))

## [0.6.1](https://github.com/memetics19/anvil/compare/v0.6.0...v0.6.1) (2026-10-24)


### Bug Fixes

* **cli:** offer to fetch the repo when a command needs it and there is none ([#46](https://github.com/memetics19/anvil/issues/46)) ([1460905](https://github.com/memetics19/anvil/commit/14609053efbd280371e9d1c02dae1a9e34df59db))

## [0.6.0](https://github.com/memetics19/anvil/compare/v0.5.0...v0.6.0) (2026-10-24)


### Features

* **cli:** anvil media to search, download and follow movies and series ([#42](https://github.com/memetics19/anvil/issues/42)) ([e752f2d](https://github.com/memetics19/anvil/commit/e752f2d594fbd393e1301d8eee68662d94b3b29e))
* grow a VM's disk while it runs (anvil increase-disk, make grow-disk) ([#43](https://github.com/memetics19/anvil/issues/43)) ([8908be4](https://github.com/memetics19/anvil/commit/8908be4693ad9d3736528a413e302ab4dcaf2f31))
* **nfs_media:** the media library read-only over NFS to a Jellyfin in another home ([#44](https://github.com/memetics19/anvil/issues/44)) ([2a16207](https://github.com/memetics19/anvil/commit/2a162074072e0217966cbea5284175c63f78f43c))
* **pulse_agent:** host metrics from every lab VM to Pulse ([#40](https://github.com/memetics19/anvil/issues/40)) ([53bbfc4](https://github.com/memetics19/anvil/commit/53bbfc4067084cecc8fc96409f58f46adafb8214))

## [0.5.0](https://github.com/memetics19/anvil/compare/v0.4.2...v0.5.0) (2026-10-24)


### Features

* **docmost:** a wiki on frigate, reached at wiki.&lt;gateway domain&gt; ([#39](https://github.com/memetics19/anvil/issues/39)) ([96ada61](https://github.com/memetics19/anvil/commit/96ada614c4399be7033abc8860e3c828785097a0))


### Bug Fixes

* forget-host removes exactly one host's key, close guard test blind spots ([#37](https://github.com/memetics19/anvil/issues/37)) ([6063dd9](https://github.com/memetics19/anvil/commit/6063dd9f6540c5ee4ba7a741a52b81b822c05f3a)), closes [#34](https://github.com/memetics19/anvil/issues/34)
* **pulse:** hold after a failed restore, wait for a slow first install, read the right Vault mount ([#38](https://github.com/memetics19/anvil/issues/38)) ([0979c52](https://github.com/memetics19/anvil/commit/0979c52cb246e7a7ff5b33b54ee99ee67a887252)), closes [#33](https://github.com/memetics19/anvil/issues/33)
* **security:** drop IPv6 on segment interfaces before any other rule ([#35](https://github.com/memetics19/anvil/issues/35)) ([494d737](https://github.com/memetics19/anvil/commit/494d73743104ece891045f7e5323417f28a11b8f)), closes [#31](https://github.com/memetics19/anvil/issues/31)

## [0.4.2](https://github.com/memetics19/anvil/compare/v0.4.1...v0.4.2) (2026-10-23)


### Bug Fixes

* publish container ports on a named address, never all interfaces ([#24](https://github.com/memetics19/anvil/issues/24)) ([61cdf3c](https://github.com/memetics19/anvil/commit/61cdf3c51cdd76560a61f837463e9163c8d913e8)), closes [#19](https://github.com/memetics19/anvil/issues/19)
* **pulse:** a rollback restores the data instead of wiping it ([#23](https://github.com/memetics19/anvil/issues/23)) ([299cb82](https://github.com/memetics19/anvil/commit/299cb8284a690321965b6b4dca9e5ee8df66a0b9)), closes [#17](https://github.com/memetics19/anvil/issues/17)
* **pulse:** check the release image's signature before deploying it ([#29](https://github.com/memetics19/anvil/issues/29)) ([e0593e8](https://github.com/memetics19/anvil/commit/e0593e8dca9adfd5d822482d9a673fe841d230a5)), closes [#18](https://github.com/memetics19/anvil/issues/18)
* **pulse:** pass a generated setup token instead of the unused admin token ([#28](https://github.com/memetics19/anvil/issues/28)) ([fc488bf](https://github.com/memetics19/anvil/commit/fc488bfe7c767fe92f684c064a6c3b819c761400)), closes [#18](https://github.com/memetics19/anvil/issues/18)
* **pulse:** skip a failed release, prune backups after a failure, follow one major ([#30](https://github.com/memetics19/anvil/issues/30)) ([2f2175f](https://github.com/memetics19/anvil/commit/2f2175fb39cc5e643c407df97ae1a874b5ff8213))
* **security:** check SSH host keys before sending the become password ([#27](https://github.com/memetics19/anvil/issues/27)) ([d938a55](https://github.com/memetics19/anvil/commit/d938a55526fc3df7286510bad9a6efe91d4b87fd)), closes [#20](https://github.com/memetics19/anvil/issues/20)

## [0.4.1](https://github.com/memetics19/anvil/compare/v0.4.0...v0.4.1) (2026-10-23)


### Bug Fixes

* **pulse:** build the docs from the repository root ([bd1fb06](https://github.com/memetics19/anvil/commit/bd1fb06dcfcb564da5c2bcf0f9389b525dd6a6af))
* **pulse:** build the docs from the repository root ([ad91dde](https://github.com/memetics19/anvil/commit/ad91dde684003f20d662e987b6faf3caa3e32b64))
* **pulse:** pass PULSE_DB, the Pulse 3 name for the database path ([e69599e](https://github.com/memetics19/anvil/commit/e69599e2469b620533a8324181c00f99a11b23d9))

## [0.4.0](https://github.com/memetics19/anvil/compare/v0.3.0...v0.4.0) (2026-10-23)


### Features

* **apt_repo:** one apt repository for anvil and pulse ([c348357](https://github.com/memetics19/anvil/commit/c348357840baa3e1f9dc5e8fd160c007b89202db))
* **apt_repo:** one apt repository for anvil and pulse ([d89f9ee](https://github.com/memetics19/anvil/commit/d89f9ee9e7c14b2c1d244235acf22db102fa306d))
* **apt_repo:** one repository for several projects, pulse next to anvil ([84e042b](https://github.com/memetics19/anvil/commit/84e042b77041721dce3ca8abb81e2a61b3fa7273))
* **cloudflared:** one pinned version, rolled out one connector at a time ([82a7323](https://github.com/memetics19/anvil/commit/82a7323dee4b803eb672916f518f3d2c2d6f1026))
* **cloudflared:** pinned at 2026.10.3, rolled out one connector at a time ([6383650](https://github.com/memetics19/anvil/commit/6383650943da961c3e906cb637151f83a02d6ab1))


### Bug Fixes

* **caddy:** build with golang.org/x/net 0.61 and current base and builder digests ([5afe5a0](https://github.com/memetics19/anvil/commit/5afe5a0a62887ae454d5f697b82a00791ebdd3cb))
* **caddy:** other roles use the resolved image tag, not the template lookup ([5073f9e](https://github.com/memetics19/anvil/commit/5073f9e571f2bad6356f0ade5f359d4212445090))
* filestash on its rebuilt image, the IPTV helper on Debian trixie ([e7fc753](https://github.com/memetics19/anvil/commit/e7fc753a6bffab378e3270992c009ec25b3a358e))
* **iptv:** a failed guide grab warns when a guide already exists ([172e2fc](https://github.com/memetics19/anvil/commit/172e2fcd82ab96557c5eeba10e12fd46cb976025))
* patched Caddy on every host, rebuilt images, IPTV on trixie ([8c469e7](https://github.com/memetics19/anvil/commit/8c469e7bc169f832e7c56b7de3e23071655055fa))
* the Caddy containers on the netbird VM run the patched build ([fb4b776](https://github.com/memetics19/anvil/commit/fb4b7765815aed2b190e3d61ecdc8eaf282ce87f))
* **vaultwarden:** the Alpine build of 1.37.4 ([be26449](https://github.com/memetics19/anvil/commit/be26449db429adb374138848becfcf65834216a1))
* **vaultwarden:** the Alpine build of 1.37.4 (no CRITICAL or HIGH findings) ([8ad6d4d](https://github.com/memetics19/anvil/commit/8ad6d4de7352f72bb6902f0a77a906acdf49aa5e))

## [0.3.0](https://github.com/memetics19/anvil/compare/v0.2.0...v0.3.0) (2026-10-22)


### Features

* **apt_repo:** a signed apt repository for the anvil .deb packages ([b50f489](https://github.com/memetics19/anvil/commit/b50f48997b4a519a94d22d3169b644ecee5ec099))
* **apt_repo:** a signed apt repository for the anvil .deb packages, on the netbird VM ([553c5ec](https://github.com/memetics19/anvil/commit/553c5ec36f3deea904b03f976c84aaa817dbe590))


### Bug Fixes

* **apt_repo:** a fresh tree directory per build, even within one second ([3ab58d1](https://github.com/memetics19/anvil/commit/3ab58d1265d5e94c6cf5903d94895d08a3901ba1))
* **apt_repo:** compose_project writes the compose file, so a dry run works on a new host ([e77e80f](https://github.com/memetics19/anvil/commit/e77e80fba9c85fb408f6fa0a5446fd44f1449afd))
* **cli:** build with Go 1.27.3 (CVE-2026-111943, crypto/x509) ([e4c19c7](https://github.com/memetics19/anvil/commit/e4c19c73641387c2ee61e80a3d2c73b1300e3989))
* **pulse:** the first pulse-update run works before release.env exists ([49598b9](https://github.com/memetics19/anvil/commit/49598b9ec5611f72d0c05c0e99e7374437523dc7))
* **pulse:** the first pulse-update run works before release.env exists ([483eeb1](https://github.com/memetics19/anvil/commit/483eeb14eb06a9242d17479b8e23276fa13e69f5))

## [0.2.0](https://github.com/memetics19/anvil/compare/v0.1.0...v0.2.0) (2026-10-22)


### Features

* **pulse:** the VM deploys each Pulse release and the docs from main by itself ([59be7b5](https://github.com/memetics19/anvil/commit/59be7b53af20586b3a276163df82d5d5787e24ae))
* **pulse:** the VM deploys each Pulse release and the docs from main by itself ([d8dba0f](https://github.com/memetics19/anvil/commit/d8dba0fcc47cd5eabfbd544683e24f522191ef89))


### Bug Fixes

* **pulse:** install pulse-update from its .sh template ([d57dd71](https://github.com/memetics19/anvil/commit/d57dd71218740eb43c569a24b2e4311bd037ae35))

## [0.1.0](https://github.com/memetics19/anvil/releases/tag/v0.1.0) (2026-10-22)

The first release. Everything before it is in the git history.

### The anvil CLI

* `anvil up` builds the whole lab in the order of the first build, as stages. It checks
  each stage first, asks once, can resume with `--from`, and can run named services only.
* `anvil check`, `anvil apply`, `anvil status`, `anvil services`, `anvil backup` and
  `anvil restore` over the make targets.
* `anvil doctor` checks the tools, Keychain items, Vault and versions, read-only, with a
  fix for each problem. `anvil init` is the same check for a new machine.
* `anvil fetch` and `anvil update` keep a copy of the repo for a packaged install.
* `anvil provision` installs Proxmox VE on a new server, a dry run by default.
* Terraform init and the Ansible collections are set up on the first run.
* Completions for bash, zsh and fish.

### Install

* One command: `curl -fsSL https://memetics19.github.io/anvil/install.sh | sh`
* Homebrew from this repo, .deb and .rpm packages, and archives for macOS and Linux on
  amd64 and arm64, each in `checksums.txt`.

### The lab

* Proxmox host, VMs, Ceph for the Terraform state, Vault, Vaultwarden, the gateway with
  private names and certificates, Pi-hole, Homepage, NetBird cloud and self-hosted, VLANs,
  the Cisco switch, IPTV and the media stack, all from the site dict in Vault.
* Bare-metal provisioning with the Proxmox automated installer, over Redfish, IPMI or PXE.
