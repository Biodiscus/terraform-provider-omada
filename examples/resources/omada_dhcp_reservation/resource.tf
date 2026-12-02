data "omada_network" "default" {
  name = "Default"
}

resource "omada_dhcp_reservation" "nas" {
  mac         = "AA-BB-CC-DD-EE-01"
  ip_address  = "192.168.0.50"
  network_id  = data.omada_network.default.id
  description = "nas"
}
