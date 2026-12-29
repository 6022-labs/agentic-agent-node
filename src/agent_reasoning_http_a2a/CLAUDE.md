# Outbound A2A adapter

- Its dialer refuses non-public resolved IPs unless `a2a.allow_private_networks` and ignores proxy env vars (a proxy would bypass that check), and it never follows redirects so `PAYMENT-SIGNATURE` stays on the peer's origin.
