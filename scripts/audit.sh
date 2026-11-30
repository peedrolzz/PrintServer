#!/usr/bin/env bash
pass() { printf '  \033[32mOK\033[0m    %s\n' "$*"; PASSED=$((PASSED+1)); }
fail() { printf '  \033[31mFAIL\033[0m %s\n' "$*"; FAILED=$((FAILED+1)); }
warn() { printf '  \033[33mWARN\033[0m %s\n' "$*"; WARNED=$((WARNED+1)); }
section() { printf '\n[%s]\n' "$*"; }
PASSED=0; FAILED=0; WARNED=0

section "V01 Print ports"
# Open printing is the default: the host that prints must reach port 9100.
# The problem would be opening ports with no printer configured.
if sudo ss -tln 2>/dev/null | grep -qE "0\.0\.0\.0:91[0-9][0-9]"; then
    if sudo grep -q '"enabled"[[:space:]]*:[[:space:]]*true' /etc/printserver/printers.json 2>/dev/null; then
        pass "ports 9100-9199 open for configured printers"
    else
        fail "ports 9100-9199 open with no active printer"
    fi
else
    warn "no printer port active"
fi

section "V02 Password hash on the SD card"
HIT=$(sudo grep -lE '^\s*passwd:\s*"\$y\$' /boot/firmware/user-data /boot/firmware/*.yaml 2>/dev/null)
if [[ -n "$HIT" ]]; then
    fail "yescrypt hash in $HIT"
else
    pass "no password hash in /boot/firmware/"
fi

section "V03 Hardcoded hotspot password"
if sudo grep -rq "HARDCODED_PASSWORD_XYZ" /etc/printserver/ 2>/dev/null; then
    fail "hardcoded password found"
else
    if sudo test -s /var/lib/printserver/credentials/hotspot-password 2>/dev/null; then
        pass "hotspot password present (value not shown)"
    else
        warn "hotspot password file missing or empty"
    fi
fi

section "V06 Sudo NOPASSWD + SSH passwd"
if sudo grep -rqE "NOPASSWD:[[:space:]]*ALL" /etc/sudoers.d/ 2>/dev/null; then
    warn "NOPASSWD: ALL present (deploy leftover; seal-image removes it)"
else
    pass "no sudoers file with NOPASSWD: ALL"
fi
if sudo grep -rq "^PasswordAuthentication yes" /etc/ssh/ 2>/dev/null; then
    warn "SSH accepts passwords (seal-image fixes it)"
else
    pass "SSH password authentication is off"
fi

section "V11/V13 Stale backups in product paths"
LEAKS=$(sudo find /opt/printserver /var/lib/printserver /etc/printserver /home /root \
    \( -name "*.backup*" -o -name "*.bak" -o -name "*.old" \) -type f 2>/dev/null)
if [[ -n "$LEAKS" ]]; then
    fail "backups found: $LEAKS"
else
    pass "no backup files in product paths"
fi

section "V17 SSH no hotspot"
if sudo nft list ruleset 2>/dev/null | grep -q 'iifname "wlan0" tcp dport 22 drop'; then
    pass "nftables blocks SSH on wlan0"
else
    fail "nftables does NOT block SSH on wlan0"
fi

section "V18 DNS wildcard"
RCODE=$(python3 -c '
import socket
req = bytes.fromhex("abcd0100000100000000000006676f6f676c6503636f6d0000010001")
s = socket.socket(socket.AF_INET, socket.SOCK_DGRAM); s.settimeout(3)
s.sendto(req, ("10.42.0.1", 53)); d,_ = s.recvfrom(512)
print(d[3] & 0xf)
' 2>/dev/null)
if [[ "$RCODE" == "5" ]]; then
    pass "DNS returns REFUSED for external domains (rcode=5)"
else
    fail "DNS resolved an external domain (rcode=$RCODE)"
fi

section "V20 cloud-init cache"
if sudo find /var/lib/cloud/instances/ -name "user-data*" 2>/dev/null | grep -q .; then
    warn "cloud-init cache present (seal-image clears it)"
else
    pass "no cloud-init cache with user-data"
fi

section "Leftover sudo drop-ins"
# Only the stock Debian/Raspberry Pi OS files are expected in sudoers.d.
# Anything else that grants NOPASSWD was added by hand and must not ship.
LEFTOVER=""
for f in /etc/sudoers.d/*; do
    [[ -f "$f" ]] || continue
    case "$(basename "$f")" in
        README|010_*) continue ;;
    esac
    if sudo grep -q 'NOPASSWD' "$f" 2>/dev/null; then
        LEFTOVER="$LEFTOVER $f"
    fi
done
if [[ -n "$LEFTOVER" ]]; then
    fail "sudoers drop-in with NOPASSWD present:$LEFTOVER"
else
    pass "no extra sudoers drop-ins with NOPASSWD"
fi

section "V25 Leftover hidden folders"
HITS=$(sudo find /home /root -mindepth 2 -maxdepth 2 -type d -name ".*" \
    ! -name ".ssh" ! -name ".config" ! -name ".local" ! -name ".cache" 2>/dev/null)
if [[ -n "$HITS" ]]; then
    fail "unexpected hidden folder in a home directory: $HITS"
else
    pass "no unexpected hidden folders in home directories"
fi

section "V26 Third-party SSH keys"
KEYS=$(sudo find /home /root -name "authorized_keys" -exec cat {} \; 2>/dev/null)
if [[ -z "$(echo "$KEYS" | grep -vE '^\s*(#|$)')" ]]; then
    pass "no authorized SSH keys"
else
    warn "authorized_keys has entries, check by hand that every key is expected"
fi

section "Preseed removed"
if [[ -f /boot/firmware/printserver-preseed.json ]]; then
    fail "preseed was NOT removed from boot"
else
    pass "preseed removed after firstboot (or not used)"
fi

echo
echo "================================================================"
printf 'Result: \033[32m%d OK\033[0m, \033[33m%d warnings\033[0m, \033[31m%d failures\033[0m\n' \
    "$PASSED" "$WARNED" "$FAILED"
if [[ $FAILED -eq 0 ]]; then
    printf '\033[32mAudit OK\033[0m. Warnings are expected leftovers of a manual deploy.\n'
    exit 0
else
    printf '\033[31mAudit FAILED.\033[0m Check the items in red.\n'
    exit 1
fi
