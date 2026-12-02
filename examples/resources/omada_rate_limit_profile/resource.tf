resource "omada_rate_limit_profile" "guests" {
  name                = "guests"
  download_limit_kbps = 20480
  upload_limit_kbps   = 5120
}
