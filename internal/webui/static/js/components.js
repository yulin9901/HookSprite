export function esc(value) {
  return String(value ?? '').replace(/[&<>'"]/g, (char) => ({
    '&': '&amp;', '<': '&lt;', '>': '&gt;', "'": '&#39;', '"': '&quot;',
  })[char]);
}

export function icon(name, className = '') {
  return `<svg class="icon ${className}" aria-hidden="true"><use href="#icon-${name}"></use></svg>`;
}

export function button(label, options = {}) {
  const {
    iconName = '', variant = 'secondary', className = '', attrs = '', type = 'button',
  } = options;
  return `<button type="${type}" class="button button-${variant} ${className}" ${attrs}>${iconName ? icon(iconName) : ''}<span>${label}</span></button>`;
}

export function statusLabel(status) {
  return ({ success: '成功', failed: '失败', warning: '告警', info: '普通', idle: '待机', running: '执行中' })[status] || '普通';
}

export function statusClass(status) {
  return `status-${status || 'info'}`;
}

export function statusIcon(status) {
  return ({ success: 'check', failed: 'close', warning: 'alert', info: 'bell', idle: 'pet', running: 'play' })[status] || 'bell';
}

export function formatEndpoint(value) {
  return String(value || '').replace(/\/$/, '');
}

export function globalEndpoint(state) {
  return `${formatEndpoint(state?.baseAddresses?.[0])}/api/hook`;
}

export function hookEndpoint(state, hook) {
  const base = formatEndpoint(state?.baseAddresses?.[0]);
  return `${base}/hook/${encodeURIComponent(hook?.id || '')}`;
}

export function notifyKeys() {
  return ['success', 'failed', 'warning', 'info'];
}

export function notifyCount(hooks, key) {
  return (hooks || []).filter((hook) => hook.notify?.[key] !== false).length;
}

export function timeText(value) {
  if (!value) return '—';
  return new Date(value).toLocaleString('zh-CN', { hour12: false });
}

export function toggle(checked, attrs = '') {
  return `<button type="button" class="toggle ${checked ? 'is-on' : ''}" aria-pressed="${checked ? 'true' : 'false'}" ${attrs}><span></span></button>`;
}

export function field(label, content, hint = '', className = '') {
  return `<label class="field ${className}"><span class="field-label">${label}</span>${content}${hint ? `<span class="field-hint">${hint}</span>` : ''}</label>`;
}

export function section(title, description, content, className = '') {
  return `<section class="panel settings-panel ${className}"><div class="panel-heading"><div><h2>${title}</h2>${description ? `<p>${description}</p>` : ''}</div></div><div class="panel-body">${content}</div></section>`;
}

export function emptyState(title, description, action = '') {
  return `<div class="empty-state">${icon('grid')}<strong>${title}</strong><p>${description}</p>${action}</div>`;
}

export function toast(message, tone = 'info') {
  const root = document.querySelector('#toast-root');
  if (!root) return;
  root.innerHTML = `<div class="toast toast-${tone}">${icon(tone === 'error' ? 'close' : tone === 'success' ? 'check' : 'info')}<span>${esc(message)}</span></div>`;
  window.clearTimeout(window.__hookToastTimer);
  window.__hookToastTimer = window.setTimeout(() => { root.innerHTML = ''; }, 3200);
}

export function codeExample(hook, state, type) {
  const url = hookEndpoint(state, hook);
  const token = hook?.token || 'HOOK_TOKEN';
  const payload = JSON.stringify({ status: 'success', title: '部署完成', message: '任务已完成', hook_id: hook?.id || 'hook-id' });
  if (type === 'powershell') {
    return `Invoke-RestMethod -Method Post -Uri '${url}' -Headers @{ Authorization = 'Bearer ${token}' } -ContentType 'application/json' -Body '${payload.replaceAll("'", "''")}'`;
  }
  if (type === 'python') {
    return `import requests\n\nrequests.post(\n    '${url}',\n    headers={'Authorization': 'Bearer ${token}'},\n    json=${payload}\n)`;
  }
  return `curl -X POST '${url}' \\\n+  -H 'Authorization: Bearer ${token}' \\\n+  -H 'Content-Type: application/json' \\\n+  -d '${payload}'`;
}
