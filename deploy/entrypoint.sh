#!/bin/sh
set -e

: "${OAUTH_BASE_URL:?OAUTH_BASE_URL not set}"
: "${MGMT_SECRET:?MGMT_SECRET not set}"
: "${API_KEY:?API_KEY not set}"

mkdir -p /data/auths

# envsubst is provided by gettext in alpine; if missing, fall back to sed.
if command -v envsubst >/dev/null 2>&1; then
  envsubst '${OAUTH_BASE_URL} ${MGMT_SECRET} ${API_KEY}' \
    < /CLIProxyAPI/config.yaml.template \
    > /CLIProxyAPI/config.yaml
else
  sed \
    -e "s|\${OAUTH_BASE_URL}|${OAUTH_BASE_URL}|g" \
    -e "s|\${MGMT_SECRET}|${MGMT_SECRET}|g" \
    -e "s|\${API_KEY}|${API_KEY}|g" \
    /CLIProxyAPI/config.yaml.template \
    > /CLIProxyAPI/config.yaml
fi

cd /CLIProxyAPI
exec ./CLIProxyAPI
