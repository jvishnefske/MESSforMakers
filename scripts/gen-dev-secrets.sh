#!/bin/sh
# Generate a throwaway self-signed TLS certificate and key for local development,
# plus a session secret. Nothing this writes may be committed: tls/ and .env.dev
# are git-ignored. Production certificates come from your CA or ACME client.
#
# Usage: scripts/gen-dev-secrets.sh [output-dir]   (default: tls)
set -eu

out="${1:-tls}"
mkdir -p "$out"
umask 077

if [ -e "$out/key.pem" ] || [ -e "$out/cert.pem" ]; then
	echo "$out/key.pem or $out/cert.pem already exists; remove them to regenerate" >&2
	exit 1
fi

openssl req -x509 -newkey ec -pkeyopt ec_paramgen_curve:P-256 -nodes \
	-days 30 -subj "/CN=localhost" \
	-addext "subjectAltName=DNS:localhost,IP:127.0.0.1,IP:::1" \
	-keyout "$out/key.pem" -out "$out/cert.pem" 2>/dev/null

if [ ! -e .env.dev ]; then
	{
		echo "MESS_TLS_CERT_FILE=$out/cert.pem"
		echo "MESS_TLS_KEY_FILE=$out/key.pem"
		echo "MESS_SESSION_SECRET=$(openssl rand -base64 24)"
	} > .env.dev
fi

echo "Wrote $out/cert.pem, $out/key.pem (valid 30 days) and .env.dev."
echo "Run the server with: set -a; . ./.env.dev; set +a; go run ."
