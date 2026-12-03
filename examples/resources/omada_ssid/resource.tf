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

variable "radius_secret" {
  type      = string
  sensitive = true
}

resource "omada_radius_profile" "campus" {
  name          = "campus"
  server_host   = "192.0.2.10"
  shared_secret = var.radius_secret
}

resource "omada_ssid" "passpoint" {
  wlan_group_id     = omada_wlan_group.guests.id
  name              = "Campus"
  bands             = ["2.4ghz", "5ghz"]
  security          = "wpa_enterprise"
  radius_profile_id = omada_radius_profile.campus.id

  hotspot_v2 = {
    operator_domain        = "example.org"
    operator_friendly_name = "Example"

    realms = [{
      name = "example.org"
      eap_methods = [{
        method = 21
        params = [{ id = 2, value = 1 }]
      }]
    }]
  }
}
