variable "wifi_passphrase" {
  type      = string
  sensitive = true
}

resource "omada_wlan_group" "guests" {
  name = "Guests"
}

resource "omada_rate_limit_profile" "guests" {
  name                = "guests"
  download_limit_kbps = 20480
  upload_limit_kbps   = 5120
}

resource "omada_ssid" "home" {
  wlan_group_id        = omada_wlan_group.guests.id
  name                 = "Home"
  bands                = ["2.4ghz", "5ghz"]
  security             = "wpa_personal"
  passphrase           = var.wifi_passphrase
  vlan_id              = 420
  client_rate_limit_id = omada_rate_limit_profile.guests.id
}
