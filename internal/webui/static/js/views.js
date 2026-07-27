import {
  button, codeExample, emptyState, esc, field, globalEndpoint, hookEndpoint, icon,
  notifyCount, notifyKeys, section, statusClass, statusIcon, statusLabel, timeText, toggle,
} from './components.js';

const pageMeta = {
  overview: ['概览', '查看 HookSprite 当前运行状态和快捷操作', 'grid'],
  hooks: ['Hook 管理', '创建、测试和管理你的 Hook 接收地址', 'link'],
  character: ['桌面角色', '管理角色素材、动画状态和桌面显示方式', 'pet'],
  notifications: ['通知设置', '配置收到 Hook 后的系统、声音和角色提醒', 'bell'],
  app: ['应用设置', '管理监听服务、启动行为和安全边界', 'settings'],
  diagnostics: ['帮助与诊断', '查看运行环境并执行基础诊断操作', 'help'],
  about: ['关于', 'HookSprite 桌面提醒工具', 'info'],
};

const statusNames = { success: '成功', failed: '失败', warning: '告警', info: '普通' };

export function getPageMeta(page) {
  return pageMeta[page] || pageMeta.overview;
}

export function renderSidebar(state, page) {
  const config = state?.config || {};
  const listener = state?.listenerState || {};
  const running = listener.running;
  const address = listener.host === '0.0.0.0' ? (state?.baseAddresses?.[0] || '') : `http://127.0.0.1:${listener.port || config.listener?.port || '—'}`;
  const navItem = (id, label, iconName) => `<button class="nav-item ${page === id ? 'is-active' : ''}" data-page="${id}">${icon(iconName)}<span>${label}</span></button>`;
  return `<div class="brand"><span class="brand-mark">${icon('bell')}</span><div><strong>HookSprite</strong><small>桌面提醒器</small></div></div>
    <nav class="sidebar-nav">
      <div class="nav-group"><div class="nav-label">工作区</div>
      ${navItem('overview', '概览', 'grid')}
      ${navItem('hooks', 'Hook 管理', 'link')}
      ${navItem('character', '桌面角色', 'pet')}
      ${navItem('notifications', '通知设置', 'bell')}
      </div><div class="nav-group"><div class="nav-label">系统</div>
      ${navItem('app', '应用设置', 'settings')}
      ${navItem('diagnostics', '帮助与诊断', 'help')}
      ${navItem('about', '关于', 'info')}
      </div>
    </nav>
    <div class="sidebar-footer">
      <div class="runtime-status"><span class="status-dot ${running ? 'is-running' : 'is-error'}"></span><span>${running ? 'Hook 监听中' : '监听异常'}</span></div>
      <div class="runtime-address" title="${esc(address)}">${esc(address || '尚未启动')}</div>
      <div class="runtime-meta"><span>版本 ${esc(state?.appVersion || '—')}</span><span>${running ? '服务正常' : '请检查端口'}</span></div>
    </div>`;
}

export function renderTopbar(page, state) {
  const meta = getPageMeta(page);
  return `<div class="topbar-title"><span class="topbar-icon">${icon(meta[2])}</span><div><h1>${meta[0]}</h1><p>${meta[1]}</p></div></div>
    <div class="topbar-actions"><span class="connection-pill ${state?.listenerState?.running ? 'is-ok' : 'is-bad'}"><i></i>${state?.listenerState?.running ? '服务运行中' : '服务异常'}</span><button class="icon-button" title="刷新状态" data-action="refresh">${icon('refresh')}</button></div>`;
}

function statusCard(title, value, detail, iconName, tone = '') {
  return `<article class="status-card ${tone}"><div class="status-card-icon">${icon(iconName)}</div><div class="status-card-copy"><span>${title}</span><strong>${value}</strong><small>${detail}</small></div></article>`;
}

