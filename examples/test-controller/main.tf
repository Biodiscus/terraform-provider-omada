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
