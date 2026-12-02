variable "radius_shared_secret" {
  type      = string
  sensitive = true
}

resource "omada_radius_profile" "office" {
  name          = "Office RADIUS"
  server_host   = "192.168.0.10"
  shared_secret = var.radius_shared_secret
}
