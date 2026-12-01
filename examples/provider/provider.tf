terraform {
  required_providers {
    omada = {
      source = "registry.terraform.io/biodiscus/omada"
    }
  }
}

# url, username, password and site can also come from OMADA_URL, OMADA_USERNAME, OMADA_PASSWORD and OMADA_SITE.
provider "omada" {
  url                  = "https://omada.example.com"
  username             = "admin"
  password             = "change-me"
  site                 = "Default"
  insecure_skip_verify = true
}