export function overview(state) {
  const cfg = state.config;
  const listener = state.listenerState;
  const hooks = cfg.hooks || [];
  const enabledHooks = hooks.filter((hook) => hook.enabled).length;
  const character = state.characterState || {};
  const characterEnabled = Boolean(cfg.character?.enabled && cfg.notifications?.character);
  const characterStatus = character.status && character.status !== 'idle' ? statusLabel(character.status) : '待机';
  const serviceValue = listener.running ? '运行中' : '异常';
  const endpoint = globalEndpoint(state);
  return `<div class="page-scroll overview-page">
    <div class="status-grid">
      ${statusCard('Hook 服务', serviceValue, `${listener.host || '—'}:${listener.port || '—'}`, listener.running ? 'check' : 'alert', listener.running ? 'tone-success' : 'tone-danger')}
      ${statusCard('Hook 数量', `${enabledHooks} / ${hooks.length}`, '已启用 / 总数量', 'link', 'tone-purple')}
      ${statusCard('桌面角色', characterEnabled ? (cfg.character?.packageName || '当前角色') : '已隐藏', characterEnabled ? `当前状态：${characterStatus}` : '角色提醒已关闭', 'pet', characterEnabled ? 'tone-blue' : 'tone-muted')}
    </div>
    <section class="panel quick-panel"><div class="panel-heading"><div><h2>快速操作</h2><p>常用操作可以直接从这里完成</p></div></div><div class="quick-actions">
      ${button('新增 Hook', { iconName: 'plus', variant: 'primary', attrs: 'data-action="add-hook"' })}
      ${button('发送测试通知', { iconName: 'play', attrs: 'data-action="test-notification"' })}
      ${button('复制全局接收地址', { iconName: 'copy', attrs: 'data-action="copy-global"' })}
      ${button(characterEnabled ? '隐藏桌面角色' : '显示桌面角色', { iconName: 'pet', attrs: 'data-action="toggle-character"' })}
    </div></section>
    <div class="overview-compact-grid">
      <section class="panel compact-module"><div class="panel-heading"><div><h2>当前服务</h2><p>只有真正需要操作的信息</p></div></div><div class="compact-module-body"><div class="service-line"><span class="status-dot ${listener.running ? 'is-running' : 'is-error'}"></span><strong>${listener.running ? 'Hook 服务运行中' : 'Hook 服务异常'}</strong><span>${listener.host || '—'}:${listener.port || '—'}</span></div><div class="endpoint-inline"><code>${esc(endpoint)}</code>${button('复制', { iconName: 'copy', attrs: 'data-action="copy-global"' })}</div></div></section>
      <section class="panel compact-module"><div class="panel-heading"><div><h2>提醒概况</h2><p>全局开关状态</p></div></div><div class="compact-facts"><span class="compact-fact ${cfg.notifications?.system ? 'is-on' : ''}"><i></i>系统通知</span><span class="compact-fact ${cfg.notifications?.sound ? 'is-on' : ''}"><i></i>声音提醒</span><span class="compact-fact ${characterEnabled ? 'is-on' : ''}"><i></i>桌面角色</span><span class="compact-fact ${cfg.listener?.host === '0.0.0.0' ? 'is-on' : ''}"><i></i>局域网访问</span></div></section>
    </div>
  </div>`;
}

function notifyBadges(hook) {
  return notifyKeys().filter((key) => hook.notify?.[key] !== false).map((key) => `<span class="mini-badge ${statusClass(key)}">${statusNames[key]}</span>`).join('') || '<span class="muted">未启用提醒</span>';
}

function hookCard(state, hook) {
  const endpoint = hookEndpoint(state, hook);
  return `<article class="hook-card" data-hook-id="${esc(hook.id)}">
    <div class="hook-card-main"><div class="hook-avatar ${hook.enabled ? 'is-enabled' : ''}">${icon('link')}</div><div class="hook-card-title"><div><h3>${esc(hook.name || hook.id)}</h3><span class="hook-id">${esc(hook.id)}</span></div><span class="enabled-pill ${hook.enabled ? 'is-on' : ''}"><i></i>${hook.enabled ? '已启用' : '已停用'}</span></div></div>
    <div class="hook-address"><span>独立接收地址</span><code title="${esc(endpoint)}">${esc(endpoint)}</code></div>
    <div class="hook-reminders"><span>提醒类型</span><div>${notifyBadges(hook)}</div></div>
    <div class="hook-actions"><button class="text-button" data-hook-action="copy" data-hook-id="${esc(hook.id)}">${icon('copy')}复制</button><button class="text-button" data-hook-action="test" data-hook-id="${esc(hook.id)}">${icon('play')}测试</button><button class="text-button" data-hook-action="edit" data-hook-id="${esc(hook.id)}">${icon('edit')}编辑</button><button class="text-button danger" data-hook-action="delete" data-hook-id="${esc(hook.id)}">${icon('trash')}删除</button></div>
  </article>`;
}

