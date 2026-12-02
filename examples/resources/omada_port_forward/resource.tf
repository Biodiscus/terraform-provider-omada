variable "wan_port_id" {
  type        = string
  description = "Id of a WAN port on the gateway."
}

resource "omada_port_forward" "https" {
  name          = "HTTPS"
  external_port = "443"
  forward_ip    = "192.168.0.50"
  forward_port  = "443"
  protocol      = "tcp"
  wan_port_ids  = [var.wan_port_id]
}
