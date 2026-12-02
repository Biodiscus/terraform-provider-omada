resource "omada_ip_group" "dns" {
  name         = "DNS Server"
  ip_addresses = ["192.168.2.22/32"]
  ports        = ["53"]
}
