resource "omada_network" "iot" {
  name    = "IOT"
  purpose = "vlan"
  vlan    = 420
}
