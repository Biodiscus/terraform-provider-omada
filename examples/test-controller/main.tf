# Exercises every resource against the throwaway controller from compose.yaml.
# Needs OMADA_URL, OMADA_USERNAME, OMADA_PASSWORD and OMADA_SITE in the environment.
terraform {
  required_providers {
    omada = {
      source = "registry.terraform.io/biodiscus/omada"
    }
  }
}

provider "omada" {
  insecure_skip_verify = true
}

variable "default_network_id" {
  type        = string
  description = "Id of the Default network that every controller starts with."
}

resource "omada_network" "download" {
  name    = "DOWNLOAD_VLAN"
  purpose = "vlan"
  vlan    = 13
}

resource "omada_network" "iot" {
  name    = "IOT"
  purpose = "vlan"
  vlan    = 420
}

resource "omada_port_profile" "trunk" {
  name                 = "trunk"
  native_network_id    = var.default_network_id
  tagged_network_ids   = [omada_network.download.id, omada_network.iot.id]
  untagged_network_ids = [var.default_network_id]
}

resource "omada_dhcp_reservation" "nas" {
  mac         = "AA-BB-CC-DD-EE-01"
  ip_address  = "192.168.0.50"
  network_id  = var.default_network_id
  description = "nas"
}

resource "omada_static_route" "lab" {
  name         = "lab"
  destinations = ["10.9.0.0/24"]
  next_hop     = "192.168.0.2"
  metric       = 5
}

resource "omada_ip_group" "iot_range" {
  name         = "IOT"
  ip_addresses = ["192.168.3.1/24"]
}

resource "omada_ip_group" "dns" {
  name         = "DNS Server"
  ip_addresses = ["192.168.2.22/32"]
  ports        = ["53"]
}

resource "omada_firewall_acl" "lan_to_iot" {
  name             = "LAN Allow IoT"
  policy           = "allow"
  source_type      = "network"
  source_ids       = [var.default_network_id]
  destination_type = "ip_group"
  destination_ids  = [omada_ip_group.iot_range.id]
}

resource "omada_firewall_acl" "deny_iot" {
  name             = "Deny IOT"
  policy           = "deny"
  source_type      = "network"
  source_ids       = [omada_network.iot.id]
  destination_type = "ip_group"
  destination_ids  = [omada_ip_group.iot_range.id]

  depends_on = [omada_firewall_acl.lan_to_iot]
}

variable "wan_port_id" {
  type        = string
  description = "Id of a WAN port. The docker controller has none, so port forwards need a real gateway."
  default     = null
}

resource "omada_port_forward" "https" {
  count = var.wan_port_id == null ? 0 : 1

  name          = "HTTPS"
  external_port = "443"
  forward_ip    = "192.168.0.50"
  forward_port  = "443"
  protocol      = "tcp"
  wan_port_ids  = [var.wan_port_id]
}

resource "omada_rate_limit_profile" "guests" {
  name                = "guests"
  download_limit_kbps = 20480
  upload_limit_kbps   = 5120
}

resource "omada_switch_acl" "default_to_iot" {
  name             = "Default to IOT"
  enabled          = false
  policy           = "allow"
  source_type      = "network"
  source_ids       = [var.default_network_id]
  destination_type = "network"
  destination_ids  = [omada_network.iot.id]
}

resource "omada_wlan_group" "guests" {
  name = "Guests"
}

variable "radsec_ca_pem" {
  type        = string
  description = "PEM of the CA that verifies the RadSec server."
}

variable "radsec_client_pem" {
  type        = string
  description = "PEM of the client certificate the access points identify with."
}

variable "radsec_client_key_pem" {
  type        = string
  sensitive   = true
  description = "PEM of the private key of the client certificate, without a password."
}

resource "omada_certificate" "radsec_ca" {
  name        = "RadSec CA"
  type        = "ca"
  certificate = var.radsec_ca_pem
}

resource "omada_certificate" "radsec_client" {
  name        = "RadSec client"
  type        = "client"
  certificate = var.radsec_client_pem
  private_key = var.radsec_client_key_pem
}

resource "omada_radius_profile" "office_radsec" {
  name                         = "Office RadSec"
  server_host                  = "radius.example.org"
  server_port                  = 2083
  shared_secret                = "radsec"
  radsec_enabled               = true
  radsec_ca_certificate_id     = omada_certificate.radsec_ca.id
  radsec_client_certificate_id = omada_certificate.radsec_client.id
}

resource "omada_radius_profile" "office" {
  name          = "Office RADIUS"
  server_host   = "192.168.0.10"
  shared_secret = "replace-me"
}

resource "omada_ssid" "home" {
  wlan_group_id        = omada_wlan_group.guests.id
  name                 = "Home"
  bands                = ["2.4ghz", "5ghz"]
  security             = "wpa_personal"
  passphrase           = "replace-with-a-real-passphrase"
  vlan_id              = 420
  client_rate_limit_id = omada_rate_limit_profile.guests.id
}

resource "omada_ssid" "office" {
  wlan_group_id     = omada_wlan_group.guests.id
  name              = "Office"
  bands             = ["5ghz"]
  security          = "wpa_enterprise"
  radius_profile_id = omada_radius_profile.office.id
}

data "omada_network" "default" {
  name = "Default"
}

data "omada_wlan_group" "default" {
  name = "Default"
}

resource "omada_ssid" "from_names" {
  wlan_group_id = data.omada_wlan_group.default.id
  name          = "Found by name"
  bands         = ["5ghz"]
  security      = "wpa_personal"
  passphrase    = "replace-with-a-real-passphrase"
  vlan_id       = 420
}

output "default_network_id" {
  value = data.omada_network.default.id
}

resource "omada_time_range" "office_hours" {
  name = "Office hours"

  periods = [
    { day = "monday", start = "08:00", end = "18:00" },
    { day = "tuesday", start = "08:00", end = "18:00" },
    { day = "saturday", start = "09:30", end = "13:00" },
  ]
}
