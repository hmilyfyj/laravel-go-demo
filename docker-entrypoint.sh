#!/bin/sh
set -eu

mkdir -p /app/data /app/storage/logs /app/storage/app/private /app/storage/app/public

./app migrate --force
./app db:seed --force

exec ./app