export function hooksPage(state, ui) {
  const hooks = (state.config.hooks || []).filter((hook) => {
    const query = (ui.hookSearch || '').trim().toLowerCase();
    const matchesText = !query || `${hook.name} ${hook.id}`.toLowerCase().includes(query);
    const filter = ui.hookFilter || 'all';
    const matchesFilter = filter === 'all' || (filter === 'enabled' && hook.enabled) || (filter === 'disabled' && !hook.enabled);
    return matchesText && matchesFilter;
  });
  const endpoint = globalEndpoint(state);
  return `<div class="page-scroll hooks-page">
    <div class="page-toolbar"><div class="toolbar-search">${icon('search')}<input data-hook-search value="${esc(ui.hookSearch || '')}" placeholder="搜索名称或 Hook ID"></div><label class="select-wrap">${icon('filter')}<select data-hook-filter><option value="all" ${ui.hookFilter === 'all' ? 'selected' : ''}>全部状态</option><option value="enabled" ${ui.hookFilter === 'enabled' ? 'selected' : ''}>已启用</option><option value="disabled" ${ui.hookFilter === 'disabled' ? 'selected' : ''}>已停用</option></select></label>${button('新增 Hook', { iconName: 'plus', variant: 'primary', attrs: 'data-action="add-hook"' })}</div>
    <div class="endpoint-strip"><div class="endpoint-strip-icon">${icon('globe')}</div><div><span>全局接收地址</span><code>${esc(endpoint)}</code></div><div class="endpoint-strip-actions">${button('复制地址', { iconName: 'copy', attrs: 'data-action="copy-global"' })}</div></div>
    <div class="list-heading"><div><h2>Hook 列表</h2><span>${hooks.length} 个结果</span></div><span class="list-tip">每个 Hook 都有独立地址和 Token</span></div>
    ${hooks.length ? '<div class="hook-list-head"><span>Hook 信息</span><span>独立接收地址</span><span>提醒类型</span><span>操作</span></div>' : ''}
    <div class="hook-list">${hooks.length ? hooks.map((hook) => hookCard(state, hook)).join('') : emptyState('没有匹配的 Hook', '尝试调整搜索条件，或新建一个 Hook。', button('新增 Hook', { iconName: 'plus', variant: 'primary', attrs: 'data-action="add-hook"' }))}</div>
  </div>`;
}

function statusCheckbox(key, hook) {
  const checked = hook?.notify?.[key] !== false;
  return `<label class="status-option ${statusClass(key)}"><input type="checkbox" name="notify-${key}" ${checked ? 'checked' : ''}><span class="status-option-mark">${icon(statusIcon(key))}</span><span>${statusNames[key]}提醒</span></label>`;
}

