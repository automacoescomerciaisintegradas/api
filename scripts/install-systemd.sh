#!/usr/bin/env bash
set -euo pipefail

SERVICE_NAME="api-iau2.service"
SOURCE_FILE="/root/api-iau2/deploy/${SERVICE_NAME}"
TARGET_FILE="/etc/systemd/system/${SERVICE_NAME}"
ENV_SOURCE="/root/api-iau2/deploy/api-iau2.env"
ENV_TARGET="/root/api-iau2/deploy/api-iau2.env"

install -m 0644 "${SOURCE_FILE}" "${TARGET_FILE}"
install -m 0644 "${ENV_SOURCE}" "${ENV_TARGET}"
systemctl daemon-reload
systemctl enable --now "${SERVICE_NAME}"

echo "Servico ${SERVICE_NAME} instalado e iniciado."
