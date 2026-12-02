data "omada_network" "default" {
  name = "Default"
}

resource "omada_ip_group" "iot_range" {
  name         = "IOT"
  ip_addresses = ["192.168.3.1/24"]
}

resource "omada_firewall_acl" "lan_to_iot" {
  name             = "LAN Allow IoT"
  policy           = "allow"
  source_type      = "network"
  source_ids       = [data.omada_network.default.id]
  destination_type = "ip_group"
  destination_ids  = [omada_ip_group.iot_range.id]
}
