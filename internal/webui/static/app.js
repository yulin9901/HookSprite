import { api, copyText } from './js/api.js';
import { toast } from './js/components.js';
import { hookDrawer, renderPage, renderSidebar, renderTopbar } from './js/views.js';

let state = null;
let page = location.hash.slice(1) || 'overview';
let drawer = null;
let searchTimer = 0;
let settingsTimer = 0;
const ui = { hookSearch: '', hookFilter: 'all', previewState: 'idle', previewBackground: 'light', codeType: 'curl' };
const validPages = new Set(['overview', 'hooks', 'character', 'notifications', 'app', 'diagnostics', 'about']);

function setPage(next) {
  page = validPages.has(next) ? next : 'overview';
  if (location.hash !== `#${page}`) history.replaceState(null, '', `#${page}`);
  drawer = null;
  render();
}

function render() {
  if (!state) return;
  document.querySelector('#sidebar').innerHTML = renderSidebar(state, page);
  document.querySelector('#topbar').innerHTML = renderTopbar(page, state);
  document.querySelector('#page-content').innerHTML = renderPage(page, state, ui);
  document.querySelector('#drawer-root').innerHTML = drawer ? hookDrawer(state, drawer.hook, drawer.mode, drawer.codeType) : '';
}

function renderPageOnly() {
  if (!state) return;
  document.querySelector('#page-content').innerHTML = renderPage(page, state, ui);
}

async function load(showError = true) {
  try {
    state = await api.state();
    render();
  } catch (error) {
    if (showError) toast(error.message, 'error');
  }
}

function findHook(id) {
  return state?.config?.hooks?.find((hook) => hook.id === id);
}

function openDrawer(id = '', mode = 'edit') {
  drawer = { hook: id ? findHook(id) : null, mode, codeType: ui.codeType };
  render();
}

function closeDrawer() {
  drawer = null;
  render();
}

async function updateSettings(patch, message = '设置已保存') {
  try {
    state = await api.settings(patch);
    render();
    toast(message, 'success');
  } catch (error) {
    toast(error.message, 'error');
  }
}

function settingPatch(path, value) {
  const [group, key] = path.split('.');
  if (!group || !key) return null;
  return { [group]: { [key]: value } };
}

async function handleAction(actionElement) {
  const action = actionElement.dataset.action;
  const id = actionElement.dataset.hookId;
  try {
    if (action === 'refresh') return load();
    if (action === 'add-hook') return openDrawer('', 'create');
    if (action === 'close-drawer') return closeDrawer();
    if (action === 'copy-global') {
      const endpoint = `${String(state.baseAddresses?.[0] || '').replace(/\/$/, '')}/api/hook`;
      await copyText(endpoint);
      return toast('全局接收地址已复制', 'success');
    }
    if (action === 'copy-hook') {
      const hook = findHook(id);
      const endpoint = `${String(state.baseAddresses?.[0] || '').replace(/\/$/, '')}/hook/${encodeURIComponent(id)}`;
      await copyText(endpoint);
      return toast(`「${hook?.name || id}」地址已复制`, 'success');
    }
    if (action === 'copy-token') {
      const hook = findHook(id);
      await copyText(hook?.token || '');
      return toast('Token 已复制', 'success');
    }
    if (action === 'edit') return openDrawer(id, 'edit');
    if (action === 'test') {
      await api.testHook(id, 'success');
      return toast('已发送当前 Hook 的成功测试通知', 'success');
    }
    if (action === 'delete' || action === 'delete-from-drawer') {
      if (!window.confirm('确定删除这个 Hook 吗？删除后地址和 Token 将失效。')) return;
      state = await api.deleteHook(id);
      drawer = null;
      render();
      return toast('Hook 已删除', 'success');
    }
    if (action === 'regenerate-token') {
      if (!window.confirm('重新生成 Token 后，旧 Token 会立即失效。继续吗？')) return;
      await api.regenerateToken(id);
      state = await api.state();
      if (drawer) drawer.hook = findHook(id);
      render();
      return toast('Token 已重新生成', 'success');
    }
    if (action === 'test-notification') {
      await api.testNotification('success');
      return toast('已发送成功测试提醒', 'success');
    }
    if (action === 'test-sound') {
      await api.testNotification('success');
      return toast('已发送测试提醒，声音是否播放取决于声音开关', 'success');
    }
    if (action === 'test-character') {
      await api.testNotification('success');
      return toast('已发送角色动画测试提醒', 'success');
    }
    if (action === 'toggle-character') {
      return updateSettings({ character: { enabled: !state.config.character.enabled } }, '桌面角色显示状态已更新');
    }
    if (action === 'reset-character') {
      if (!window.confirm('删除当前自定义角色素材并恢复默认角色吗？')) return;
      state = await api.resetCharacter();
      render();
      return toast('已恢复默认角色', 'success');
    }
    if (action === 'import-package') {
      document.querySelector('#package-input').click();
      return;
    }
    if (action === 'upload-animation') {
      const status = actionElement.dataset.uploadState;
      if (status === 'running') return toast('执行中动画暂未配置', 'info');
      const input = document.querySelector('#asset-input');
      input.dataset.uploadState = status;
      input.value = '';
      input.click();
      return;
    }
    if (action === 'copy-diagnostics') {
      await copyText(actionElement.dataset.diagnostics || '');
      return toast('诊断信息已复制', 'success');
    }
  } catch (error) {
    toast(error.message, 'error');
  }
}

