#!/bin/sh
set -eu

# Creates one PostgreSQL role and database per service. This script runs once,
# from the official postgres image entrypoint, only when the data volume is
# empty. It creates no tables; schema migrations belong to each service.
#
# Passwords are read from the environment and are never written to this file or
# echoed. The SQL below uses psql's :'variable' quoting so a password containing
# quotes or backslashes is escaped correctly.

admin_user="${POSTGRES_USER:-postgres}"
admin_db="${POSTGRES_DB:-postgres}"

require_password() {
  variable="$1"
  eval "password=\${$variable:-}"

  if [ -z "$password" ]; then
    echo "error: $variable must be set to a non-empty value" >&2
    exit 1
  fi

  case "$password" in
    __CHANGE_ME__*)
      echo "error: $variable still contains the placeholder from .env.example" >&2
      exit 1
      ;;
  esac
}

create_service_database() {
  database="$1"
  password_variable="$2"

  echo "creating role and database: $database"

  psql --set=ON_ERROR_STOP=1 --username "$admin_user" --dbname "$admin_db" <<SQL
\getenv role_password $password_variable
CREATE ROLE $database LOGIN PASSWORD :'role_password'
  NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION NOBYPASSRLS;
CREATE DATABASE $database OWNER $database;
REVOKE ALL ON DATABASE $database FROM PUBLIC;
GRANT CONNECT ON DATABASE $database TO $database;
SQL
}

for variable in \
  PLAYER_DB_PASSWORD \
  PERFORMANCE_DB_PASSWORD \
  MATCH_DB_PASSWORD \
  MEDICAL_DB_PASSWORD \
  CONTRACT_DB_PASSWORD
do
  require_password "$variable"
done

create_service_database fcos_player PLAYER_DB_PASSWORD
create_service_database fcos_performance PERFORMANCE_DB_PASSWORD
create_service_database fcos_match MATCH_DB_PASSWORD
create_service_database fcos_medical MEDICAL_DB_PASSWORD
create_service_database fcos_contract CONTRACT_DB_PASSWORD

echo "service databases created"
