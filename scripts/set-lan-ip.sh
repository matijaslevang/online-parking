#!/bin/sh
# Writes the computer's current LAN IP into .env and apps/bank-mobile/.env,
# so the phone can reach Keycloak and the bank API (see README, Mobile app).
set -e

cd "$(dirname "$0")/.."

if [ "$(uname)" = "Darwin" ]; then
  interface=$(route -n get default | awk '/interface:/ { print $2 }')
  ip=$(ipconfig getifaddr "$interface")
else
  ip=$(hostname -I | awk '{ print $1 }')
fi

if [ -z "$ip" ]; then
  echo "Could not find the LAN IP. Are you connected to a network?" >&2
  exit 1
fi

# Replaces the line KEY=... in a file, or adds it if it is missing.
set_value() {
  file=$1
  key=$2
  value=$3
  touch "$file"
  grep -v "^$key=" "$file" > "$file.tmp" || true
  echo "$key=$value" >> "$file.tmp"
  mv "$file.tmp" "$file"
}

if [ ! -f .env ]; then
  echo ".env is missing. Copy .env.example to .env first." >&2
  exit 1
fi

set_value .env BANK_MOBILE_KEYCLOAK_ISSUER_URL "http://$ip:8180/realms/bank"
set_value apps/bank-mobile/.env EXPO_PUBLIC_BANK_API_URL "http://$ip:8083/api"
set_value apps/bank-mobile/.env EXPO_PUBLIC_KEYCLOAK_ISSUER_URL "http://$ip:8180/realms/bank"

echo "LAN IP: $ip"