async function handleSetting(element) {
  const path = element.dataset.setting;
  let value = element.value;
  if (element.type === 'number' || path.endsWith('port') || path.endsWith('durationMs')) value = Number(value);
  if (path === 'notifications.durationMs') value = Number(value);
  await updateSettings(settingPatch(path, value));
}

async function handleToggle(element) {
  const path = element.dataset.settingToggle || element.dataset.notifyGlobal;
  const next = element.type === 'checkbox' ? element.checked : element.getAttribute('aria-pressed') !== 'true';
  if (element.type !== 'checkbox') element.setAttribute('aria-pressed', String(next));
  const patch = settingPatch(path.startsWith('notifications.') ? path : path.includes('.') ? path : `notifications.${path}`, next);
  if (path === 'listener.enabled') patch.listener = { enabled: next };
  if (path === 'character.enabled') patch.character = { enabled: next };
  if (path === 'character.alwaysOnTop') patch.character = { alwaysOnTop: next };
  if (path === 'character.clickThrough') patch.character = { clickThrough: next };
  if (path === 'app.autoStart') patch.app = { autoStart: next };
  if (path === 'app.minimizeToTray') patch.app = { minimizeToTray: next };
  if (path === 'notifications.system' || path === 'notifications.sound' || path === 'notifications.character' || ['system', 'sound', 'character'].includes(path)) patch.notifications = { [path.replace('notifications.', '')]: next };
  await updateSettings(patch);
}

function scheduleSetting(path, value) {
  window.clearTimeout(settingsTimer);
  settingsTimer = window.setTimeout(() => {
    if (path === 'character.width') return updateSettings({ character: { width: value, height: value } });
    return updateSettings(settingPatch(path, value));
  }, 220);
}

function handleHookSearch(element) {
  ui.hookSearch = element.value;
  window.clearTimeout(searchTimer);
  searchTimer = window.setTimeout(renderPageOnly, 120);
}

async function submitHook(form) {
  const data = new FormData(form);
  const notify = {};
  for (const key of ['success', 'failed', 'warning', 'info']) notify[key] = data.has(`notify-${key}`);
  const enabledButton = form.querySelector('[data-form-toggle="enabled"]');
  const input = { name: data.get('name'), enabled: enabledButton?.getAttribute('aria-pressed') === 'true', note: data.get('note'), notify };
  try {
    if (form.dataset.mode === 'create') {
      input.id = data.get('id');
      await api.createHook(input);
      toast('Hook 已创建', 'success');
    } else {
      await api.updateHook(form.dataset.hookId, input);
      toast('Hook 已保存', 'success');
    }
    state = await api.state();
    drawer = null;
    render();
  } catch (error) {
    toast(error.message, 'error');
  }
}

