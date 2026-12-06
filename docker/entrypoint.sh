#!/bin/sh
# Start of the production image, as pyxis's: wait for the database; when migrations are pending,
# dump the database into BACKUP_DIR (if set) and migrate, unless RUN_MIGRATIONS=0; then run the command.
set -eu
set -o pipefail

echo "Waiting for the database..."
attempt=0
until status=$(./app migrate:status 2>&1); do
    attempt=$((attempt + 1))
    echo "Database not ready yet (attempt ${attempt})"

    # Show the reason from time to time: a configuration error must not look like a database still starting
    if [ $((attempt % 5)) -eq 1 ]; then
        printf '%s\n' "${status}" | grep -v '^[[:space:]]*$' | tail -n 5
    fi

    sleep 2
done

urldecode() {
    printf '%b' "$(printf '%s' "$1" | sed 's/\\/\\\\/g; s/%\([0-9A-Fa-f][0-9A-Fa-f]\)/\\x\1/g')"
}

# DATABASE_URL reads mysql://user:password@host:port/database?options
read_database_url() {
    rest=${DATABASE_URL#*://}
    rest=${rest%%\?*}
    db_user=root
    db_password=
    case ${rest} in
        *@*)
            userinfo=${rest%@*}
            rest=${rest##*@}
            db_user=$(urldecode "${userinfo%%:*}")
            case ${userinfo} in *:*) db_password=$(urldecode "${userinfo#*:}") ;; esac
            ;;
    esac
    db_name=$(urldecode "${rest#*/}")
    hostport=${rest%%/*}
    db_host=${hostport%:*}
    db_port=3306
    case ${hostport} in *:*) db_port=${hostport##*:} ;; esac
}

# Dump the database into BACKUP_DIR (a mounted volume), keeping the BACKUP_RETENTION most recent dumps
backup_database() {
    read_database_url
    mkdir -p "${BACKUP_DIR}"
    backup_file="${BACKUP_DIR}/${db_name}-$(date +%Y%m%d-%H%M%S).sql.gz"

    echo "Dumping the database before migrating: ${backup_file}"
    MYSQL_PWD="${db_password}" mariadb-dump \
        -h "${db_host}" -P "${db_port}" -u "${db_user}" \
        --skip-ssl-verify-server-cert --single-transaction --no-tablespaces \
        "${db_name}" | gzip > "${backup_file}.part"
    mv "${backup_file}.part" "${backup_file}"

    ls -1t "${BACKUP_DIR}"/*.sql.gz | tail -n +$((${BACKUP_RETENTION:-10} + 1)) | xargs -r rm --
}

# Only one container runs the migrations: set RUN_MIGRATIONS=0 on the others (the scheduler)
if [ "${RUN_MIGRATIONS:-1}" = "1" ]; then
    if ! printf '%s\n' "${status}" | awk 'NR > 1 && $NF != "ran" { pending = 1 } END { exit !pending }'; then
        echo "No migration to run."
    else
        if [ -n "${BACKUP_DIR:-}" ]; then
            backup_database
        else
            echo "BACKUP_DIR not set: migrating without a dump."
        fi

        ./app migrate --force
    fi
fi

echo "Application is ready."
exec "$@"
