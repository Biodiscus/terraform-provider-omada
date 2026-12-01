# TODO

Steps left to manage the whole Omada setup from OpenTofu. Items marked **(you)** need the repo owner.

Already built: `omada_network`, `omada_port_profile`, `omada_dhcp_reservation`, `omada_static_route`,
`omada_ip_group`, `omada_firewall_acl`, `omada_port_forward`, `omada_rate_limit_profile`, `omada_switch_acl`, `omada_wlan_group`, `omada_radius_profile`, `omada_ssid`. Write calls were checked
against the docker controller (`compose.yaml`), except the port forward ones, which were built from the controller's web UI
code because the docker controller has no WAN port. The rate limit, WLAN group, RADIUS profile, SSID and ACL calls (gateway
and switch) passed a create, update, read and delete run there.
None has been through `tofu apply` yet.

## 1. Check what's built

1. **(you)** Run `tofu apply`, then `tofu plan` (should show no changes), then `tofu destroy` on the test controller,
   using `examples/test-controller/main.tf`.
2. **(you)** Try an interface network on a spare network on the OC200. The docker controller can't create one, so those
   fields come only from reading the live controller. Check that changing a DHCP range works.
3. **(you)** Make a controller backup before the first real apply.
4. **(you)** Create a dedicated admin account for OpenTofu. The `omada-viewer` account can't write.

## 2. Remaining resources

| Area | What's missing | Blocker |
| --- | --- | --- |
| Port forwards (8 on the live setup) | Built as `omada_port_forward`, from the controller's own web UI code. DMZ forwards are not covered | **(you)** The docker controller has no WAN port, so create is unverified. Try it on a spare forward, and check that `external_port` reads back as a string. |
| Wi-Fi | Built: `omada_wlan_group`, `omada_radius_profile` (one auth server), `omada_ssid` (open, WPA2 personal, WPA2 enterprise, 2.4/5 GHz, VLAN id, rate limits). Not built: 6 GHz, WPA3, PPSK, RadSec/accounting/CoA, MAC filter, schedules, the enabled switch | **(you)** Check an import of a live SSID and RADIUS profile (`<wlan_group_id>/<ssid_id>` for SSIDs). SSIDs on other security types fail with a clear error. |
| Rate limits and time ranges | `omada_rate_limit_profile` is built. `omada_time_range` is still missing: the API has day modes (every day, weekdays, weekend, custom) with minute ranges per day | **(you)** Rate limit delete is unverified. Time range needs a design for the day modes. |
| VPN | L2TP server | Unverified. |
| Switch ACLs (2, disabled) | Built as `omada_switch_acl`, sharing the firewall ACL code with `type=1`. Verified on the docker controller. MAC groups and per-switch binding are not covered | None. |
| Site settings | Mesh, LEDs, device account and so on | Paths unverified. |
| Domain and MAC groups | Extra group types (7 and 2) | None. |
| DHCP and network details | DHCP options, IGMP snooping, DHCP guard, PoE value 1 | Details unverified. |
| Per-port and per-device settings | Port profile per switch port, AP radios, per-SSID overrides, device names | Needs a real adopted device to test. |
| WAN settings (PPPoE) | Path unknown (`setting/wan/networks` returned a non-JSON body) | Needs investigation. |
| mDNS | Profile and enabled flag | None. |

## 3. Make the provider easier to use

1. DHCP reservation refresh still makes one request per reservation (76 on the live setup, down from about 600). One
   shared list per run would make it 8, but the framework offers no batch read.
2. Log out when done. The provider framework has no shutdown hook, so each run leaves its session to expire on the
   controller. Check whether the controller limits open sessions per account.
3. Firewall rule reordering, so order doesn't depend on `depends_on` chains.
4. A script for the docker controller's first-run setup (`anon/local/register`, then `anon/cmd/wizardConfigForLocal`
   with `orgName`, `region`, `timeZone`), and integration tests for the resources the suite does not cover yet (port
   forwards need a gateway). The existing ones run with `OMADA_INTEGRATION_TESTS=1 go test -run Integration ./internal/omada/`
   and the `OMADA_*` variables set.
5. A README, one example per resource and import instructions.
6. Packaging: version set at build time, an install method (local mirror or `dev_overrides`), and a final decision on
   the provider address and module path.

## 4. Move the live setup over

1. **(you)** Write the config for what exists now and import each object.
2. **(you)** Run `tofu plan` and fix every diff until it shows no changes.
3. **(you)** Only then make real changes through OpenTofu.
4. **(you)** Passphrases and RADIUS secrets will sit in the state file. Turn on OpenTofu's state encryption, and set
   `~/.omada-viewer` to mode 600 (it is currently world-readable).

## Suggested order

Section 1, then port forwards, VPN, and last the device and port settings.
