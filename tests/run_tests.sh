#!/bin/bash
set -e

BASE_URL="https://127.0.0.1:8443"
CA_CERT="secrets/ca.crt"
USER="1ilia$(date +%s)"
PASS="Vulpix41014!"

echo "=== 1. Comprobando /version ==="
curl -sf --cacert "$CA_CERT" "$BASE_URL/version" | grep -q "secure-pokeapi"
echo "OK: /version responde correctamente"

echo "=== 2. Comprobando registro (/signup) ==="
STATUS=$(curl -s -o /dev/null -w "%{http_code}" --cacert "$CA_CERT" \
  -X POST "$BASE_URL/signup" \
  -H "Content-Type: application/json" \
  -d "{\"username\":\"$USER\",\"password\":\"$PASS\"}")
[ "$STATUS" -eq 201 ] || { echo "ERROR: esperado 201, recibido $STATUS"; exit 1; }
echo "OK: usuario $USER creado (201)"

echo "=== 3. Comprobando login (/login) ==="
TOKEN=$(curl -sf --cacert "$CA_CERT" \
  -X POST "$BASE_URL/login" \
  -H "Content-Type: application/json" \
  -d "{\"username\":\"$USER\",\"password\":\"$PASS\"}" | grep -o '"token":"[^"]*"' | cut -d'"' -f4)
[ -n "$TOKEN" ] || { echo "ERROR: no se obtuvo token"; exit 1; }
echo "OK: token JWT obtenido"

echo "=== 4. Comprobando acceso denegado sin token ==="
STATUS=$(curl -s -o /dev/null -w "%{http_code}" --cacert "$CA_CERT" "$BASE_URL/user/$USER/pokedex")
[ "$STATUS" -eq 401 ] || { echo "ERROR: esperado 401, recibido $STATUS"; exit 1; }
echo "OK: acceso bloqueado sin token (401)"

echo "=== 5. Comprobando acceso autorizado a Pokédex ==="
STATUS=$(curl -s -o /dev/null -w "%{http_code}" --cacert "$CA_CERT" \
  -H "Authorization: Bearer $TOKEN" "$BASE_URL/user/$USER/pokedex")
[ "$STATUS" -eq 200 ] || { echo "ERROR: esperado 200, recibido $STATUS"; exit 1; }
echo "OK: Pokédex accesible con token válido (200)"

echo "=== TODAS LAS PRUEBAS PASARON ==="
