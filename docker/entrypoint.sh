#!/bin/bash
# Common entrypoint for every node. Per-node behaviour comes from compose:
#   /etc/nftables.conf   firewall rules (bind mount)
#   DEFAULT_GW           default gateway (internal networks have none)
#   /run/keys/<user>     SSH public keys (bind mount, read-only)
set -eu

# 1. Firewall first. Fail closed: no rules, no node.
if [ -f /etc/nftables.conf ]; then
    nft -f /etc/nftables.conf
else
    echo "entrypoint: /etc/nftables.conf not mounted" >&2
    exit 1
fi

# 2. Default route (Docker internal networks do not provide one).
if [ -n "${DEFAULT_GW:-}" ]; then
    ip route replace default via "$DEFAULT_GW"
fi

# 3. Public keys. Bind-mounted files keep the host owner, which StrictModes
#    rejects, so install root-owned copies where sshd looks for them.
shopt -s nullglob
for key in /run/keys/*; do
    user=${key##*/}
    entry=$(getent passwd "${user}") || continue
    home=$(cut -d: -f6 <<<"${entry}")
    install -d -m 700 -o ${user} -g ${user} ${home}/.ssh
    install -m 600 -o ${user} -g ${user} "$key" "${home}/.ssh/authorized_keys"
done

# 4. Services.
service rsyslog start || echo "entrypoint: rsyslog did not start" >&2
service ssh start

exec "$@"
