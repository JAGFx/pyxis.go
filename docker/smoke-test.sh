#!/bin/sh
# Starts the production image beside a throwaway MySQL 8.2, as on the server, and checks it serves:
# the start (wait for the database, migrations) must end with /up and / answering 200.
# Usage: docker/smoke-test.sh [image], pyxis-go:latest by default.
set -eu

image=${1:-pyxis-go:latest}
name=pyxis-smoke-$$
app=${name}-app

cleanup() {
    docker rm -f "${app}" "${name}-db" > /dev/null 2>&1 || true
    docker network rm "${name}" > /dev/null 2>&1 || true
}
trap cleanup EXIT

fail() {
    echo "Smoke test failed: $1"
    docker logs "${app}" 2>&1 | tail -n 30
    exit 1
}

docker network create "${name}" > /dev/null
docker run -d --name "${name}-db" --network "${name}" \
    -e MYSQL_ROOT_PASSWORD=smoke -e MYSQL_DATABASE=pyxis mysql:8.2 > /dev/null

key=$(docker run --rm --entrypoint ./app -e SESSION_DRIVER=cookie -e CACHE_STORE=memory "${image}" key:generate --show)
docker run -d --name "${app}" --network "${name}" \
    -e APP_KEY="${key}" -e APP_URL=http://localhost \
    -e DATABASE_URL="mysql://root:smoke@${name}-db:3306/pyxis" "${image}" > /dev/null

# Requests from inside the container: no published port to collide with, no curl needed on the host
get() {
    docker exec "${app}" wget -q -O /dev/null --header "Host: localhost" "http://127.0.0.1:8000$1"
}

attempt=0
until get /up 2> /dev/null; do
    attempt=$((attempt + 1))
    [ "$(docker inspect -f '{{.State.Running}}' "${app}")" = true ] || fail "the app stopped"
    [ "${attempt}" -lt 90 ] || fail "/up did not answer within 3 minutes"
    sleep 2
done
get / || fail "/ did not answer 200"

echo "Smoke test passed: ${image} serves /up and /."
