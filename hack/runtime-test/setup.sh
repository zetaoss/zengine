#!/usr/bin/env bash
set -euo pipefail

w=/app/w
cp /runtime-test/nginx.conf /etc/nginx/nginx.conf
install -d -o www-data -g www-data "$w/cache" /app/tmp/log

su -s /bin/sh www-data -c "php $w/maintenance/run.php install --confpath /tmp --dbtype mysql --dbserver $DB_HOST --dbname zetawiki \
  --dbuser $DB_USERNAME --dbpass $DB_PASSWORD --server $APP_URL --scriptpath /w --lang ko --pass '$TEST_PASSWORD' zengine '$TEST_USERNAME'"
