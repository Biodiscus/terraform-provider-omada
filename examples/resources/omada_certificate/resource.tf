resource "omada_certificate" "radsec_ca" {
  name        = "hub-ca"
  type        = "ca"
  certificate = var.hub_ca_pem
}

resource "omada_certificate" "radsec_client" {
  name        = "hub-client"
  type        = "client"
  certificate = var.client_cert_pem
  private_key = var.client_key_pem
}
