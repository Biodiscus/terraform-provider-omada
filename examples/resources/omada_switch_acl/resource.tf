data "omada_network" "default" {
  name = "Default"
}

resource "omada_network" "iot" {
  name    = "IOT"
  purpose = "vlan"
  vlan    = 420
}

resource "omada_switch_acl" "default_to_iot" {
  name             = "Default to IOT"
  enabled          = false
  policy           = "allow"
  source_type      = "network"
  source_ids       = [data.omada_network.default.id]
  destination_type = "network"
  destination_ids  = [omada_network.iot.id]
}
