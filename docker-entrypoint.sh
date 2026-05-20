#!/bin/sh

# 自动导入数据库 schema 脚本
# 当环境变量 AUTO_INIT_DB=true 时, 检测数据库表是否为空, 为空则导入 schema
# 数据库连接信息通过环境变量 DB_HOST/DB_PORT/DB_USER/DB_PASSWORD/DB_NAME 传入

set -e

SCHEMA_FILE="/app/schema.sql"

wait_for_mysql() {
    echo "等待 MySQL 就绪: ${DB_HOST}:${DB_PORT} ..."
    max_retries=30
    retry=0
    while [ $retry -lt $max_retries ]; do
        if mysql -h "${DB_HOST}" -P "${DB_PORT}" -u "${DB_USER}" -p"${DB_PASSWORD}" -e "SELECT 1" >/dev/null 2>&1; then
            echo "MySQL 已就绪"
            return 0
        fi
        retry=$((retry + 1))
        echo "重试 ${retry}/${max_retries} ..."
        sleep 2
    done
    echo "MySQL 连接超时, 跳过数据库初始化"
    return 1
}

check_tables_empty() {
    table_count=$(mysql -h "${DB_HOST}" -P "${DB_PORT}" -u "${DB_USER}" -p"${DB_PASSWORD}" -N -e \
        "SELECT COUNT(*) FROM information_schema.tables WHERE table_schema='${DB_NAME}'" 2>/dev/null)
    echo "${table_count:-0}"
}

import_schema() {
    if [ ! -f "${SCHEMA_FILE}" ]; then
        echo "schema 文件不存在: ${SCHEMA_FILE}, 跳过导入"
        return
    fi
    echo "检测到数据库为空, 开始导入 schema ..."
    mysql -h "${DB_HOST}" -P "${DB_PORT}" -u "${DB_USER}" -p"${DB_PASSWORD}" "${DB_NAME}" < "${SCHEMA_FILE}"
    echo "schema 导入完成"
}

# 主逻辑: 仅在 AUTO_INIT_DB=true 时执行
if [ "${AUTO_INIT_DB}" = "true" ]; then
    # 安装 mysql 客户端 (Alpine)
    if ! command -v mysql >/dev/null 2>&1; then
        echo "安装 mysql 客户端 ..."
        apk add --no-cache mysql-client >/dev/null 2>&1
    fi
    if wait_for_mysql; then
        table_count=$(check_tables_empty)
        echo "当前数据库表数量: ${table_count}"
        if [ "${table_count}" = "0" ]; then
            import_schema
        else
            echo "数据库已有数据, 跳过导入"
        fi
    fi
fi

echo "启动应用 ..."
exec "$@"
