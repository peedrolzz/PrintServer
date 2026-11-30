# PrintServer

PrintServer turns a Raspberry Pi 3 into a shared USB printer for a local network. You plug a USB printer into the Pi, and every phone and computer on the network sees a printer called "PrintServer". The Pi converts the PDF itself, so nothing has to be installed on the machines that print. There is no cloud service and no vendor app.

Português: [README.pt-BR.md](README.pt-BR.md)

## Status

It has been tested on paper with one printer, a Ricoh SP 310SFNw, using the PCL 5 profile with text, vector graphics and images. The other profiles (PCL XL, PostScript, ESC/P, GDI) produce output in local tests but have not printed on real hardware. Printers that only speak GDI or another host-based protocol will not work with the generic filters. Part of the Ricoh SP 310 family is like that, so check your model before relying on this.

## How it works

1. A USB printer is plugged in. A udev rule starts `printserver-discover`, which reads the IEEE 1284 ID the printer reports, picks a print profile, records the printer in `/etc/printserver/printers.json` and creates a CUPS queue named `ps-<serial>`.
2. CUPS announces the queue over mDNS as "PrintServer", with the AirPrint and Mopria records that iPhones, Macs, Android, Windows and Linux look for.
3. A client sends a PDF over IPP. `printserver-fitpdf` scales it into the printable area, and a filter converts it to the printer's language.
4. CUPS hands the result to `printserver-bridge` on `127.0.0.1:9100`, which is the only process that writes to the USB device.

| Binary | Role |
|---|---|
| `printserver-portal` | HTTPS panel on port 443, plus a small HTTP helper on port 80 for the captive portal. Handles login, Wi-Fi, test prints, passwords, diagnostics and restarts. |
| `printserver-bridge` | TCP listener on ports 9100 to 9199. Writes straight to `/dev/printserver/by-serial/<serial>`. In token mode it requires an HMAC handshake first. |
| `printserver-discover` | One-shot service started by udev when a printer is plugged in. |
| `printserver-helper` | Root service on a Unix socket with a fixed list of allowed actions, such as restarting services or changing the print mode. |
| `printserver-tool` | First-boot commands and `cups-sync`, which keeps the CUPS queues (name, profile, sharing) in line with the connected printers. |

The portal and the bridge run as the unprivileged user `printserver`. The helper, the watchdog, USB discovery and the boot and network services run as root because they touch systemd, the network and devices.

## Setting it up

### First boot

Write the image, power on the Pi and wait for it to boot. On the first boot it:

- generates an identifier and sets the hostname to `printserver-XXXX.local`, where `XXXX` is the last four characters of the identifier (the same four that appear in the Wi-Fi name);
- creates a self-signed TLS certificate;
- sets the initial password `printserver` for the panel and for the hotspot, and forces a password change on first login;
- starts a Wi-Fi hotspot named `PrintServer-XXXX`.

### Configuring from a phone

1. Join the Wi-Fi network `PrintServer-XXXX` with the password `printserver`.
2. The captive portal opens the panel at `https://printserver-XXXX.local`. If it does not, type that address in the browser.
3. Log in with `printserver` and choose a new password of at least 8 characters.
4. On the Wi-Fi screen, pick your network and enter its credentials. For 802.1X enterprise networks the certificate is optional. The hotspot password stays `printserver` until you change it on that screen.
5. Once the Pi joins the network, the hotspot shuts down. Open `https://printserver-XXXX.local` again from the new network.

The `.local` name works on the hotspot and on the final network if your device resolves mDNS names. If it does not, use the Pi's IP address, which the Diagnostics page shows. The panel is in English.

### Printing

By default the printer appears on the network by itself, over cable and over Wi-Fi. Pick "PrintServer" from the printer list on the client and print a PDF. To add it by address instead, the panel shows the URL on **Printing > Printer driver**, in the form `http://printserver-XXXX.local:631/printers/ps-<serial>`.

To hide it, open **Printing > Show on network** and press **Turn off**. The queue is no longer shared and disappears from the list. **Turn on** brings it back. Without the `discovery-off` marker file, discovery is on.

Port 9100 is not announced. It expects data that is already in the printer's language, so a PDF sent to it would print as garbage. It stays open for systems that already send raw jobs.

The printer can take a few seconds to wake up. Jobs sent during that time come out afterwards, usually together.

## Print profiles

The Pi reads the `CMD` field of the printer's IEEE 1284 ID (for example `PDL,PCL,PJL`) and uses the languages the printer says it accepts. If the printer reports nothing, the vendor name is used as a guess.

| Profile | Filter | Used when |
|---|---|---|
| PCL 5 (default) | `printserver-gstopcl` (Ghostscript `ljet4`) | The printer declares `PCL`. This covers most laser printers. Pages are compressed and 1 bit, and handle text, vector graphics and images. |
| PCL XL (faster, may fail with images) | `gstopxl` (Ghostscript) | Only when it is the single PCL variant the printer declares, or when chosen by hand. |
| PostScript | `rastertops` | The printer speaks PostScript. |
| ESC/P | `rastertoepson` | Epson and compatibles. |
| GDI | `rastertosag-gdi` | Samsung GDI. |

If the automatic choice does not work, open **Printing > Printer driver**, pick another profile and press **Save**. The queue is rebuilt immediately, and nothing changes on the machine that sends the PDF.

