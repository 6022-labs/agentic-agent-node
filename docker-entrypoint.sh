#!/bin/sh
# Starts the runtime, then the gateway, then nginx in front once both are ready.
# Tini reaps and forwards signals; if any child dies the script exits and
# the container restarts (per orchestrator restart policy).
set -eu

cleanup() {
    for PID in "${NGINX_PID:-}" "${GATEWAY_PID:-}" "${RUNTIME_PID:-}"; do
        [ -n "$PID" ] && kill -TERM "$PID" 2>/dev/null || true
    done
    for PID in "${NGINX_PID:-}" "${GATEWAY_PID:-}" "${RUNTIME_PID:-}"; do
        [ -n "$PID" ] && wait "$PID" 2>/dev/null || true
    done
}
trap 'cleanup; exit 143' TERM INT

# Waits until a URL answers; a host that dies first ends the container.
wait_until_ready() {
    until wget -q -T 5 -O /dev/null "$1" 2>/dev/null; do
        if ! kill -0 "$RUNTIME_PID" 2>/dev/null || ! kill -0 "$GATEWAY_PID" 2>/dev/null; then
            cleanup
            exit 1
        fi
        sleep 0.2
    done
}

runtime &
RUNTIME_PID=$!

# Give the runtime a moment to bind 127.0.0.1:$RUNTIME_HOST__API_PORT before
# the gateway starts dialling /internal/* on it.
sleep 1

# The gateway only sees nginx, so it reads the client IP nginx resolved from PROXY__*.
PROXY__HEADER=X-Real-IP PROXY__TRUSTED_PROXIES=127.0.0.1 gateway &
GATEWAY_PID=$!

REAL_IP_CONF=/etc/nginx/http.d/real_ip.conf
rm -f "$REAL_IP_CONF"
if [ -n "${PROXY__HEADER:-}" ]; then
    for PROXY in $(echo "${PROXY__TRUSTED_PROXIES:-}" | tr ',' ' '); do
        echo "set_real_ip_from $PROXY;" >> "$REAL_IP_CONF"
    done
    echo "real_ip_header $PROXY__HEADER;" >> "$REAL_IP_CONF"
    echo "real_ip_recursive on;" >> "$REAL_IP_CONF"
fi

# Railway sends a waking request as soon as port 5000 accepts a connection, so nginx opens it last.
# The runtime goes first: its port stays closed until then, while the gateway would log each early check.
wait_until_ready "http://127.0.0.1:$RUNTIME_HOST__API_PORT/internal/ready"
wait_until_ready "http://127.0.0.1:$GATEWAY_HOST__API_PORT/ready"

nginx -g 'daemon off;' &
NGINX_PID=$!

# Exit as soon as any child dies. Poll instead of `wait -n pid...`:
# busybox ash ignores the PID list, so an already-dead child never wakes it.
while kill -0 "$RUNTIME_PID" 2>/dev/null \
   && kill -0 "$GATEWAY_PID" 2>/dev/null \
   && kill -0 "$NGINX_PID" 2>/dev/null; do
    sleep 2
done
cleanup
exit 1
