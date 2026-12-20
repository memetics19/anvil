# The Mattermost VM: team chat, with PostgreSQL and the app (role mattermost) on the
# second Proxmox node (site.hosts.mattermost.node). Created only when site.hosts.mattermost
# exists.
#
# One NIC on the lab network: the gateway proxies it to clients. Its disk holds the
# database and uploaded files. Losing it loses the chat history.

locals {
  mattermost      = try(local.site.hosts.mattermost, null)
  mattermost_node = try(local.site.hosts.mattermost.node, var.node_name)
}

module "mattermost" {
  source = "./modules/ubuntu_vm"
  count  = local.mattermost == null ? 0 : 1

  name      = "mattermost"
  node      = local.mattermost_node
  vm_id     = nonsensitive(local.mattermost.vmid)
  cores     = nonsensitive(try(local.mattermost.cores, 2))
  memory_mb = nonsensitive(try(local.mattermost.memory_mb, 4096))
  datastore = nonsensitive(try(local.mattermost.datastore, "vmdata"))
  disk_gb   = nonsensitive(try(local.mattermost.disk_gb, 60))
  image_id  = proxmox_virtual_environment_download_file.noble_cloudimg[local.mattermost_node].id

  nics = [
    # net0: lab network, default route.
    { mac = nonsensitive(local.mattermost.mac), address = "${local.mattermost.ip}/${split("/", local.site.lan_cidr)[1]}", gateway = local.site.pve.gateway_alias_ip },
  ]

  ssh_public_key = trimspace(file(pathexpand(var.ssh_public_key_path)))
  dns_domain     = local.site.domain
  dns_servers    = local.site.guest_dns
}