PCL XL is faster, but Ghostscript sends images at 8 bits and a Ricoh SP 310 silently drops the whole page when it gets one. That is why it is not the default.

### Speed

A Ricoh SP 310 spends about 19 ms on every raster line that is not blank, whatever the line holds. A text page takes a few seconds. A page that fills every line, such as a border running edge to edge, takes about a minute. Blank lines are skipped.

### Margins and scaling

The printable area is 6.35 mm (0.25 in) on every side. It is defined only in the PPD files. Every PDF is scaled to fit inside it by `printserver-fitpdf`, which replaces CUPS's `pdftopdf` through `mime/printserver.convs`. The reason is that `pdftopdf` only scales with `print-scaling=fit`. With `auto`, which is the IPP default, or with nothing at all, it passes the content through, and anything close to the edge lands where the printer cannot print. On the Ricoh the physical limit at the bottom is about 5.5 mm, and a full-page border came out cut off.

The cost is a page about 6% smaller. If the client asks for `print-scaling=none` (actual size) or `fill`, that choice is respected. The default resolution is 300 dpi, and 600 and 1200 dpi can still be selected.

### Open printing and token mode

By default any machine on the network can print. Each address may send up to 60 jobs per minute (set `PRINTBRIDGE_MAX_PER_MIN` in the environment of `printserver-bridge` to change it), and a job can be up to 64 MiB (`PRINTBRIDGE_MAX_JOB`, capped at 256 MiB).

Token mode is optional. In the panel, open **Printing** and enable **Token required** (the default is **Open**). It protects port 9100: the sender must first send a 60-byte handshake made of the magic `CPJ1`, a nonce, a timestamp and an HMAC-SHA256 over them with the shared secret. Only turn it on if the system that prints can send that handshake, otherwise its jobs will stop. The secret is generated on the Pi at first boot, stored in `/var/lib/printserver/credentials/bridge-token` and can be copied from the panel by a logged-in user. Each device has its own. The CUPS queue on the Pi itself is exempt, and the IPP queues stay open even in token mode. To close them, turn off **Show on network** and set printers up by hand.

## Recovery

If access is lost:

- The watchdog runs every 30 seconds. If the Pi is a Wi-Fi client and has had no valid IP for two minutes, it goes back to the hotspot.
- Put the SD card in a computer, create an empty file named `reset-hotspot` on the boot partition and put the card back. On the next boot the Pi returns to the hotspot. The Wi-Fi password is not changed, so if you set a new one in the panel, keep using it.
- There is no SSH for the operator. Recover access through the SD card or the panel. SSH on the Ethernet port is kept for technical support and needs a public key: the image is sealed with no password login and no access keys, and the SSH host keys are generated again on first boot.

## Installing

A `.deb` package for Raspberry Pi OS Lite 64-bit (the tested image is based on Debian 13):

```
sudo apt install ./printserver_<version>_arm64.deb
sudo reboot
```

The package creates the service user, enables the systemd units and masks the distribution's `hostapd` and `dnsmasq` services so they do not compete with this project's. It depends on `cups`, `cups-filters` and `ghostscript`. The first boot finishes the setup. The package never ships `printers.json`, which is machine state, so an upgrade does not touch your paired printers.

## Building

You need Go 1.26 or newer and `dpkg-deb`.

```
make all        # arm64 binaries in dist/bin/arm64
make deb        # Debian package in dist/pkg
make test       # go test ./...
make ci-scan    # simple source scan for stray files and secrets
```

## Security

- A per-device password, with a forced change on first login, stored as an Argon2id hash.
- CSRF double-submit tokens on every form.
- At most 10 wrong passwords per minute per IP on login, rate limits on panel actions, and 60 jobs per minute per IP on the bridge.
- HSTS, CSP, X-Frame-Options, X-Content-Type-Options, Referrer-Policy and Permissions-Policy headers, and no `Server` header.
- Session cookie with `HttpOnly`, `Secure` and `SameSite=Strict`.
- The hotspot DNS answers only for `printserver.local`, `printserver-XXXX.local`, `printserver` and the captive portal probes. Every other name gets REFUSED.
- SSH is blocked on the hotspot interface and limited to Ethernet.
- The portal and the bridge run as `printserver` with `ProtectSystem=strict`, `NoNewPrivileges` and minimal capabilities. The helper, the watchdog, USB discovery and the boot and network services run as root with limited scope, and the first-boot service does not get that hardening.
- The root helper runs a fixed list of commands with no shell, on a socket restricted to the `printserver` group.
- On first boot the SSH keys baked into the image are discarded and regenerated, and the cloud-init `user-data` left by `rpi-imager` is deleted.
- `scripts/audit.sh` repeats these checks on a running device.

Open printing is a deliberate choice: any device that can reach the Pi can print. If that is not acceptable, turn on token mode. The token is only shown to a logged-in user, so the panel password remains the point of protection.

## Repository layout

```
cmd/       binaries (portal, bridge, discover, helper, tool)
pkg/       shared packages
scripts/   first boot, network, Wi-Fi, watchdog, recovery, audit
systemd/   services and timers
config/    default nftables rules
ppd/       driver profiles installed in the Pi's CUPS
filter/    CUPS filters (PDF scaling, PDF to PCL 5)
mime/      CUPS conversion that puts the scaling filter in place of pdftopdf
udev/      rules for USB printers
```

## License

MIT. See `LICENSE`.
