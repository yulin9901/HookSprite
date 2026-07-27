async function request(path, options = {}) {
  const isForm = options.body instanceof FormData;
  const headers = isForm ? { ...(options.headers || {}) } : { 'Content-Type': 'application/json', ...(options.headers || {}) };
  const response = await fetch(path, {
    credentials: 'same-origin',
    headers,
    ...options,
  });
  const text = await response.text();
  let data = null;
  try {
    data = text ? JSON.parse(text) : null;
  } catch {
    data = { error: text || '服务器返回了无效数据' };
  }
  if (!response.ok) throw new Error(data?.error || `请求失败（${response.status}）`);
  return data;
}

export const api = {
  state: () => request('/api/state'),
  settings: (patch) => request('/api/settings', { method: 'POST', body: JSON.stringify(patch) }),
  createHook: (input) => request('/api/hooks', { method: 'POST', body: JSON.stringify(input) }),
  updateHook: (id, input) => request(`/api/hooks/${encodeURIComponent(id)}`, { method: 'PUT', body: JSON.stringify(input) }),
  deleteHook: (id) => request(`/api/hooks/${encodeURIComponent(id)}`, { method: 'DELETE' }),
  regenerateToken: (id) => request(`/api/hooks/${encodeURIComponent(id)}/token`, { method: 'POST' }),
  testHook: (id, status) => request(`/api/hooks/${encodeURIComponent(id)}/test`, { method: 'POST', body: JSON.stringify({ status }) }),
  testNotification: (status) => request('/api/test', { method: 'POST', body: JSON.stringify({ status }) }),
  uploadAnimation: (status, file) => {
    const body = new FormData();
    body.append('file', file);
    return request(`/api/character/upload?state=${encodeURIComponent(status)}`, {
      method: 'POST',
      headers: {},
      body,
    });
  },
  resetCharacter: () => request('/api/character/reset', { method: 'POST' }),
};

export async function copyText(value) {
  await navigator.clipboard.writeText(value);
}
