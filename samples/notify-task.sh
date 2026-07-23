#!/usr/bin/env bash
set -Eeuo pipefail

# Hook Reminder 示例：脚本结束后，无论成功或失败都发送通知。
HOOK_URL="${HOOK_URL:-http://192.168.10.20:18080/hook/db-backup}"
HOOK_TOKEN="${HOOK_TOKEN:-请替换为界面中的Token}"
TASK_NAME="${TASK_NAME:-数据库备份}"
HOST_NAME="$(hostname -f 2>/dev/null || hostname)"
START_TS="$(date +%s)"

notify() {
  local status="$1"
  local message="$2"
  local end_ts duration
  end_ts="$(date +%s)"
  duration="$((end_ts - START_TS))秒"

  curl --fail --silent --show-error \
    --connect-timeout 5 \
    --max-time 15 \
    --retry 2 \
    -X POST "$HOOK_URL" \
    -H "Authorization: Bearer $HOOK_TOKEN" \
    -H "Content-Type: application/json" \
    --data-binary "$(python3 - <<PY
import json
print(json.dumps({
  'status': '$status',
  'title': '$TASK_NAME' + ('完成' if '$status' == 'success' else '失败'),
  'message': '$message',
  'host': '$HOST_NAME',
  'duration': '$duration'
}, ensure_ascii=False))
PY
)" >/dev/null
}

on_exit() {
  local exit_code=$?
  if [[ $exit_code -eq 0 ]]; then
    notify success "任务执行成功"
  else
    notify failed "任务退出码：$exit_code"
  fi
}
trap on_exit EXIT

# ===== 在这里执行你的实际任务 =====
sleep 5
echo "任务完成"
