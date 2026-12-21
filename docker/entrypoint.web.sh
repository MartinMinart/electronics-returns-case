#!/bin/sh
# Рендерит docker/nginx.conf (шаблон) в /tmp/nginx.conf и запускает nginx.
# API_UPSTREAM по умолчанию указывает на сервис api из docker compose;
# на Render задаётся переменной окружения сервиса web, например http://electik-api:8081.
set -eu

upstream="${API_UPSTREAM:-http://api:8081}"
sed "s|__API_UPSTREAM__|${upstream}|g" /etc/nginx/nginx.conf.template > /tmp/nginx.conf
exec nginx -c /tmp/nginx.conf -g 'daemon off;'