export function hookDrawer(state, hook, mode = 'edit', codeType = 'curl') {
  const isNew = mode === 'create';
  const current = hook || { id: '', name: '', enabled: true, token: '', notify: { success: true, failed: true, warning: true, info: true }, note: '' };
  const endpoint = isNew ? '保存后生成独立地址' : hookEndpoint(state, current);
  return `<div class="drawer-backdrop" data-action="close-drawer"><aside class="drawer" role="dialog" aria-modal="true" data-drawer>
    <div class="drawer-header"><div><span class="eyebrow">${isNew ? '创建配置' : 'Hook 配置'}</span><h2>${isNew ? '新增 Hook' : `编辑 ${esc(current.name || current.id)}`}</h2></div><button class="icon-button" data-action="close-drawer" title="关闭">${icon('close')}</button></div>
    <form id="hook-form" class="drawer-body" data-hook-id="${esc(current.id)}" data-mode="${mode}">
      <div class="drawer-section"><div class="drawer-section-title"><h3>基本信息</h3><span class="drawer-status">${toggle(current.enabled, 'data-form-toggle="enabled"')}<span>启用</span></span></div>
        ${field('名称', `<input name="name" value="${esc(current.name)}" required maxlength="80" placeholder="例如：生产部署">`)}
        ${field('Hook ID', `<input name="id" value="${esc(current.id)}" ${isNew ? '' : 'readonly'} pattern="[a-zA-Z0-9._-]+" placeholder="例如：deploy-prod">`, isNew ? '只允许字母、数字、点、下划线和短横线' : 'Hook ID 创建后不可修改')}
        ${field('独立接收地址', `<div class="input-with-action"><input value="${esc(endpoint)}" readonly>${!isNew ? button('复制', { iconName: 'copy', attrs: `data-action="copy-hook" data-hook-id="${esc(current.id)}"` }) : ''}</div>`, isNew ? '保存后生成独立地址' : '支持 POST /hook/{id}')}
      </div>
      <div class="drawer-section"><div class="drawer-section-title"><h3>Token</h3>${!isNew ? button('重新生成', { iconName: 'refresh', attrs: `data-action="regenerate-token" data-hook-id="${esc(current.id)}"` }) : ''}</div>${isNew ? '<p class="inline-hint">保存后会自动生成随机 Token，可在这里复制和重新生成。</p>' : ''}
        <div class="input-with-action"><input name="token" value="${esc(current.token || '保存后生成') }" readonly><button type="button" class="icon-button" ${isNew ? 'disabled' : `data-action="copy-token" data-hook-id="${esc(current.id)}"`}>${icon('copy')}</button></div><p class="security-note">Token 只用于请求鉴权，请不要提交到公开日志或仓库。</p>
      </div>
      <div class="drawer-section"><div class="drawer-section-title"><h3>提醒类型</h3><span class="inline-hint">按 Hook 控制是否接收该状态</span></div><div class="status-options">${notifyKeys().map((key) => statusCheckbox(key, current)).join('')}</div></div>
      <div class="drawer-section">${field('备注', `<textarea name="note" rows="3" maxlength="300" placeholder="记录这个 Hook 的用途">${esc(current.note || '')}</textarea>`, '备注只保存在本地配置中')}</div>
      <details class="code-disclosure"><summary>${icon('code')}调用示例 <span>默认折叠</span>${icon('chevron')}</summary><div class="code-tabs">${['curl', 'powershell', 'python'].map((type) => `<button type="button" class="code-tab ${codeType === type ? 'is-active' : ''}" data-code-type="${type}">${type === 'curl' ? 'Shell curl' : type === 'powershell' ? 'PowerShell' : 'Python'}</button>`).join('')}</div><pre><code data-code-output>${esc(codeExample(current, state, codeType))}</code></pre><p class="code-note">示例中的 Token 是当前配置中的真实 Token，请仅在可信环境中复制使用。</p></details>
      <div class="drawer-footer">${!isNew ? button('删除 Hook', { variant: 'danger-ghost', iconName: 'trash', attrs: `data-action="delete-from-drawer" data-hook-id="${esc(current.id)}"` }) : '<span></span>'}<div class="drawer-footer-actions">${button('取消', { attrs: 'data-action="close-drawer"' })}${button(isNew ? '创建 Hook' : '保存修改', { variant: 'primary', type: 'submit' })}</div></div>
    </form>
  </aside></div>`;
}

function previewStateButton(value, label, selected) {
  return `<button type="button" class="preview-state ${selected === value ? 'is-active' : ''}" data-preview-state="${value}">${icon(statusIcon(value))}<span>${label}</span></button>`;
}

