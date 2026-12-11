#!/bin/sh
set -eu

address=${ADDR:-:18080}
case "$address" in
    :*|0.0.0.0:*) address="127.0.0.1:${address##*:}" ;;
    '[::]:'*) address="[::1]:${address##*:}" ;;
esac
exec curl --fail-with-body --silent --show-error --noproxy '*' --max-time 3 "http://$address/api/health"
