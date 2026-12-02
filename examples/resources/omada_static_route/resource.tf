resource "omada_static_route" "lab" {
  name         = "lab"
  destinations = ["10.9.0.0/24"]
  next_hop     = "192.168.0.2"
  metric       = 5
}
