#!/bin/sh
# Only local Compose opts into this entrypoint. Never overwrite supplied keys.
set -eu
private=${JWT_PRIVATE_KEY_PEM_PATH:?}
public=${JWT_PUBLIC_KEY_PEM_PATH:?}
if [ "$private" = /app/keys/private.pem ] && [ "$public" = /app/keys/public.pem ] &&
   [ ! -e "$private" ] && [ ! -e "$public" ] && [ ! -L "$private" ] && [ ! -L "$public" ]; then
  (
    umask 077
    tmp=$(mktemp -d /app/keys/.init.XXXXXX)
    trap 'rm -f "$tmp/private.pem" "$tmp/public.pem"; rmdir "$tmp"' EXIT
    openssl genpkey -quiet -algorithm RSA -pkeyopt rsa_keygen_bits:2048 -out "$tmp/private.pem"
    openssl pkey -in "$tmp/private.pem" -pubout -out "$tmp/public.pem"
    ln "$tmp/private.pem" "$private"
    ln "$tmp/public.pem" "$public"
  )
fi
exec /app/service