export function characterPage(state, ui) {
  const cfg = state.config;
  const selected = ui.previewState || 'idle';
  const canPreview = selected !== 'running';
  const imageState = canPreview ? selected : 'idle';
  const packageName = cfg.character?.packageName || '默认角色';
  const imageURL = `/api/character/image?state=${imageState}&v=${state.characterState?.eventVersion || 0}`;
  const animationPath = cfg.character?.animations?.[selected];
  return `<div class="page-scroll character-page">
    <div class="character-layout">
      <section class="panel role-panel"><div class="panel-heading"><div><h2>角色列表</h2><p>当前角色包</p></div></div><div class="role-list"><button class="role-item is-active"><span class="role-thumb">${icon('pet')}</span><span><strong>${esc(packageName)}</strong><small>${cfg.character?.animations ? '本地动画素材' : '默认素材'}</small></span><span class="role-current">当前</span></button></div><div class="role-actions">${button('导入角色包', { iconName: 'folder', attrs: 'data-action="import-package"' })}${button('删除自定义角色', { iconName: 'trash', variant: 'danger-ghost', attrs: 'data-action="reset-character"' })}</div><div class="package-reserved"><strong>角色包结构预留</strong><code>pet.json + spritesheet.webp</code><p>当前版本仍使用 GIF/PNG 状态素材；精灵图逐帧导入暂未支持。</p></div></section>
      <section class="panel character-preview-panel"><div class="panel-heading"><div><h2>动画预览</h2><p>切换状态查看当前角色素材</p></div><span class="preview-badge">${cfg.character?.enabled ? '桌面显示已开启' : '桌面显示已关闭'}</span></div><div class="preview-stage preview-${ui.previewBackground || 'light'}"><div class="preview-grid"></div><img class="character-image" src="${imageURL}" alt="${esc(packageName)} ${statusLabel(imageState)}预览">${!canPreview ? '<span class="unsupported-overlay">执行中状态暂未配置</span>' : ''}</div><div class="preview-states">${previewStateButton('idle', '待机', selected)}${previewStateButton('running', '执行中', selected)}${previewStateButton('success', '成功', selected)}${previewStateButton('failed', '失败', selected)}${previewStateButton('warning', '告警', selected)}</div><div class="preview-backgrounds"><span>预览背景</span><button class="${(ui.previewBackground || 'light') === 'light' ? 'is-active' : ''}" data-preview-background="light">浅色</button><button class="${ui.previewBackground === 'dark' ? 'is-active' : ''}" data-preview-background="dark">深色</button><button class="${ui.previewBackground === 'desktop' ? 'is-active' : ''}" data-preview-background="desktop">模拟桌面</button></div><div class="asset-row"><span>${statusLabel(selected)}素材</span><code>${esc(animationPath || (selected === 'running' ? '暂未配置' : '使用默认素材'))}</code><button class="text-button" data-action="upload-animation" data-upload-state="${selected}" ${selected === 'running' ? 'disabled' : ''}>${icon('folder')}更换</button></div></section>
      <section class="panel display-panel"><div class="panel-heading"><div><h2>桌面显示</h2><p>这些配置会直接影响角色窗口</p></div></div><div class="display-fields">
        ${field('显示角色', `<span class="field-control-line">${toggle(Boolean(cfg.character?.enabled), 'data-setting-toggle="character.enabled"')}<span>${cfg.character?.enabled ? '已开启' : '已关闭'}</span></span>`)}
        ${field('角色大小', `<div class="range-line"><input type="range" min="120" max="520" step="10" value="${cfg.character?.width || 260}" data-setting-range="character.width"><output>${cfg.character?.width || 260} px</output></div>`, '宽高保持一致')}
        ${field('透明度', `<div class="range-line"><input type="range" min="0.3" max="1" step="0.05" value="${cfg.character?.opacity || 0.96}" data-setting-range="character.opacity"><output>${Math.round((cfg.character?.opacity || 0.96) * 100)}%</output></div>`)}
        ${field('窗口行为', `<span class="field-control-line">${toggle(Boolean(cfg.character?.alwaysOnTop), 'data-setting-toggle="character.alwaysOnTop"')}<span>始终置顶</span></span><span class="field-control-line">${toggle(Boolean(cfg.character?.clickThrough), 'data-setting-toggle="character.clickThrough"')}<span>鼠标穿透</span></span>`)}
        ${field('默认位置', `<div class="position-grid"><input type="number" value="${cfg.character?.position?.x ?? ''}" placeholder="自动" data-position="x"><input type="number" value="${cfg.character?.position?.y ?? ''}" placeholder="自动" data-position="y"></div>`, '角色也可以直接在桌面拖动')}
        ${field('提醒动画', `<select data-setting="notifications.durationMs"><option value="3000" ${cfg.notifications?.durationMs === 3000 ? 'selected' : ''}>3 秒</option><option value="5000" ${cfg.notifications?.durationMs === 5000 ? 'selected' : ''}>5 秒</option><option value="8000" ${cfg.notifications?.durationMs === 8000 ? 'selected' : ''}>8 秒</option><option value="10000" ${cfg.notifications?.durationMs === 10000 ? 'selected' : ''}>10 秒</option></select>`, '结束后自动恢复待机')}
        <div class="unsupported-box">${icon('info')}<span>“自动恢复待机”当前由提醒持续时间控制，单独开关暂未支持。</span></div>
      </div></section>
    </div>
  </div>`;
}

