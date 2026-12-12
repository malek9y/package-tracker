#!/bin/bash
set -e
APP_PASSWORD="$(cat /run/secrets/mongo_app_password)"
mongosh --quiet -u "$MONGO_INITDB_ROOT_USERNAME" -p "$MONGO_INITDB_ROOT_PASSWORD" --authenticationDatabase admin <<EOF
use package_tracker
db.createUser({ user: "tracker_app", pwd: "$APP_PASSWORD", roles: [{ role: "readWrite", db: "package_tracker" }] })
EOF