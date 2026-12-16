#!/bin/bash
# Runs once, when the Postgres volume is first created.
# Creates the sample "shop" business database and a read-only login for it.
# Auto Ontology keeps its own data in a separate database (POSTGRES_DB).
set -euo pipefail
psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "$POSTGRES_DB" \
     -v reader_password="$SHOP_READER_PASSWORD" <<'SQL'
CREATE DATABASE shop;
CREATE ROLE shop_reader LOGIN PASSWORD :'reader_password';
SQL
psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname shop -f /seed/shop.sql
