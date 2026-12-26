#!/bin/sh
# Runs the Keycloak of the package, on the PostgreSQL of the package unless
# the settings name another database. The service and evcore-setup use it.
set -eu

embedded=/opt/evcore/embedded

export JAVA_HOME="${embedded}/java"
# junixsocket connects to the socket of PostgreSQL. Liquibase, which creates
# the tables, would send usage data to its maker.
export JAVA_OPTS_APPEND="-Dorg.newsclub.net.unix.library.override=${JAVA_HOME}/lib/libjunixsocket.so -Dliquibase.analytics.enabled=false"
export KC_CACHE=local
export KC_DB_SCHEMA=keycloak

if [ -z "${KC_DB_URL:-}" ]; then
  # shellcheck disable=SC2016 # FactoryArg is a part of the name
  KC_DB_URL='jdbc:postgresql://localhost/evcore?socketFactory=org.newsclub.net.unix.AFUNIXSocketFactory$FactoryArg&socketFactoryArg=/run/evcore-postgresql/.s.PGSQL.5432'
  KC_DB_USERNAME=evcore-keycloak
  export KC_DB_URL KC_DB_USERNAME
fi

exec "${embedded}/keycloak/bin/kc.sh" "$@"
