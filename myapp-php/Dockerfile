FROM php:8.4-fpm

# Install PDO MySQL extension
RUN docker-php-ext-install pdo_mysql
RUN apt-get update && apt-get install -y git

RUN mv "$PHP_INI_DIR/php.ini-development" "$PHP_INI_DIR/php.ini"

WORKDIR /app

COPY . .
