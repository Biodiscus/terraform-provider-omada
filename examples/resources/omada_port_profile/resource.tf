data "omada_network" "default" {
  name = "Default"
}

resource "omada_network" "iot" {
  name    = "IOT"
  purpose = "vlan"
  vlan    = 420
}

resource "omada_port_profile" "trunk" {
  name                 = "trunk"
  native_network_id    = data.omada_network.default.id
  tagged_network_ids   = [omada_network.iot.id]
  untagged_network_ids = [data.omada_network.default.id]
}