function methodChecks(config, key) {
  const methods = [
    ['system', 'Windows 通知', config.notifications?.system],
    ['sound', '声音', config.notifications?.sound],
    ['character', '桌面角色动画', config.notifications?.character],
  ];
  return methods.map(([, label, enabled]) => `<span class="method-pill ${enabled ? 'is-on' : ''}"><i></i>${label}</span>`).join('');
}

export function notificationsPage(state) {
  const cfg = state.config;
  const hooks = cfg.hooks || [];
  const statusRows = notifyKeys().map((key) => `<div class="behavior-row"><div class="behavior-status ${statusClass(key)}">${icon(statusIcon(key))}<strong>${statusNames[key]}通知</strong></div><div class="behavior-methods">${methodChecks(cfg, key)}</div><span class="behavior-note">${notifyCount(hooks, key)} 个 Hook 已启用</span></div>`).join('');
  return `<div class="page-scroll settings-page notifications-page"><div class="settings-columns">
    ${section('系统通知', '收到 Hook 后显示 Windows 系统通知。', `<div class="settings-form-grid">${field('系统通知', `<span class="field-control-line">${toggle(Boolean(cfg.notifications?.system), 'data-notify-global="system"')}<span>${cfg.notifications?.system ? '已开启' : '已关闭'}</span></span>`)}${field('通知持续时间', `<select data-setting="notifications.durationMs"><option value="3000" ${cfg.notifications?.durationMs === 3000 ? 'selected' : ''}>3 秒</option><option value="5000" ${cfg.notifications?.durationMs === 5000 ? 'selected' : ''}>5 秒</option><option value="8000" ${cfg.notifications?.durationMs === 8000 ? 'selected' : ''}>8 秒</option><option value="10000" ${cfg.notifications?.durationMs === 10000 ? 'selected' : ''}>10 秒</option></select>`)}${field('通知点击行为', '<select disabled><option>暂未支持：由 Windows 通知中心处理</option></select>')}${field('显示服务器地址', '<span class="field-control-line"><span class="toggle is-on is-disabled"><span></span></span><span>协议提供地址时显示</span></span>', '当前由桌面提醒桥接层自动附带')}${field('显示任务耗时', '<span class="field-control-line"><span class="toggle is-on is-disabled"><span></span></span><span>请求提供耗时时显示</span></span>')}</div>`)}
    ${section('声音提醒', '为不同状态使用内置声音；自定义音频配置暂未开放。', `<div class="settings-form-grid">${field('声音提醒', `<span class="field-control-line">${toggle(Boolean(cfg.notifications?.sound), 'data-notify-global="sound"')}<span>${cfg.notifications?.sound ? '已开启' : '已关闭'}</span></span>`)}${field('成功声音', '<select disabled><option>success.wav（内置）</option></select>')}${field('失败声音', '<select disabled><option>failed.wav（内置）</option></select>')}${field('告警声音', '<select disabled><option>warning.wav（内置）</option></select>')}<div class="volume-row"><label class="field"><span class="field-label">音量</span><div class="range-line"><input type="range" min="0" max="100" value="80" disabled><output>暂未支持</output></div></label>${button('播放测试', { iconName: 'play', attrs: 'data-action="test-sound"' })}</div></div>`)}
  </div>
  ${section('状态行为', '全局提醒方式由上面的开关控制；单个 Hook 是否接收某种状态，请在 Hook 编辑器中设置。', `<div class="behavior-table"><div class="behavior-head"><span>状态</span><span>全局提醒方式</span><span>Hook 覆盖</span></div>${statusRows}</div>`)}
  </div>`;
}

