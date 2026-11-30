FROM composer:2 AS builder
WORKDIR /build
COPY composer.json .
RUN composer install --no-dev --no-interaction --no-scripts

FROM php:8.3-fpm-alpine
ARG VERSION=dev
ENV APP_VERSION=${VERSION} \
    APP_DEBUG=false
RUN apk add --no-cache nginx=1.30.8-r0 && \
    printf "display_errors=Off\nlog_errors=On\nopcache.enable=1\nopcache.validate_timestamps=0\n" > /usr/local/etc/php/conf.d/prod.ini && \
    adduser -D -u 10001 appuser && \
    mkdir -p /var/lib/nginx/tmp /var/log/nginx && \
    chown -R appuser:appuser /var/lib/nginx /var/log/nginx
WORKDIR /app
COPY --from=builder /build/vendor /app/vendor
COPY public /app/public
COPY nginx.conf /etc/nginx/nginx.conf
COPY zz-app.conf /usr/local/etc/php-fpm.d/zz-app.conf
USER appuser
EXPOSE 8080
HEALTHCHECK --interval=10s --timeout=3s --start-period=5s --retries=3 \
  CMD wget -qO- http://127.0.0.1:8080/health || exit 1
CMD ["sh", "-c", "php-fpm -D && exec nginx -p /tmp -e /dev/stderr -g 'daemon off;'"]
