# terraform-omada-provider

A Terraform/OpenTofu provider that manages a TP-Link Omada controller through the same session API the web UI uses.
Tested against controller version 6.3.0.45.

Status: in development. Port forwards have never run against a controller with a gateway.

## Install for local use

Build the provider and point OpenTofu or Terraform at the folder with the binary.

```sh
go build -o terraform-provider-omada .
```

Add this to `~/.tofurc` (OpenTofu) or `~/.terraformrc` (Terraform), using the folder that holds the binary:

```hcl
provider_installation {
  dev_overrides {
    "registry.terraform.io/biodiscus/omada" = "/path/to/terraform-omada-provider"
  }
  direct {}
}
```

## Configure

```hcl
terraform {
  required_providers {
    omada = {
      source = "registry.terraform.io/biodiscus/omada"
    }
  }
}

provider "omada" {
  url                  = "https://omada.example.com"
  username             = "tofu"
  password             = var.omada_password
  site                 = "Default"
  insecure_skip_verify = true # controllers use a self-signed certificate by default
}
```

`url`, `username`, `password` and `site` can also come from `OMADA_URL`, `OMADA_USERNAME`, `OMADA_PASSWORD` and
`OMADA_SITE`. Use an administrator account: a viewer account cannot write.

## Resources

Import with `tofu import <address> <import id>`. Ids are the controller's object ids. A data source (below) shows the id
of anything it can find by name.

| Resource | Manages | Import id |
| --- | --- | --- |
| `omada_network` | LAN and VLAN networks, DHCP server settings | network id |
| `omada_port_profile` | Switch port profiles | port profile id |
| `omada_dhcp_reservation` | DHCP reservations | MAC address, upper case with dashes, for example `AA-BB-CC-DD-EE-01` |
| `omada_static_route` | Static routes through a next hop | route id |
| `omada_ip_group` | IP groups, optionally with ports | group id |
| `omada_firewall_acl` | Gateway firewall rules (LAN to WAN) | rule id |
| `omada_switch_acl` | Switch ACL rules | rule id |
| `omada_port_forward` | Port forwards, not DMZ | forward id |
| `omada_rate_limit_profile` | Bandwidth limits | profile id |
| `omada_wlan_group` | WLAN groups | group id |
| `omada_radius_profile` | RADIUS profile with one authentication server | profile id |
| `omada_time_range` | Weekly schedules | time range id |
| `omada_certificate` | CA and client certificates, for example for RadSec | certificate id |
| `omada_ssid` | Open, WPA2 personal and WPA2 enterprise SSIDs on 2.4 and 5 GHz | `<wlan_group_id>/<ssid_id>` |

## Data sources

`omada_network`, `omada_port_profile`, `omada_ip_group`, `omada_wlan_group`, `omada_rate_limit_profile` and
`omada_radius_profile` and `omada_certificate` each take a `name` and return its `id`, so ids are not copied by hand. Names must be unique.

```hcl
data "omada_wlan_group" "default" {
  name = "Default"
}

resource "omada_ssid" "iot" {
  wlan_group_id = data.omada_wlan_group.default.id
  name          = "IoT"
  bands         = ["2.4ghz"]
  security      = "wpa_personal"
  passphrase    = var.iot_passphrase
  vlan_id       = 420
}
```

`examples/test-controller/main.tf` has one example of every resource.

## Things to know

- **Secrets end up in the state.** SSID passphrases, RADIUS shared secrets and certificate private keys are marked
  sensitive but stored in the state file. Turn on state encryption (OpenTofu) and keep the state private.
- **A RADIUS shared secret is never read back.** A change made outside OpenTofu is not detected.
- **A certificate and its private key are never read back.** A change made outside OpenTofu is not detected, and after
  an import the next apply uploads the configured certificate again. A certificate that a RADIUS profile still uses
  cannot be deleted, so the controller's error is shown.
- **Firewall and switch ACL rules are evaluated in order.** A new rule goes to the end of the list. Chain rules with
  `depends_on` to get a fixed order.
- **Settings the provider does not manage are left alone.** An update changes only the attributes the resource
  has and keeps everything else the controller stores for that object.
- **Time ranges are stored one entry per day.** Ranges the controller stores as every day, weekdays or weekend are read
  as the matching days. Times run from 00:00 to 23:59, so a range cannot end at 24:00.
- **Not covered:** VPN, site settings, per-port and per-device settings, WAN settings, 6 GHz and WPA3 SSIDs,
  PPSK, accounting on RADIUS profiles, MAC and domain groups.

## Development

```sh
go build ./... && go vet ./... && go test ./...
```

Integration tests run against a throwaway controller and change it, so they only run on request:

```sh
docker compose up -d          # waits a minute or two, then finish the first-run setup in the browser
export OMADA_URL=https://127.0.0.1:18043 OMADA_USERNAME=... OMADA_PASSWORD=... OMADA_SITE=...
OMADA_INTEGRATION_TESTS=1 go test -run Integration ./internal/omada/
```

`docker compose down -v` resets the controller to a clean state. Never point the integration tests at a controller you
care about.