export function appSettingsPage(state) {
  const cfg = state.config;
  const listener = state.listenerState;
  const lan = cfg.listener?.host === '0.0.0.0';
  const addresses = (state.baseAddresses || []).map((address) => `<code>${esc(address)}/hook/{hook_id}</code>`).join('') || '<span class="muted">暂无可访问地址</span>';
  return `<div class="page-scroll settings-page"><div class="settings-columns">
    ${section('监听服务', '决定 Hook 服务从哪里接收请求。修改端口后会自动重启监听服务。', `<div class="settings-form-grid">${field('监听地址', `<select data-setting="listener.host"><option value="127.0.0.1" ${!lan ? 'selected' : ''}>127.0.0.1</option><option value="0.0.0.0" ${lan ? 'selected' : ''}>0.0.0.0</option></select>`, lan ? '允许局域网设备访问' : '仅本机访问')}${field('监听端口', `<input type="number" min="1024" max="65535" value="${cfg.listener?.port || 18080}" data-setting="listener.port">`)}${field('监听服务', `<span class="field-control-line">${toggle(Boolean(cfg.listener?.enabled), 'data-setting-toggle="listener.enabled"')}<span>${listener.running ? '正在监听' : '未运行'}</span></span>`)}${field('自动配置 Windows 防火墙', '<span class="unsupported-line">暂未支持，请手动放行监听端口</span>')}${field('当前可访问地址', `<div class="address-list">${addresses}</div>`)} </div><div class="info-box">${icon('info')}<div><strong>监听地址说明</strong><p><code>127.0.0.1</code> 表示仅本机访问；<code>0.0.0.0</code> 表示允许局域网设备访问。开放局域网访问时，请同时确认 Windows 防火墙和 Token 配置。</p></div></div>`)}
    ${section('启动行为', '控制应用启动和关闭窗口时的行为。', `<div class="settings-form-grid single">${field('开机启动', `<span class="field-control-line">${toggle(Boolean(cfg.app?.autoStart), 'data-setting-toggle="app.autoStart"')}<span>${cfg.app?.autoStart ? '已开启' : '已关闭'}</span></span>`)}${field('启动后最小化到托盘', `<span class="field-control-line">${toggle(Boolean(cfg.app?.minimizeToTray), 'data-setting-toggle="app.minimizeToTray"')}<span>${cfg.app?.minimizeToTray ? '已开启' : '已关闭'}</span></span>`)}${field('关闭窗口时最小化到托盘', '<span class="unsupported-line">暂未支持，当前关闭窗口行为由桌面程序处理</span>')}${field('启动时显示桌面角色', `<span class="field-control-line">${toggle(Boolean(cfg.character?.enabled), 'data-setting-toggle="character.enabled"')}<span>${cfg.character?.enabled ? '已开启' : '已关闭'}</span></span>`)}</div>`)}
  </div>
  ${section('安全配置', '当前 Hook 服务的安全限制是固定策略，避免在页面中重复维护一份不生效的配置。', `<div class="security-grid"><div class="security-item">${icon('shield')}<div><strong>Token 验证</strong><span class="good-text">已启用</span><small>每个 Hook 请求都必须提供有效 Token</small></div></div><div class="security-item">${icon('code')}<div><strong>请求体大小限制</strong><span>256 KB</span><small>超过限制的请求会被拒绝</small></div></div><div class="security-item">${icon('refresh')}<div><strong>请求频率限制</strong><span>60 次 / 分钟 / IP</span><small>固定限流策略</small></div></div><div class="security-item is-muted">${icon('globe')}<div><strong>IP 白名单</strong><span>暂未支持</span><small>当前请使用 Token 控制访问</small></div></div></div>`)}
  </div>`;
}

function diagnosticRow(label, value, tone = 'neutral', detail = '') {
  return `<div class="diagnostic-row"><div><span>${label}</span>${detail ? `<small>${detail}</small>` : ''}</div><strong class="diagnostic-value ${tone}"><i></i>${value}</strong></div>`;
}

