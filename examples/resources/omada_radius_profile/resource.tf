variable "radius_shared_secret" {
  type      = string
  sensitive = true
}

resource "omada_radius_profile" "office" {
  name          = "Office RADIUS"
  server_host   = "192.168.0.10"
  shared_secret = var.radius_shared_secret
}

resource "omada_radius_profile" "office_radsec" {
  name                         = "Office RadSec"
  server_host                  = "radius.example.org"
  server_port                  = 2083
  shared_secret                = "radsec" # RadSec servers normally expect this fixed value
  radsec_enabled               = true
  radsec_ca_certificate_id     = "<certificate profile id of the CA>"
  radsec_client_certificate_id = "<certificate profile id of the client certificate>"
}