async function onAssetSelected(input) {
  const file = input.files?.[0];
  const status = input.dataset.uploadState;
  if (!file || !status) return;
  try {
    state = await api.uploadAnimation(status, file);
    render();
    toast(`${status} 素材已更新`, 'success');
  } catch (error) {
    toast(error.message, 'error');
  }
}

function onPackageSelected(input) {
  if (input.files?.length) toast('角色包导入暂未支持；页面已预留 pet.json + spritesheet.webp 结构。', 'info');
  input.value = '';
}

document.addEventListener('click', async (event) => {
  const pageButton = event.target.closest('[data-page]');
  if (pageButton) return setPage(pageButton.dataset.page);
  const actionElement = event.target.closest('[data-action]');
  if (actionElement) {
    if (actionElement.dataset.action === 'close-drawer' && event.target.closest('[data-drawer]')) return;
    return handleAction(actionElement);
  }
  const hookAction = event.target.closest('[data-hook-action]');
  if (hookAction) return handleAction({ dataset: { action: hookAction.dataset.hookAction, hookId: hookAction.dataset.hookId } });
  const previewState = event.target.closest('[data-preview-state]');
  if (previewState) { ui.previewState = previewState.dataset.previewState; return renderPageOnly(); }
  const background = event.target.closest('[data-preview-background]');
  if (background) { ui.previewBackground = background.dataset.previewBackground; return renderPageOnly(); }
  const codeTab = event.target.closest('[data-code-type]');
  if (codeTab && drawer) { drawer.codeType = codeTab.dataset.codeType; return render(); }
  const formToggle = event.target.closest('[data-form-toggle]');
  if (formToggle) {
    const pressed = formToggle.getAttribute('aria-pressed') === 'true';
    formToggle.setAttribute('aria-pressed', String(!pressed));
  }
  const settingToggle = event.target.closest('[data-setting-toggle], [data-notify-global]');
  if (settingToggle) return handleToggle(settingToggle);
});

document.addEventListener('input', (event) => {
  if (event.target.matches('[data-hook-search]')) handleHookSearch(event.target);
  if (event.target.matches('[data-setting-range]')) {
    const path = event.target.dataset.settingRange;
    let value = Number(event.target.value);
    if (path === 'character.opacity') value = Math.max(0.3, Math.min(1, value));
    scheduleSetting(path, value);
    const output = event.target.parentElement.querySelector('output');
    if (output) output.textContent = path === 'character.opacity' ? `${Math.round(value * 100)}%` : `${value} px`;
  }
});

document.addEventListener('change', async (event) => {
  if (event.target.matches('[data-hook-filter]')) { ui.hookFilter = event.target.value; return renderPageOnly(); }
  if (event.target.matches('[data-setting]')) return handleSetting(event.target);
  if (event.target.matches('[data-position]')) {
    const x = Number(document.querySelector('[data-position="x"]')?.value);
    const y = Number(document.querySelector('[data-position="y"]')?.value);
    if (Number.isFinite(x) && Number.isFinite(y)) return updateSettings({ character: { position: { x, y } } }, '默认位置已保存');
  }
  if (event.target.matches('#asset-input')) return onAssetSelected(event.target);
  if (event.target.matches('#package-input')) return onPackageSelected(event.target);
});

document.addEventListener('submit', (event) => {
  if (event.target.matches('#hook-form')) { event.preventDefault(); return submitHook(event.target); }
});

window.addEventListener('hashchange', () => setPage(location.hash.slice(1)));
document.addEventListener('keydown', (event) => { if (event.key === 'Escape' && drawer) closeDrawer(); });

load();
window.setInterval(() => { if (!drawer) load(false); }, 5000);