export function diagnosticsPage(state) {
  const cfg = state.config;
  const listener = state.listenerState;
  const character = state.characterState || {};
  const characterWindow = cfg.character?.enabled && cfg.notifications?.character ? (character.status ? '运行状态可读取' : '已启用，等待状态') : '已关闭';
  const diagnosticsText = [
    `HookSprite ${state.appVersion || ''}`,
    `Hook 服务：${listener.running ? '运行中' : '异常'}`,
    `监听：${listener.host}:${listener.port}`,
    `Hook 数量：${(cfg.hooks || []).length}`,
    `桌面角色：${characterWindow}`,
    'Windows 防火墙：暂未接入检测',
    '通知权限：由 Windows 管理，暂未接入检测',
    '不会记录通知历史、Hook 消息正文或 Token。',
  ].join('\n');
  return `<div class="page-scroll diagnostics-page"><div class="diagnostics-layout"><div>
    ${section('运行诊断', '这里只读取当前程序状态，不保存业务通知历史。', `<div class="diagnostic-list">${diagnosticRow('Hook 服务状态', listener.running ? '运行中' : '异常', listener.running ? 'good' : 'bad', listener.error || `${listener.host}:${listener.port}`)}${diagnosticRow('端口监听状态', listener.running ? '端口已监听' : '未监听', listener.running ? 'good' : 'bad', '由 Hook 服务实时状态提供')}${diagnosticRow('Windows 防火墙状态', '暂未检测', 'neutral', '暂未接入系统防火墙 API')}${diagnosticRow('系统通知权限', '由 Windows 管理', 'neutral', '暂未接入自动检测')}${diagnosticRow('桌面角色窗口', characterWindow, characterWindow === '已关闭' ? 'neutral' : 'good', character.status ? `当前状态：${statusLabel(character.status)}` : '状态文件尚未产生事件')}${diagnosticRow('透明渲染能力', '使用桌面透明窗口', 'good', '角色窗口由 Windows 桌面桥接层创建')}${diagnosticRow('开机启动注册状态', cfg.app?.autoStart ? '配置已开启' : '配置已关闭', cfg.app?.autoStart ? 'good' : 'neutral', '注册表实时读取暂未接入')}</div>`)}
    ${section('诊断操作', '测试操作只发送本地测试事件，不会写入通知历史。', `<div class="diagnostic-actions">${button('发送测试 Hook', { iconName: 'link', attrs: 'data-action="test-notification"' })}${button('测试 Windows 通知', { iconName: 'bell', attrs: 'data-action="test-notification"' })}${button('测试声音', { iconName: 'speaker', attrs: 'data-action="test-sound"' })}${button('测试角色动画', { iconName: 'pet', attrs: 'data-action="test-character"' })}${button('复制诊断信息', { iconName: 'copy', attrs: `data-action="copy-diagnostics" data-diagnostics="${esc(diagnosticsText)}"` })}</div>`)}
  </div><aside class="diagnostics-aside"><div class="diagnostic-callout">${icon('shield')}<strong>隐私说明</strong><p>HookSprite 不实现通知历史。诊断信息不会包含 Hook 请求正文、Token 或业务消息。</p></div><div class="diagnostic-callout muted-callout">${icon('info')}<strong>能力状态</strong><p>防火墙、通知权限和开机启动的系统级实时检测将在后续版本接入，当前页面会明确标注暂未检测。</p></div></aside></div></div>`;
}

export function aboutPage(state) {
  return `<div class="page-scroll about-page"><section class="about-hero"><div class="about-logo">${icon('bell')}</div><div><span class="eyebrow">桌面 Hook 提醒工具</span><h2>HookSprite</h2><p>把 Hook 事件变成清晰、及时的 Windows 通知和桌面角色提醒。</p><span class="version-tag">版本 ${esc(state.appVersion || '—')}</span></div></section><div class="about-grid"><div class="panel about-panel"><h3>已支持</h3><ul><li>多 Hook 创建、编辑、启停和删除</li><li>独立地址与 Token 鉴权</li><li>成功、失败、告警、普通四种状态</li><li>Windows 系统通知、声音和桌面角色</li><li>托盘运行、开机启动和本地配置</li></ul></div><div class="panel about-panel"><h3>设计原则</h3><ul><li>不保存通知历史</li><li>不记录 Hook 消息正文和 Token</li><li>保持现有 Hook 请求协议兼容</li><li>不使用数据库</li></ul></div></div><p class="about-footnote">配置文件：<code>${esc(state.configPath || '本地配置目录')}</code></p></div>`;
}

export function renderPage(page, state, ui) {
  switch (page) {
    case 'hooks': return hooksPage(state, ui);
    case 'character': return characterPage(state, ui);
    case 'notifications': return notificationsPage(state, ui);
    case 'app': return appSettingsPage(state);
    case 'diagnostics': return diagnosticsPage(state);
    case 'about': return aboutPage(state);
    default: return overview(state);
  }
}
