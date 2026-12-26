#!/usr/bin/env bash
# nugetgo-servers.sh MODULE MODULE_DIR OUT_DIR: starts the database server the module's own Go tests need, on a hosted
# ubuntu runner, and writes the variables the tests read to OUT_DIR/server-env.txt, one NAME=value a line, for the step
# that runs them. Used by os-matrix stage nugetgo-repack. The values are a throwaway server's, not secrets.
#
# Each server is set up as the module's own CI sets it up (.github/workflows/test.yml in the module):
#   github.com/lib/pq               PostgreSQL 18 from the module's compose.yaml, with its roles, pg_hba.conf and TLS files
#   github.com/go-sql-driver/mysql  the runner image's own MySQL, with the settings, the user and the database of that file
# A module with no arm here needs no server, and the script says so.
set -euo pipefail
module=$1 dir=$2 out=$3
mkdir -p "$out"
: > "$out/server-env.txt"
say() { echo "$*" | tee -a "$out/servers.txt"; }
setenv() { echo "$1=$2" | tee -a "$out/server-env.txt"; }

case "$module" in
github.com/lib/pq)
    # The module cache drops the executable bit of entry.sh and makes every file read-only: the containers take a copy.
    work="${RUNNER_TEMP:?}/pq-servers"
    rm -rf "${work:?}"
    cp -r "$dir" "$work"
    chmod -R u+w "$work"
    chmod +x "$work"/testdata/postgres/*.sh "$work"/testdata/postgres/docker-entrypoint-initdb.d/*.sh
    cd "$work"
    docker compose up pg18 -d --wait || { docker compose logs | tail -60; exit 1; }
    echo '127.0.0.1 postgres postgres-invalid' | sudo tee -a /etc/hosts > /dev/null
    say "server   $(docker compose exec -T pg18 psql -U pqgo -d pqgo -Atc 'select version()')"
    say "roles    $(docker compose exec -T pg18 psql -U pqgo -d pqgo -Atc "select string_agg(rolname, ' ' order by rolname) from pg_roles where rolname like 'pqgo%'")"
    setenv PQTEST_BINARY_PARAMETERS no
    ;;
github.com/go-sql-driver/mysql)
    sudo tee /etc/mysql/conf.d/nugetgo.cnf > /dev/null <<'CNF'
[mysqld]
innodb_buffer_pool_size=512MB
max_allowed_packet=48MB
max_connections=50
local_infile=1
performance_schema=on
CNF
    sudo systemctl restart mysql.service
    for _ in $(seq 1 60); do mysqladmin -uroot -proot -h127.0.0.1 ping > /dev/null 2>&1 && break; sleep 1; done
    mysql -uroot -proot -h127.0.0.1 2> /dev/null <<'SQL'
create user 'gotest'@'%' identified by 'secret';
grant all privileges on *.* to 'gotest'@'%' with grant option;
create database gotest;
SQL
    say "server   $(mysql -ugotest -psecret -h127.0.0.1 -Ne 'select concat(@@version_comment, " ", @@version)' 2> /dev/null)"
    say "settings $(mysql -ugotest -psecret -h127.0.0.1 -Ne 'select concat("max_allowed_packet=", @@max_allowed_packet, " max_connections=", @@max_connections, " local_infile=", @@local_infile, " auth=", (select plugin from mysql.user where user="gotest"))' 2> /dev/null)"
    setenv MYSQL_TEST_USER gotest
    setenv MYSQL_TEST_PASS secret
    setenv MYSQL_TEST_ADDR 127.0.0.1:3306
    setenv MYSQL_TEST_CONCURRENT 1
    # TestDSNReformat's loc=Local case fails in Go itself where the local zone is UTC, as the runner's is (run 52022013820).
    setenv TZ Europe/Berlin
    ;;
*)
    say "server   none: $module has no server arm"
    ;;
esac
