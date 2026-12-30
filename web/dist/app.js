(() => {
  'use strict';

  /* ---------- Unified 16px Outline SVG Icon System (zero emoji icons) ---------- */
  const ICONS = {
    search: '<circle cx="11" cy="11" r="7"/><line x1="20" y1="20" x2="16.2" y2="16.2"/>',
    plus: '<line x1="12" y1="5" x2="12" y2="19"/><line x1="5" y1="12" x2="19" y2="12"/>',
    columns: '<rect x="3" y="4" width="18" height="16" rx="2"/><line x1="9" y1="4" x2="9" y2="20"/><line x1="15" y1="4" x2="15" y2="20"/>',
    settings: '<circle cx="12" cy="12" r="3"/><path d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 1 1-2.83 2.83l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 1 1-4 0v-.09a1.65 1.65 0 0 0-1-1.51 1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 1 1-2.83-2.83l.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 1 1 0-4h.09a1.65 1.65 0 0 0 1.51-1 1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 1 1 2.83-2.83l.06.06a1.65 1.65 0 0 0 1.82.33H9a1.65 1.65 0 0 0 1-1.51V3a2 2 0 1 1 4 0v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 1 1 2.83 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82V9c.26.6.85 1 1.51 1H21a2 2 0 1 1 0 4h-.09a1.65 1.65 0 0 0-1.51 1z"/>',
    moon: '<path d="M21 12.8A9 9 0 1 1 11.2 3a7 7 0 0 0 9.8 9.8z"/>',
    sun: '<circle cx="12" cy="12" r="4"/><line x1="12" y1="2" x2="12" y2="5"/><line x1="12" y1="19" x2="12" y2="22"/><line x1="4.93" y1="4.93" x2="7.05" y2="7.05"/><line x1="16.95" y1="16.95" x2="19.07" y2="19.07"/><line x1="2" y1="12" x2="5" y2="12"/><line x1="19" y1="12" x2="22" y2="12"/><line x1="4.93" y1="19.07" x2="7.05" y2="16.95"/><line x1="16.95" y1="7.05" x2="19.07" y2="4.93"/>',
    logout: '<path d="M9 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h4"/><polyline points="16 17 21 12 16 7"/><line x1="21" y1="12" x2="9" y2="12"/>',
    x: '<line x1="18" y1="6" x2="6" y2="18"/><line x1="6" y1="6" x2="18" y2="18"/>',
    trash: '<polyline points="3 6 5 6 21 6"/><path d="M19 6l-1 14a2 2 0 0 1-2 2H8a2 2 0 0 1-2-2L5 6"/><path d="M10 11v6"/><path d="M14 11v6"/><path d="M9 6V4a1 1 0 0 1 1-1h4a1 1 0 0 1 1 1v2"/>',
    check: '<polyline points="20 6 9 17 4 12"/>',
    copy: '<rect x="9" y="9" width="12" height="12" rx="2"/><path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"/>',
    link: '<path d="M10 13a5 5 0 0 0 7.54.54l3-3a5 5 0 0 0-7.07-7.07l-1.72 1.71"/><path d="M14 11a5 5 0 0 0-7.54-.54l-3 3a5 5 0 0 0 7.07 7.07l1.71-1.71"/>',
    folder: '<path d="M22 19a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h5l2 3h9a2 2 0 0 1 2 2z"/>',
    note: '<path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/><polyline points="14 2 14 8 20 8"/><line x1="8" y1="13" x2="16" y2="13"/><line x1="8" y1="17" x2="13" y2="17"/>',
    git: '<circle cx="18" cy="18" r="3"/><circle cx="6" cy="6" r="3"/><path d="M13 6h3a2 2 0 0 1 2 2v7"/><line x1="6" y1="9" x2="6" y2="21"/>',
    cloud: '<path d="M18 10h-1.26A8 8 0 1 0 9 20h9a5 5 0 0 0 0-10z"/>',
    alert: '<circle cx="12" cy="12" r="10"/><line x1="12" y1="8" x2="12" y2="12"/><line x1="12" y1="16" x2="12.01" y2="16"/>',
    clock: '<circle cx="12" cy="12" r="10"/><polyline points="12 6 12 12 16 14"/>',
    repeat: '<polyline points="17 1 21 5 17 9"/><path d="M3 11V9a4 4 0 0 1 4-4h14"/><polyline points="7 23 3 19 7 15"/><path d="M21 13v2a4 4 0 0 1-4 4H3"/>',
    bolt: '<polygon points="13 2 3 14 12 14 11 22 21 10 12 10 13 2"/>',
    wrench: '<path d="M14.7 6.3a1 1 0 0 0 0 1.4l1.6 1.6a1 1 0 0 0 1.4 0l3.77-3.77a6 6 0 0 1-7.94 7.94l-6.91 6.91a2.12 2.12 0 0 1-3-3l6.91-6.91a6 6 0 0 1 7.94-7.94l-3.76 3.76z"/>',
    box: '<path d="M21 16V8a2 2 0 0 0-1-1.73l-7-4a2 2 0 0 0-2 0l-7 4A2 2 0 0 0 3 8v8a2 2 0 0 0 1 1.73l7 4a2 2 0 0 0 2 0l7-4A2 2 0 0 0 21 16z"/><polyline points="3.27 6.96 12 12.01 20.73 6.96"/><line x1="12" y1="22.08" x2="12" y2="12"/>',
    edit: '<path d="M11 4H4a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h14a2 2 0 0 0 2-2v-7"/><path d="M18.5 2.5a2.121 2.121 0 0 1 3 3L12 15l-4 1 1-4 9.5-9.5z"/>',
    arrowLeft: '<polyline points="15 18 9 12 15 6"/>',
    arrowRight: '<polyline points="9 18 15 12 9 6"/>',
    arrowUp: '<polyline points="18 15 12 9 6 15"/>',
    arrowDown: '<polyline points="6 9 12 15 18 9"/>',
    chevronDown: '<polyline points="6 9 12 15 18 9"/>',
    chevronRight: '<polyline points="9 18 15 12 9 6"/>',
    corner: '<polyline points="15 10 20 15 15 20"/><path d="M4 4v7a4 4 0 0 0 4 4h12"/>',
    user: '<path d="M20 21v-2a4 4 0 0 0-4-4H8a4 4 0 0 0-4 4v2"/><circle cx="12" cy="7" r="4"/>',
    shield: '<path d="M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10z"/>',
    download: '<path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><polyline points="7 10 12 15 17 10"/><line x1="12" y1="15" x2="12" y2="3"/>',
    list: '<line x1="8" y1="6" x2="21" y2="6"/><line x1="8" y1="12" x2="21" y2="12"/><line x1="8" y1="18" x2="21" y2="18"/><line x1="3" y1="6" x2="3.01" y2="6"/><line x1="3" y1="12" x2="3.01" y2="12"/><line x1="3" y1="18" x2="3.01" y2="18"/>',
    expand: '<polyline points="15 3 21 3 21 9"/><polyline points="9 21 3 21 3 15"/><line x1="21" y1="3" x2="14" y2="10"/><line x1="3" y1="21" x2="10" y2="14"/>',
    minimize: '<polyline points="4 14 10 14 10 20"/><polyline points="20 10 14 10 14 4"/><line x1="14" y1="10" x2="21" y2="3"/><line x1="3" y1="21" x2="10" y2="14"/>',
    sparkles: '<path d="M12 3l1.6 4.4L18 9l-4.4 1.6L12 15l-1.6-4.4L6 9l4.4-1.6L12 3z"/><path d="M19 15l.8 2.2L22 18l-2.2.8L19 21l-.8-2.2L16 18l2.2-.8L19 15z"/>',
  };

  function icon(name, cls = '') {
    const body = ICONS[name] || ICONS.link;
    return `<svg class="icon ${cls}" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">${body}</svg>`;
  }

  function loadJSONStorage(key, fallback) {
    try {
      const raw = JSON.parse(localStorage.getItem(key) || 'null');
      if (raw && typeof raw === 'object') return raw;
    } catch { /* ignore */ }
    return fallback;
  }

  function loadVisibleProps() {
    const fallback = { priority: true, due: true, waiting: true, refs: true, tags: false, source: false, person: false, parent: false, repeat: false, resolution: false };
    return { ...fallback, ...loadJSONStorage('tally_visible_props', {}) };
  }

  const PRIORITY_META = [
    { val: 0, label: '无', cls: 'prio-0' },
    { val: 1, label: '低', cls: 'prio-1' },
    { val: 2, label: '中', cls: 'prio-2' },
    { val: 3, label: '高', cls: 'prio-3' },
    { val: 4, label: '紧急', cls: 'prio-4' },
  ];

  function priorityMeta(p) {
    const n = Number(p) || 0;
    return PRIORITY_META[Math.max(0, Math.min(4, n))] || PRIORITY_META[0];
  }

  function defaultKindForColumn(colId) {
    if (colId === 'issues') return 'issue';
    if (colId === 'doing') return 'project';
    return 'quick';
  }

  /* ---------- Application State ---------- */
  const state = {
    auth: { auth_required: false, authenticated: true, totp_enabled: false, totp_from_env: false, password_enabled: false },
    columns: [],
    items: [],
    briefing: null,
    customRefRules: [],
    filter: 'all',
    filterTag: '',
    filterOverdue: false,
    sortBy: localStorage.getItem('tally_sort_by') || 'manual',
    viewMode: localStorage.getItem('tally_view_mode') === 'list' ? 'list' : 'board',
    searchQuery: '',
    searchResults: null,
    briefingOpen: localStorage.getItem('tally_briefing') === '1',
    foldedOpen: {},
    mobileColId: '',
    activeItem: null,
    drawerEditMd: false,
    drawerExpanded: false,
    visibleProps: loadVisibleProps(),
    addingRef: false,
    editingRefIdx: -1,
    editingLogId: '',
    addingTag: false,
    mdSaveTimer: null,
    mdDirtyValue: null,
    captureKind: 'quick',
    captureColTouched: false,
    captureDraft: loadJSONStorage('tally_capture_draft', null),
    colDrafts: loadJSONStorage('tally_col_drafts', {}),
    resolveTargetId: null,
    columnSheetMode: 'create',
    columnEditId: null,
    settingsTab: 'push',
    settingsData: null,
    sessions: [],
    backups: [],
    pending2FA: null,
    dragItemId: null,
    undoAction: null,
    toastTimer: null,
    pendingDelete: null,
    stagedCount: 0,
  };

  /* ---------- Helpers ---------- */
  const $ = (id) => document.getElementById(id);

  function esc(str) {
    return String(str ?? '')
      .replace(/&/g, '&amp;')
      .replace(/</g, '&lt;')
      .replace(/>/g, '&gt;')
      .replace(/"/g, '&quot;')
      .replace(/'/g, '&#39;');
  }

  function safeURL(raw) {
    const s = String(raw ?? '').trim();
    if (!s) return '';
    if (/^(https?:|obsidian:|mailto:)/i.test(s)) return s;
    return '';
  }

  function isLocalPath(uri) {
    const s = String(uri ?? '').trim();
    return /^(path:|~\/|\/|[a-zA-Z]:[\\/])/i.test(s);
  }

  function displayPath(uri) {
    return String(uri ?? '').trim().replace(/^path:/i, '');
  }

  function detectRefMeta(uri, fallbackType = '') {
    const u = String(uri ?? '').trim();
    const low = u.toLowerCase();
    for (const rule of state.customRefRules || []) {
      if (rule.match && low.includes(rule.match.toLowerCase())) {
        return { type: rule.name, label: rule.name, icon: ICONS[rule.icon] ? rule.icon : 'link' };
      }
    }
    if (low.startsWith('obsidian://') || fallbackType === 'obsidian') return { type: 'obsidian', label: 'Obsidian', icon: 'note' };
    if (isLocalPath(u) || fallbackType === 'path') return { type: 'path', label: '本地路径', icon: 'folder' };
    if (low.includes('github.com') || fallbackType === 'github') return { type: 'github', label: 'GitHub', icon: 'git' };
    if (low.includes('gitlab') || fallbackType === 'gitlab') return { type: 'gitlab', label: 'GitLab', icon: 'git' };
    if (low.includes('pingcode') || fallbackType === 'pingcode') return { type: 'pingcode', label: 'PingCode', icon: 'wrench' };
    if (low.includes('onedrive') || low.includes('sharepoint') || fallbackType === 'onedrive') return { type: 'onedrive', label: 'OneDrive', icon: 'cloud' };
    if (low.includes('docs.qq.com') || low.includes('weiyun.com') || low.includes('pan.qq.com') || fallbackType === 'tencent') return { type: 'tencent', label: '腾讯网盘/文档', icon: 'cloud' };
    if (low.includes('aliyundrive') || low.includes('alipan.com') || fallbackType === 'aliyun') return { type: 'aliyun', label: '阿里云盘', icon: 'cloud' };
    if (low.includes('pan.baidu.com') || fallbackType === 'baidu') return { type: 'baidu', label: '百度网盘', icon: 'cloud' };
    if (low.includes('yuque.com') || fallbackType === 'yuque') return { type: 'yuque', label: '语雀', icon: 'note' };
    if (low.includes('feishu.cn') || low.includes('larksuite.com') || fallbackType === 'feishu') return { type: 'feishu', label: '飞书', icon: 'note' };
    if (low.includes('dingtalk.com') || fallbackType === 'dingtalk') return { type: 'dingtalk', label: '钉钉', icon: 'note' };
    if (low.includes('notion.so') || low.includes('notion.site') || fallbackType === 'notion') return { type: 'notion', label: 'Notion', icon: 'note' };
    return { type: fallbackType || 'web', label: '链接', icon: 'link' };
  }

  function suggestRefLabel(uri) {
    const raw = String(uri ?? '').trim();
    if (!raw) return '链接';
    const meta = detectRefMeta(raw);
    if (raw.toLowerCase().startsWith('obsidian://')) {
      try {
        const u = new URL(raw);
        const f = u.searchParams.get('file') || u.searchParams.get('path') || '';
        if (f) {
          const base = decodeURIComponent(f).split(/[\\/]/).pop().replace(/\.md$/i, '');
          if (base) return base;
        }
      } catch { /* ignore */ }
      return 'Obsidian';
    }
    if (isLocalPath(raw)) {
      const base = displayPath(raw).replace(/[\\/]+$/, '').split(/[\\/]/).pop();
      if (base) return base;
      return '本地路径';
    }
    if (meta.label !== '链接') return meta.label;
    try {
      const host = new URL(raw).hostname.replace(/^www\./, '');
      if (host) return host;
    } catch { /* ignore */ }
    return '链接';
  }

  function repeatLabel(r) {
    return ({ daily: '每天', weekdays: '工作日', weekly: '每周', monthly: '每月' })[r] || '';
  }

  function kindLabel(k) {
    return ({ quick: '待办', issue: '问题', project: '项目' })[k] || k;
  }

  function kindIcon(k) {
    return ({ quick: 'clock', issue: 'wrench', project: 'box' })[k] || 'note';
  }

  async function copyText(text, successMsg = '已复制到剪贴板') {
    const val = String(text ?? '');
    if (!val) return false;
    try {
      if (navigator.clipboard && window.isSecureContext) {
        await navigator.clipboard.writeText(val);
        showToast(successMsg);
        return true;
      }
    } catch (_) {
      // Fallback below for HTTP/LAN origins.
    }
    const ta = document.createElement('textarea');
    ta.value = val;
    ta.setAttribute('readonly', '');
    ta.style.position = 'fixed';
    ta.style.opacity = '0';
    document.body.appendChild(ta);
    ta.select();
    let ok = false;
    try { ok = document.execCommand('copy'); } catch (_) { ok = false; }
    ta.remove();
    showToast(ok ? successMsg : '复制失败，请手动选中复制');
    return ok;
  }

  function showToast(text, undoLabel = '', onUndo = null, durationMs = 3000) {
    clearTimeout(state.toastTimer);
    $('toastText').textContent = text;
    const undoBtn = $('toastUndoBtn');
    if (undoLabel && onUndo) {
      state.undoAction = onUndo;
      undoBtn.textContent = undoLabel;
      undoBtn.hidden = false;
    } else {
      state.undoAction = null;
      undoBtn.hidden = true;
    }
    $('toast').hidden = false;
    state.toastTimer = setTimeout(() => {
      $('toast').hidden = true;
      state.undoAction = null;
    }, durationMs);
  }

  async function api(url, opts = {}) {
    const headers = Object.assign({}, opts.headers || {});
    if (opts.body !== undefined && typeof opts.body !== 'string') {
      headers['Content-Type'] = 'application/json';
      opts.body = JSON.stringify(opts.body);
    }
    const res = await fetch(url, { credentials: 'same-origin', ...opts, headers });
    if (res.status === 401 && !url.startsWith('/api/auth/')) {
      await checkAuth();
      throw new Error('需要重新登录');
    }
    const data = await res.json().catch(() => ({}));
    if (!res.ok) {
      throw new Error(data.error || `请求失败 (${res.status})`);
    }
    return data;
  }

  function presetDueAt(preset) {
    const d = new Date();
    if (preset === '1h') d.setHours(d.getHours() + 1, Math.ceil(d.getMinutes() / 5) * 5, 0, 0);
    else if (preset === 'today18') d.setHours(18, 0, 0, 0);
    else if (preset === 'tmr9') { d.setDate(d.getDate() + 1); d.setHours(9, 0, 0, 0); }
    else if (preset === 'tmr15') { d.setDate(d.getDate() + 1); d.setHours(15, 0, 0, 0); }
    else if (preset === '3d') { d.setDate(d.getDate() + 3); d.setHours(10, 0, 0, 0); }
    else if (preset === '10d') { d.setDate(d.getDate() + 10); d.setHours(10, 0, 0, 0); }
    const pad = (n) => String(n).padStart(2, '0');
    return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`;
  }

  function formatFriendlyDue(dueStr) {
    if (!dueStr) return '';
    const norm = dueStr.replace('T', ' ').slice(0, 16);
    const [datePart, timePart] = norm.split(' ');
    if (!datePart) return norm;
    const now = new Date();
    const pad = (n) => String(n).padStart(2, '0');
    const fmt = (d) => `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`;
    const todayStr = fmt(now);
    const tmr = new Date(now); tmr.setDate(tmr.getDate() + 1);
    const tmrStr = fmt(tmr);
    const dayAfter = new Date(now); dayAfter.setDate(dayAfter.getDate() + 2);
    const dayAfterStr = fmt(dayAfter);
    const t = timePart || '09:00';
    if (datePart === todayStr) return `今天 ${t}`;
    if (datePart === tmrStr) return `明天 ${t}`;
    if (datePart === dayAfterStr) return `后天 ${t}`;
    return `${datePart} ${t}`;
  }

  /* ---------- Custom Notion-style Date & Reminder Popover ---------- */
  const datePickerState = {
    viewYear: new Date().getFullYear(),
    viewMonth: new Date().getMonth(),
    selDate: '',
    selHour: '09',
    selMin: '00',
    onCommit: null,
  };

  function closeDatePopover() {
    const pop = $('datePopover');
    if (pop) pop.hidden = true;
    datePickerState.onCommit = null;
  }

  let propPopoverHandler = null;
  function closePropPopover() {
    const pop = $('propPopover');
    if (pop) pop.hidden = true;
    propPopoverHandler = null;
  }

  function openPropPopover(anchorEl, html, onClick) {
    closeDatePopover();
    const pop = $('propPopover');
    if (!pop) return;
    pop.innerHTML = html;
    pop.hidden = false;
    propPopoverHandler = onClick;
    const aRect = anchorEl.getBoundingClientRect();
    const pRect = pop.getBoundingClientRect();
    let left = aRect.left;
    let top = aRect.bottom + 5;
    if (left + pRect.width > window.innerWidth - 12) {
      left = Math.max(12, window.innerWidth - pRect.width - 12);
    }
    if (top + pRect.height > window.innerHeight - 12) {
      top = Math.max(12, aRect.top - pRect.height - 5);
    }
    pop.style.left = `${left}px`;
    pop.style.top = `${top}px`;
  }

  function renderDatePopover() {
    const pop = $('datePopover');
    if (!pop || pop.hidden) return;
    const pad = (n) => String(n).padStart(2, '0');
    const y = datePickerState.viewYear;
    const m = datePickerState.viewMonth;
    const firstDay = new Date(y, m, 1);
    const startOffset = (firstDay.getDay() + 6) % 7; // Monday = 0
    const daysInMonth = new Date(y, m + 1, 0).getDate();
    const prevMonthDays = new Date(y, m, 0).getDate();
    const now = new Date();
    const todayKey = `${now.getFullYear()}-${pad(now.getMonth() + 1)}-${pad(now.getDate())}`;

    const cells = [];
    for (let i = startOffset - 1; i >= 0; i--) {
      const d = prevMonthDays - i;
      const dt = new Date(y, m - 1, d);
      const key = `${dt.getFullYear()}-${pad(dt.getMonth() + 1)}-${pad(dt.getDate())}`;
      cells.push(`<button type="button" class="dp-day is-out${key === datePickerState.selDate ? ' is-selected' : ''}" data-dp-date="${key}">${d}</button>`);
    }
    for (let d = 1; d <= daysInMonth; d++) {
      const key = `${y}-${pad(m + 1)}-${pad(d)}`;
      const cls = ['dp-day'];
      if (key === todayKey) cls.push('is-today');
      if (key === datePickerState.selDate) cls.push('is-selected');
      cells.push(`<button type="button" class="${cls.join(' ')}" data-dp-date="${key}">${d}</button>`);
    }
    const rem = (7 - (cells.length % 7)) % 7;
    for (let d = 1; d <= rem; d++) {
      const dt = new Date(y, m + 1, d);
      const key = `${dt.getFullYear()}-${pad(dt.getMonth() + 1)}-${pad(dt.getDate())}`;
      cells.push(`<button type="button" class="dp-day is-out${key === datePickerState.selDate ? ' is-selected' : ''}" data-dp-date="${key}">${d}</button>`);
    }

    pop.innerHTML = `
      <div class="dp-presets">
        <button type="button" class="dp-preset" data-dp-preset="1h">1小时后</button>
        <button type="button" class="dp-preset" data-dp-preset="today18">今天 18:00</button>
        <button type="button" class="dp-preset" data-dp-preset="tmr9">明天 09:00</button>
        <button type="button" class="dp-preset" data-dp-preset="tmr15">明天 15:00</button>
        <button type="button" class="dp-preset" data-dp-preset="3d">3天后</button>
        <button type="button" class="dp-preset" data-dp-preset="10d">10天后</button>
      </div>
      <div class="dp-cal">
        <div class="dp-cal-head">
          <span class="dp-cal-title">${y}年 ${m + 1}月</span>
          <div class="dp-cal-nav">
            <button type="button" class="dp-nav-btn" data-dp-nav="prev" aria-label="上个月">${icon('arrowLeft', 'icon-sm')}</button>
            <button type="button" class="dp-nav-btn dp-today-btn" data-dp-nav="today">今天</button>
            <button type="button" class="dp-nav-btn" data-dp-nav="next" aria-label="下个月">${icon('arrowRight', 'icon-sm')}</button>
          </div>
        </div>
        <div class="dp-weekdays">
          <span>一</span><span>二</span><span>三</span><span>四</span><span>五</span><span>六</span><span>日</span>
        </div>
        <div class="dp-days">${cells.join('')}</div>
      </div>
      <div class="dp-time-bar">
        <div class="dp-time-inputs">
          <span class="dp-time-label">${icon('clock', 'icon-sm')}时间</span>
          <input type="number" min="0" max="23" class="dp-num mono" id="dpHourInput" value="${datePickerState.selHour}" aria-label="小时" />
          <span class="dp-colon mono">:</span>
          <input type="number" min="0" max="59" step="5" class="dp-num mono" id="dpMinInput" value="${datePickerState.selMin}" aria-label="分钟" />
        </div>
        <div class="dp-quick-times">
          <button type="button" class="dp-qtime mono" data-dp-time="09:00">09:00</button>
          <button type="button" class="dp-qtime mono" data-dp-time="14:00">14:00</button>
          <button type="button" class="dp-qtime mono" data-dp-time="15:00">15:00</button>
          <button type="button" class="dp-qtime mono" data-dp-time="18:00">18:00</button>
        </div>
      </div>
      <div class="dp-foot">
        <button type="button" class="btn btn-ghost btn-xs btn-danger-ghost" data-dp-clear="1">清除</button>
        <button type="button" class="btn btn-primary btn-xs" data-dp-apply="1">确定</button>
      </div>
    `;
  }

  function openDatePopover(anchorEl, currentVal, onCommit) {
    const pop = $('datePopover');
    if (!pop) return;
    const pad = (n) => String(n).padStart(2, '0');
    const norm = String(currentVal || '').replace('T', ' ').trim();
    const now = new Date();
    if (norm && /^\d{4}-\d{2}-\d{2}/.test(norm)) {
      const [dPart, tPart] = norm.split(' ');
      const [yy, mm] = dPart.split('-').map(Number);
      datePickerState.viewYear = yy;
      datePickerState.viewMonth = mm - 1;
      datePickerState.selDate = dPart;
      if (tPart && /^\d{2}:\d{2}/.test(tPart)) {
        const [hh, mi] = tPart.split(':');
        datePickerState.selHour = hh;
        datePickerState.selMin = mi;
      } else {
        datePickerState.selHour = '09';
        datePickerState.selMin = '00';
      }
    } else {
      datePickerState.viewYear = now.getFullYear();
      datePickerState.viewMonth = now.getMonth();
      datePickerState.selDate = `${now.getFullYear()}-${pad(now.getMonth() + 1)}-${pad(now.getDate())}`;
      datePickerState.selHour = pad(Math.min(23, now.getHours() + 1));
      datePickerState.selMin = '00';
    }
    datePickerState.onCommit = onCommit;
    pop.hidden = false;
    renderDatePopover();

    const aRect = anchorEl.getBoundingClientRect();
    const pRect = pop.getBoundingClientRect();
    let left = aRect.left;
    let top = aRect.bottom + 6;
    if (left + pRect.width > window.innerWidth - 12) {
      left = Math.max(12, window.innerWidth - pRect.width - 12);
    }
    if (top + pRect.height > window.innerHeight - 12) {
      top = Math.max(12, aRect.top - pRect.height - 6);
    }
    pop.style.left = `${left}px`;
    pop.style.top = `${top}px`;
  }

  function dueAtToLocalInput(s) {
    if (!s) return '';
    return s.replace(' ', 'T').slice(0, 16);
  }

  function localInputToDueAt(s) {
    if (!s) return '';
    return s.replace('T', ' ').slice(0, 16);
  }

  function parseMarkdownLines(md) {
    const lines = String(md || '').split('\n');
    let totalTasks = 0;
    let doneTasks = 0;
    const syncTopics = [];
    for (const ln of lines) {
      const m = ln.match(/^\s*-\s+\[([ xX])\]\s*(.*)$/);
      if (m) {
        totalTasks++;
        if (m[1].toLowerCase() === 'x') doneTasks++;
        else {
          const syncMatch = m[2].match(/^⚡\s*(.+)$/);
          if (syncMatch) syncTopics.push(syncMatch[1].trim());
        }
      }
    }
    return { totalTasks, doneTasks, syncTopics };
  }

  function renderInlineMd(text) {
    let s = esc(text);
    s = s.replace(/`([^`]+)`/g, '<code>$1</code>');
    s = s.replace(/\*\*([^*]+)\*\*/g, '<strong>$1</strong>');
    s = s.replace(/~~([^~]+)~~/g, '<del>$1</del>');
    s = s.replace(/(^|[^*])\*([^*\n]+)\*(?!\*)/g, '$1<em>$2</em>');
    return s;
  }

  function renderInteractiveMarkdown(md, itemId) {
    if (!md || !md.trim()) return '<p class="md-empty-hint">双击此处开始编写描述或清单…</p>';
    const lines = md.split('\n');
    const out = [];
    let taskIdx = -1;
    let inList = false;

    const closeList = () => {
      if (inList) { out.push('</ul>'); inList = false; }
    };

    lines.forEach((rawLine, lineIdx) => {
      const taskMatch = rawLine.match(/^\s*-\s+\[([ xX])\]\s*(.*)$/);
      if (taskMatch) {
        closeList();
        taskIdx++;
        const checked = taskMatch[1].toLowerCase() === 'x';
        const body = taskMatch[2];
        const isSync = !checked && body.trim().startsWith('⚡');
        const label = isSync ? body.trim().replace(/^⚡\s*/, '') : body;
        out.push(
          `<label class="task-row ${checked ? 'is-done' : ''} ${isSync ? 'is-sync' : ''}">` +
            `<input type="checkbox" data-md-line="${lineIdx}" data-item-id="${esc(itemId)}" ${checked ? 'checked' : ''} />` +
            `<span>${isSync ? `${icon('bolt', 'icon-sm')} ` : ''}${renderInlineMd(label)}</span>` +
          `</label>`
        );
        return;
      }
      if (/^\s*-\s+/.test(rawLine)) {
        if (!inList) { out.push('<ul>'); inList = true; }
        out.push(`<li>${renderInlineMd(rawLine.replace(/^\s*-\s+/, ''))}</li>`);
        return;
      }
      closeList();
      const trimmed = rawLine.trim();
      if (!trimmed) return;
      if (/^###\s+/.test(trimmed)) out.push(`<h3>${renderInlineMd(trimmed.replace(/^###\s+/, ''))}</h3>`);
      else if (/^##\s+/.test(trimmed)) out.push(`<h2>${renderInlineMd(trimmed.replace(/^##\s+/, ''))}</h2>`);
      else if (/^#\s+/.test(trimmed)) out.push(`<h1>${renderInlineMd(trimmed.replace(/^#\s+/, ''))}</h1>`);
      else if (/^>\s+/.test(trimmed)) out.push(`<blockquote>${renderInlineMd(trimmed.replace(/^>\s+/, ''))}</blockquote>`);
      else out.push(`<p>${renderInlineMd(trimmed)}</p>`);
    });
    closeList();
    return out.join('');
  }

  function renderWysiwygHTML(md) {
    if (!md || !md.trim()) return '<p><br></p>';
    const lines = md.split('\n');
    const out = [];
    let inList = false;
    const closeList = () => {
      if (inList) { out.push('</ul>'); inList = false; }
    };
    lines.forEach((rawLine) => {
      const taskMatch = rawLine.match(/^\s*-\s+\[([ xX])\]\s*(.*)$/);
      if (taskMatch) {
        closeList();
        const checked = taskMatch[1].toLowerCase() === 'x';
        const body = taskMatch[2];
        const isSync = !checked && body.trim().startsWith('⚡');
        out.push(
          `<div class="wy-task ${checked ? 'is-done' : ''} ${isSync ? 'is-sync' : ''}">` +
            `<input type="checkbox" class="wy-cb" contenteditable="false" ${checked ? 'checked' : ''} />` +
            `<span class="wy-task-text">${body ? renderInlineMd(body) : '<br>'}</span>` +
          `</div>`
        );
        return;
      }
      if (/^\s*[-*]\s+/.test(rawLine)) {
        if (!inList) { out.push('<ul>'); inList = true; }
        out.push(`<li>${renderInlineMd(rawLine.replace(/^\s*[-*]\s+/, ''))}</li>`);
        return;
      }
      closeList();
      const trimmed = rawLine.trim();
      if (!trimmed) return;
      if (/^###\s+/.test(trimmed)) out.push(`<h3>${renderInlineMd(trimmed.replace(/^###\s+/, ''))}</h3>`);
      else if (/^##\s+/.test(trimmed)) out.push(`<h2>${renderInlineMd(trimmed.replace(/^##\s+/, ''))}</h2>`);
      else if (/^#\s+/.test(trimmed)) out.push(`<h1>${renderInlineMd(trimmed.replace(/^#\s+/, ''))}</h1>`);
      else if (/^>\s+/.test(trimmed)) out.push(`<blockquote>${renderInlineMd(trimmed.replace(/^>\s+/, ''))}</blockquote>`);
      else out.push(`<p>${renderInlineMd(trimmed)}</p>`);
    });
    closeList();
    return out.length ? out.join('') : '<p><br></p>';
  }

  function serializeInlineNode(node) {
    if (node.nodeType === Node.TEXT_NODE) {
      return node.nodeValue.replace(/\u00a0/g, ' ');
    }
    if (node.nodeType !== Node.ELEMENT_NODE) return '';
    const tag = node.tagName;
    if (tag === 'BR') return '\n';
    if (tag === 'INPUT') return '';
    const inner = Array.from(node.childNodes).map(serializeInlineNode).join('');
    if (!inner) return '';
    if (tag === 'STRONG' || tag === 'B') return `**${inner}**`;
    if (tag === 'EM' || tag === 'I') return `*${inner}*`;
    if (tag === 'DEL' || tag === 'S' || tag === 'STRIKE') return `~~${inner}~~`;
    if (tag === 'CODE') return `\`${inner}\``;
    return inner;
  }

  function serializeWysiwygToMd(root) {
    if (!root) return '';
    const lines = [];
    const walkBlock = (node) => {
      if (node.nodeType === Node.TEXT_NODE) {
        const t = node.nodeValue.replace(/\u00a0/g, ' ').trim();
        if (t) lines.push(t);
        return;
      }
      if (node.nodeType !== Node.ELEMENT_NODE) return;
      const tag = node.tagName;
      if (node.classList?.contains('wy-task')) {
        const cb = node.querySelector('input[type="checkbox"]');
        const textEl = node.querySelector('.wy-task-text') || node;
        const txt = serializeInlineNode(textEl).trim();
        if (txt || cb?.checked) lines.push(`- [${cb?.checked ? 'x' : ' '}] ${txt}`);
        return;
      }
      if (tag === 'H1') { const t = serializeInlineNode(node).trim(); if (t) lines.push(`# ${t}`); return; }
      if (tag === 'H2') { const t = serializeInlineNode(node).trim(); if (t) lines.push(`## ${t}`); return; }
      if (tag === 'H3') { const t = serializeInlineNode(node).trim(); if (t) lines.push(`### ${t}`); return; }
      if (tag === 'BLOCKQUOTE') {
        const t = serializeInlineNode(node).trim();
        if (t) lines.push(`> ${t}`);
        return;
      }
      if (tag === 'UL' || tag === 'OL') {
        Array.from(node.children).forEach((li) => {
          const t = serializeInlineNode(li).trim();
          if (t) lines.push(`- ${t}`);
        });
        return;
      }
      if (tag === 'P' || tag === 'DIV') {
        // Handle nested block elements if browser wrapped them
        const hasChildBlocks = Array.from(node.children).some((ch) =>
          ['P', 'DIV', 'H1', 'H2', 'H3', 'UL', 'OL', 'BLOCKQUOTE'].includes(ch.tagName)
        );
        if (hasChildBlocks) {
          Array.from(node.childNodes).forEach(walkBlock);
          return;
        }
        const t = serializeInlineNode(node).trim();
        if (t) lines.push(t);
        return;
      }
      const t = serializeInlineNode(node).trim();
      if (t) lines.push(t);
    };
    Array.from(root.childNodes).forEach(walkBlock);
    return lines.join('\n').trim();
  }

  function getWysiwygCurrentBlock(editor) {
    const sel = window.getSelection();
    if (!sel || !sel.rangeCount) return null;
    let node = sel.anchorNode;
    if (!editor.contains(node)) return null;
    if (node.nodeType === Node.TEXT_NODE) node = node.parentNode;
    while (node && node !== editor) {
      if (node.parentNode === editor || node.classList?.contains('wy-task') || node.tagName === 'LI') {
        return node;
      }
      node = node.parentNode;
    }
    return null;
  }

  function placeCaretAtEnd(el) {
    const range = document.createRange();
    range.selectNodeContents(el);
    range.collapse(false);
    const sel = window.getSelection();
    sel.removeAllRanges();
    sel.addRange(range);
  }

  function createWyTaskEl(text = '', checked = false) {
    const div = document.createElement('div');
    div.className = `wy-task${checked ? ' is-done' : ''}${!checked && text.trim().startsWith('⚡') ? ' is-sync' : ''}`;
    const cb = document.createElement('input');
    cb.type = 'checkbox';
    cb.className = 'wy-cb';
    cb.contentEditable = 'false';
    cb.checked = checked;
    const span = document.createElement('span');
    span.className = 'wy-task-text';
    if (text) span.textContent = text;
    else span.innerHTML = '<br>';
    div.appendChild(cb);
    div.appendChild(span);
    return div;
  }

  function applyWysiwygFormat(editor, action) {
    if (!editor) return;
    editor.focus();
    const sel = window.getSelection();

    if (action === 'bold') { document.execCommand('bold', false); editor.dispatchEvent(new Event('input', { bubbles: true })); return; }
    if (action === 'italic') { document.execCommand('italic', false); editor.dispatchEvent(new Event('input', { bubbles: true })); return; }
    if (action === 'strike') { document.execCommand('strikeThrough', false); editor.dispatchEvent(new Event('input', { bubbles: true })); return; }
    if (action === 'ul') { document.execCommand('insertUnorderedList', false); editor.dispatchEvent(new Event('input', { bubbles: true })); return; }

    if (action === 'code') {
      if (!sel || !sel.rangeCount) return;
      const range = sel.getRangeAt(0);
      const ancestorCode = (range.commonAncestorContainer.nodeType === Node.ELEMENT_NODE
        ? range.commonAncestorContainer
        : range.commonAncestorContainer.parentElement)?.closest('code');
      if (ancestorCode && editor.contains(ancestorCode)) {
        const txt = document.createTextNode(ancestorCode.textContent);
        ancestorCode.replaceWith(txt);
        const r = document.createRange();
        r.selectNodeContents(txt);
        sel.removeAllRanges();
        sel.addRange(r);
      } else {
        const text = range.toString() || 'code';
        const codeEl = document.createElement('code');
        codeEl.textContent = text;
        range.deleteContents();
        range.insertNode(codeEl);
        placeCaretAtEnd(codeEl);
      }
      editor.dispatchEvent(new Event('input', { bubbles: true }));
      return;
    }

    const block = getWysiwygCurrentBlock(editor);
    if (action === 'todo') {
      if (block && block.classList?.contains('wy-task')) {
        const p = document.createElement('p');
        const txt = block.querySelector('.wy-task-text')?.textContent || '';
        p.innerHTML = txt ? esc(txt) : '<br>';
        block.replaceWith(p);
        placeCaretAtEnd(p);
      } else {
        const txt = block ? block.textContent.trim() : '';
        const task = createWyTaskEl(txt, false);
        if (block && block.parentNode === editor) block.replaceWith(task);
        else editor.appendChild(task);
        placeCaretAtEnd(task.querySelector('.wy-task-text'));
      }
      editor.dispatchEvent(new Event('input', { bubbles: true }));
      return;
    }

    const tagMap = { h1: 'H1', h2: 'H2', h3: 'H3', quote: 'BLOCKQUOTE' };
    const targetTag = tagMap[action];
    if (!targetTag) return;
    const nextTag = block && block.tagName === targetTag ? 'P' : targetTag;
    if (block && block.classList?.contains('wy-task')) {
      const el = document.createElement(nextTag);
      const txt = block.querySelector('.wy-task-text')?.textContent || '';
      el.innerHTML = txt ? esc(txt) : '<br>';
      block.replaceWith(el);
      placeCaretAtEnd(el);
    } else if (block && block.parentNode === editor) {
      const el = document.createElement(nextTag);
      el.innerHTML = block.innerHTML || '<br>';
      block.replaceWith(el);
      placeCaretAtEnd(el);
    } else {
      document.execCommand('formatBlock', false, nextTag);
    }
    editor.dispatchEvent(new Event('input', { bubbles: true }));
  }

  function tryWysiwygMarkdownShortcut(editor) {
    const block = getWysiwygCurrentBlock(editor);
    if (!block || block.parentNode !== editor || block.classList?.contains('wy-task')) return false;
    if (!['P', 'DIV'].includes(block.tagName)) return false;
    const raw = (block.textContent || '').replace(/\u00a0/g, ' ');
    const rules = [
      { re: /^###\s+(.*)$/, make: (m) => { const el = document.createElement('h3'); el.innerHTML = m[1] ? esc(m[1]) : '<br>'; return el; } },
      { re: /^##\s+(.*)$/, make: (m) => { const el = document.createElement('h2'); el.innerHTML = m[1] ? esc(m[1]) : '<br>'; return el; } },
      { re: /^#\s+(.*)$/, make: (m) => { const el = document.createElement('h1'); el.innerHTML = m[1] ? esc(m[1]) : '<br>'; return el; } },
      { re: /^>\s+(.*)$/, make: (m) => { const el = document.createElement('blockquote'); el.innerHTML = m[1] ? esc(m[1]) : '<br>'; return el; } },
      { re: /^(?:-\s*\[\s*\]|\[\s*\])\s+(.*)$/, make: (m) => createWyTaskEl(m[1], false) },
      { re: /^[-*]\s+(.*)$/, make: (m) => { const ul = document.createElement('ul'); const li = document.createElement('li'); li.innerHTML = m[1] ? esc(m[1]) : '<br>'; ul.appendChild(li); return ul; } },
    ];
    for (const r of rules) {
      const m = raw.match(r.re);
      if (m) {
        const nextEl = r.make(m);
        block.replaceWith(nextEl);
        const focusTarget = nextEl.querySelector('.wy-task-text, li') || nextEl;
        placeCaretAtEnd(focusTarget);
        return true;
      }
    }
    return false;
  }

  function applyMdFormat(ta, action) {
    if (!ta) return;
    const val = ta.value;
    const start = ta.selectionStart ?? 0;
    const end = ta.selectionEnd ?? 0;
    const selected = val.slice(start, end);

    const inlineMap = {
      bold: ['**', '**', '加粗文本'],
      italic: ['*', '*', '斜体文本'],
      strike: ['~~', '~~', '删除线文本'],
      code: ['`', '`', 'code'],
    };

    if (inlineMap[action]) {
      const [pre, suf, ph] = inlineMap[action];
      if (selected.startsWith(pre) && selected.endsWith(suf) && selected.length >= pre.length + suf.length) {
        const inner = selected.slice(pre.length, selected.length - suf.length);
        ta.setRangeText(inner, start, end, 'select');
      } else if (
        start >= pre.length &&
        val.slice(start - pre.length, start) === pre &&
        val.slice(end, end + suf.length) === suf
      ) {
        ta.setRangeText(selected, start - pre.length, end + suf.length, 'select');
      } else {
        const content = selected || ph;
        ta.setRangeText(pre + content + suf, start, end, 'select');
        ta.setSelectionRange(start + pre.length, start + pre.length + content.length);
      }
      ta.focus();
      return;
    }

    const linePrefixMap = {
      h1: '# ',
      h2: '## ',
      h3: '### ',
      quote: '> ',
      ul: '- ',
      todo: '- [ ] ',
    };

    const prefix = linePrefixMap[action];
    if (!prefix) return;

    const lineStart = val.lastIndexOf('\n', Math.max(0, start - 1)) + 1;
    let lineEnd = val.indexOf('\n', end);
    if (lineEnd === -1) lineEnd = val.length;

    const block = val.slice(lineStart, lineEnd);
    const lines = block.split('\n');
    const isHeading = action === 'h1' || action === 'h2' || action === 'h3';
    const nextLines = lines.map((ln) => {
      if (ln.startsWith(prefix)) return ln.slice(prefix.length);
      if (isHeading) return prefix + ln.replace(/^#{1,6}\s+/, '');
      if (action === 'todo') return prefix + ln.replace(/^\s*-\s+(\[[ xX]\]\s*)?/, '');
      if (action === 'ul') return prefix + ln.replace(/^\s*-\s+(\[[ xX]\]\s*)?/, '');
      if (action === 'quote') return prefix + ln.replace(/^>\s+/, '');
      return prefix + ln;
    });
    const replaced = nextLines.join('\n');
    ta.setRangeText(replaced, lineStart, lineEnd, 'select');
    ta.focus();
  }

  function hideMdContextMenu() {
    const menu = $('mdContextMenu');
    if (menu) menu.hidden = true;
  }

  function showMdContextMenu(x, y) {
    const menu = $('mdContextMenu');
    if (!menu) return;
    menu.hidden = false;
    const rect = menu.getBoundingClientRect();
    const maxX = Math.max(8, window.innerWidth - rect.width - 8);
    const maxY = Math.max(8, window.innerHeight - rect.height - 8);
    menu.style.left = `${Math.min(Math.max(8, x), maxX)}px`;
    menu.style.top = `${Math.min(Math.max(8, y), maxY)}px`;
  }

  function buildObsidianMarkdown(item) {
    const lines = [
      `# ${item.title}`,
      '',
      `- 编号：\`${item.id}\``,
      `- 类型：${kindLabel(item.kind)}`,
    ];
    if (item.source) lines.push(`- 客户/来源：${item.source}`);
    if (item.person) lines.push(`- 关联人：${item.person}`);
    if (item.waiting_on) lines.push(`- 等待同步：${item.waiting_on}`);
    if (item.due_at || item.due) lines.push(`- 时间：${item.due_at || item.due}`);
    if (item.tags && item.tags.length) lines.push(`- 标签：${item.tags.map((t) => `#${t}`).join(' ')}`);
    lines.push('', '## 详情与现象', '', item.markdown || '_无_', '');
    if (item.resolution) {
      lines.push('## 最终解决方案', '', item.resolution, '');
    }
    if (item.refs && item.refs.length) {
      lines.push('## 关联资料指针', '');
      item.refs.forEach((rf) => lines.push(`- [${rf.label}](${rf.uri})`));
      lines.push('');
    }
    if (item.logs && item.logs.length) {
      lines.push('## 排查与推进时间轴', '');
      [...item.logs].reverse().forEach((lg) => {
        const ev = lg.evidence ? ` (\`${lg.evidence}\`)` : '';
        lines.push(`- \`${lg.created_at}\` [${lg.actor}] ${lg.text}${ev}`);
      });
      lines.push('');
    }
    return lines.join('\n');
  }

  /* ---------- Theme ---------- */
  function initTheme() {
    const saved = localStorage.getItem('tally_theme');
    const prefersDark = window.matchMedia('(prefers-color-scheme: dark)').matches;
    const dark = saved ? saved === 'dark' : prefersDark;
    document.documentElement.classList.toggle('dark', dark);
    $('themeBtn').innerHTML = icon(dark ? 'sun' : 'moon');
  }

  function toggleTheme() {
    const dark = !document.documentElement.classList.contains('dark');
    document.documentElement.classList.toggle('dark', dark);
    localStorage.setItem('tally_theme', dark ? 'dark' : 'light');
    $('themeBtn').innerHTML = icon(dark ? 'sun' : 'moon');
  }

  /* ---------- Auth Gate ---------- */
  async function checkAuth() {
    const status = await fetch('/api/auth/status', { credentials: 'same-origin' }).then((r) => r.json());
    state.auth = status;
    $('logoutBtn').hidden = !status.auth_required || !status.authenticated;
    if (status.auth_required && !status.authenticated) {
      $('authPasswordGroup').hidden = !status.password_enabled;
      $('authTotpGroup').hidden = !status.totp_enabled;
      $('authDesc').textContent = status.totp_enabled && status.password_enabled
        ? '请输入访问口令与 6 位动态验证码以解锁 Tally。'
        : status.totp_enabled
          ? '请输入 6 位 2FA 动态验证码以解锁 Tally。'
          : '请输入访问口令以解锁 Tally。';
      $('authGate').hidden = false;
      $('appShell').hidden = true;
      setTimeout(() => {
        if (status.password_enabled) $('authPasswordInput').focus();
        else if (status.totp_enabled) $('authTotpInput').focus();
      }, 60);
      return false;
    }
    $('authGate').hidden = true;
    $('appShell').hidden = false;
    return true;
  }

  /* ---------- Data Fetching ---------- */
  async function refreshAll() {
    const [board, briefing] = await Promise.all([
      api('/api/board'),
      api('/api/briefing'),
    ]);
    state.columns = board.columns || [];
    state.items = board.items || [];
    state.customRefRules = board.custom_ref_rules || [];
    state.stagedCount = board.staged_inbox_count || 0;
    state.briefing = briefing;

    const activeCols = state.columns.filter((c) => !c.is_archive && !c.is_future);
    if (!state.mobileColId || !state.columns.some((c) => c.id === state.mobileColId)) {
      state.mobileColId = activeCols[0]?.id || state.columns[0]?.id || '';
    }

    renderHeader();
    renderBriefing();
    renderBoard();

    if (state.activeItem) {
      const updated = state.items.find((x) => x.id === state.activeItem.id);
      if (updated) {
        const detail = await api(`/api/items/${encodeURIComponent(updated.id)}`);
        state.activeItem = detail;
        renderDrawerContent();
      }
    }
  }

  /* ---------- Rendering ---------- */
  function renderHeader() {
    const now = new Date();
    const days = ['周日', '周一', '周二', '周三', '周四', '周五', '周六'];
    $('headerDate').textContent = `${now.getMonth() + 1}月${now.getDate()}日 ${days[now.getDay()]}`;

    const archIds = new Set(state.columns.filter((c) => c.is_archive).map((c) => c.id));
    const futIds = new Set(state.columns.filter((c) => c.is_future).map((c) => c.id));
    const activeItems = state.items.filter((it) => !archIds.has(it.column_id) && !futIds.has(it.column_id));
    const quickCount = activeItems.filter((it) => it.kind === 'quick').length;
    const issueCount = activeItems.filter((it) => it.kind === 'issue').length;
    const staleCount = activeItems.filter((it) => it.is_stale).length;
    const reviewCount = activeItems.filter((it) => it.needs_review).length;

    const parts = [`${quickCount} 待办`, `${issueCount} 问题`];
    if (staleCount > 0) parts.push(`${staleCount} 久未更新`);
    $('headerSummary').textContent = parts.join(' · ');
    $('reviewCountBadge').textContent = String(reviewCount);

    const staged = $('stagedBanner');
    if (state.stagedCount > 0) {
      staged.textContent = `待整理草稿 ${state.stagedCount} 条`;
      staged.hidden = false;
    } else {
      staged.hidden = true;
    }

    document.querySelectorAll('.filter-pills .chip').forEach((btn) => {
      btn.classList.toggle('is-active', btn.dataset.filter === state.filter);
    });
    document.querySelectorAll('.view-switch .view-btn').forEach((btn) => {
      const active = btn.dataset.view === state.viewMode;
      btn.classList.toggle('is-active', active);
      btn.setAttribute('aria-selected', active ? 'true' : 'false');
    });

    const ovBtn = $('overdueFilterBtn');
    if (ovBtn) ovBtn.classList.toggle('is-active', state.filterOverdue);

    const tagBtn = $('tagFilterBtn');
    if (tagBtn) {
      tagBtn.classList.toggle('is-active', !!state.filterTag);
      tagBtn.textContent = state.filterTag ? `标签：${state.filterTag}` : '标签';
    }

    const sortBtn = $('sortBtn');
    if (sortBtn) {
      const sortLabels = { manual: '排序', priority: '按优先级', due: '按提醒时间', updated: '按最近更新' };
      sortBtn.classList.toggle('is-active', state.sortBy !== 'manual');
      sortBtn.textContent = sortLabels[state.sortBy] || '排序';
    }
  }

  function renderBriefing() {
    const sec = $('briefingSection');
    if (state.searchResults !== null) {
      sec.hidden = true;
      return;
    }
    sec.hidden = false;
    const br = state.briefing;
    if (!br) return;
    $('briefingMeta').textContent = br.generated_at || '';
    $('toggleBriefingBtn').textContent = state.briefingOpen ? '收起' : '展开';

    const quickN = (br.quick_chores || []).length;
    const pingN = (br.people_pings || []).length;
    const staleN = (br.stale_items || []).length;
    const syncN = (br.quick_sync_5min || []).length;
    const pills = [];
    if (quickN > 0) pills.push(`<span class="brief-pill brief-pill-danger">${quickN} 到期提醒</span>`);
    if (staleN > 0) pills.push(`<span class="brief-pill brief-pill-amber">${staleN} 久未更新</span>`);
    if (pingN > 0) pills.push(`<span class="brief-pill">${pingN} 等待回复</span>`);
    if (syncN > 0) pills.push(`<span class="brief-pill brief-pill-accent">${syncN} 待讨论</span>`);
    $('briefingSummaryPills').innerHTML = pills.length
      ? pills.join('')
      : `<span class="brief-empty">一切就绪，暂无待处理提醒</span>`;

    const grid = $('briefingGrid');
    grid.hidden = !state.briefingOpen;
    if (!state.briefingOpen) return;

    const groups = [
      { title: '到期提醒', iconName: 'clock', items: br.quick_chores || [], empty: '今日无到期项' },
      { title: '等待回复', iconName: 'user', items: br.people_pings || [], empty: '暂无等待中的事项' },
      { title: '久未更新', iconName: 'alert', items: br.stale_items || [], empty: '全部进展正常', isStale: true },
      {
        title: '待讨论',
        iconName: 'bolt',
        items: (br.quick_sync_5min || []).map((s) => ({ id: s.item_id, title: s.topic })),
        empty: '暂无待讨论话题',
      },
    ];

    grid.innerHTML = groups.map((g) => {
      const body = g.items.length
        ? `<ul class="brief-list">${g.items.slice(0, 5).map((x) => `
            <li>
              <button type="button" class="brief-link" data-open-id="${esc(x.id)}">
                <span class="item-id mono">${esc(x.id)}</span>
                <span class="brief-link-text">${esc(x.title)}${g.isStale && x.stale_days ? `（${x.stale_days}天）` : ''}</span>
              </button>
            </li>`).join('')}</ul>`
        : `<span class="brief-empty">${g.empty}</span>`;
      return `
        <div class="brief-group">
          <div class="brief-group-title">${icon(g.iconName, 'icon-sm')}<span>${g.title}</span></div>
          ${body}
        </div>`;
    }).join('');
  }

  function itemPassesFilter(it) {
    if (state.filter === 'review' && !it.needs_review) return false;
    if (state.filter !== 'all' && state.filter !== 'review' && it.kind !== state.filter) return false;
    if (state.filterOverdue && !it.is_overdue) return false;
    if (state.filterTag && !(it.tags || []).includes(state.filterTag)) return false;
    return true;
  }

  function sortColumnItems(list) {
    const arr = [...list];
    if (state.sortBy === 'priority') {
      arr.sort((a, b) => (b.priority || 0) - (a.priority || 0) || (a.position || 0) - (b.position || 0));
    } else if (state.sortBy === 'due') {
      arr.sort((a, b) => {
        const da = a.due_at || a.due || '9999-99-99';
        const db = b.due_at || b.due || '9999-99-99';
        return da.localeCompare(db) || (b.priority || 0) - (a.priority || 0);
      });
    } else if (state.sortBy === 'updated') {
      arr.sort((a, b) => String(b.updated_at || '').localeCompare(String(a.updated_at || '')));
    } else {
      arr.sort((a, b) => (a.position || 0) - (b.position || 0) || String(b.updated_at || '').localeCompare(String(a.updated_at || '')));
    }
    return arr;
  }

  function renderCard(it, opts = {}) {
    const classes = ['card'];
    if (it.kind === 'issue') classes.push('is-issue');
    if (it.needs_review) classes.push('is-review');

    const badges = [`<span class="badge ${it.kind === 'issue' ? 'badge-amber' : it.kind === 'project' ? 'badge-teal' : 'badge-neutral'}">${icon(kindIcon(it.kind), 'icon-sm')}${esc(kindLabel(it.kind))}</span>`];

    if (it.priority > 0) {
      const pm = priorityMeta(it.priority);
      badges.push(`<span class="prio-badge ${pm.cls}"><span class="prio-dot"></span>${pm.label}</span>`);
    }
    if (it.needs_review) {
      badges.push(`<span class="badge badge-teal">待审核</span>`);
    }
    if (it.source) {
      badges.push(`<span class="badge badge-amber">${esc(it.source)}</span>`);
    }
    if (it.is_overdue && !opts.isArchived) {
      badges.push(`<span class="badge badge-danger">${icon('clock', 'icon-sm')}${esc(it.due_at || it.due || '已逾期')}</span>`);
    } else if (it.due_at || it.due) {
      badges.push(`<span class="badge badge-neutral">${icon('clock', 'icon-sm')}${esc(it.due || it.due_at)}</span>`);
    }
    if (it.repeat) {
      badges.push(`<span class="badge badge-teal">${icon('repeat', 'icon-sm')}${esc(repeatLabel(it.repeat))}</span>`);
    }
    if (it.is_stale && !opts.isArchived) {
      badges.push(`<span class="badge badge-amber">${icon('alert', 'icon-sm')}${it.stale_days} 天未动</span>`);
    }
    if (it.person && it.kind === 'quick') {
      badges.push(`<span class="badge badge-neutral">${icon('user', 'icon-sm')}${esc(it.person)}</span>`);
    }
    if (it.waiting_on && !opts.isArchived) {
      badges.push(`<span class="badge badge-neutral">等 ${esc(it.waiting_on)}</span>`);
    }
    if (it.parent_id) {
      badges.push(`<button type="button" class="badge badge-teal" style="border:none;cursor:pointer;" data-open-id="${esc(it.parent_id)}" title="查看父项目">${icon('corner', 'icon-sm')}${esc(it.parent_id)}</button>`);
    }
    if (it.kind === 'project' && it.child_count > 0) {
      badges.push(`<span class="badge badge-neutral">${it.open_child_count}/${it.child_count} 关联项</span>`);
    }

    const { totalTasks, doneTasks, syncTopics } = parseMarkdownLines(it.markdown);
    let extraHTML = '';

    if (it.resolution) {
      extraHTML += `<div class="card-resolution"><strong>方案：</strong>${esc(it.resolution)}</div>`;
    } else if (it.kind === 'quick' && it.markdown && it.markdown.trim()) {
      extraHTML += `<p class="card-snippet">${esc(it.markdown.trim())}</p>`;
    } else if (it.kind === 'issue' && it.logs && it.logs.length > 0) {
      extraHTML += `<p class="card-snippet">${esc(it.logs[0].created_at.slice(5))} · ${esc(it.logs[0].text)}</p>`;
    }

    if (it.kind === 'project' && syncTopics.length > 0) {
      extraHTML += `<div class="card-sync-list">${syncTopics.slice(0, 2).map((t) =>
        `<div class="card-sync-row">${icon('bolt', 'icon-sm')}<span>${esc(t)}</span></div>`
      ).join('')}</div>`;
    }

    if (it.kind === 'project' && totalTasks > 0) {
      const pct = Math.round((doneTasks / totalTasks) * 100);
      extraHTML += `
        <div class="card-progress">
          <div class="progress-track"><div class="progress-fill" style="width:${pct}%"></div></div>
          <span class="mono">${doneTasks}/${totalTasks}</span>
        </div>`;
    }

    if (it.refs && it.refs.length > 0) {
      extraHTML += `<div class="card-refs">${it.refs.slice(0, 3).map((rf) => {
        const meta = detectRefMeta(rf.uri, rf.type);
        if (isLocalPath(rf.uri)) {
          return `<button type="button" class="ref-pill" data-copy-path="${esc(displayPath(rf.uri))}" title="点击复制路径">${icon(meta.icon, 'icon-sm')}<span>${esc(rf.label)}</span></button>`;
        }
        const href = safeURL(rf.uri);
        if (!href) return '';
        const target = href.startsWith('http') ? ' target="_blank" rel="noopener noreferrer"' : '';
        return `<a class="ref-pill" href="${esc(href)}"${target} data-stop-card="1" title="${esc(rf.uri)}">${icon(meta.icon, 'icon-sm')}<span>${esc(rf.label)}</span></a>`;
      }).join('')}</div>`;
    }

    const actions = [];
    if (it.needs_review) {
      actions.push(`<button type="button" class="card-action-btn is-primary" data-confirm-review="${esc(it.id)}">${icon('check', 'icon-sm')}确认收入</button>`);
      actions.push(`<button type="button" class="card-action-btn" data-delete-id="${esc(it.id)}">${icon('trash', 'icon-sm')}丢弃</button>`);
    } else if (!opts.isArchived) {
      if (it.kind === 'quick' && it.markdown && it.markdown.trim()) {
        actions.push(`<button type="button" class="card-action-btn" data-copy-md="${esc(it.id)}">${icon('copy', 'icon-sm')}复制内容</button>`);
        actions.push(`<button type="button" class="card-action-btn is-primary" data-copy-archive="${esc(it.id)}">${icon('check', 'icon-sm')}${it.repeat ? '复制并进入下期' : '复制并归档'}</button>`);
      } else if (it.kind === 'quick') {
        actions.push(`<button type="button" class="card-action-btn is-primary" data-complete-id="${esc(it.id)}">${icon('check', 'icon-sm')}${it.repeat ? '完成本期' : '完成归档'}</button>`);
      } else if (it.kind === 'issue') {
        actions.push(`<button type="button" class="card-action-btn is-primary" data-resolve-id="${esc(it.id)}">${icon('check', 'icon-sm')}标记解决</button>`);
      }
    }

    return `
      <article class="${classes.join(' ')}" draggable="${opts.isSearch ? 'false' : 'true'}" data-item-id="${esc(it.id)}">
        <div class="card-top">
          <div class="card-badges">${badges.join('')}</div>
          <span class="item-id mono">${esc(it.id)}</span>
        </div>
        <h3 class="card-title">${esc(it.title)}</h3>
        ${extraHTML}
        ${actions.length ? `<div class="card-actions">${actions.join('')}</div>` : ''}
      </article>`;
  }

  function renderListRow(it, opts = {}) {
    const classes = ['list-row'];
    if (it.needs_review) classes.push('is-review');
    const kindCls = it.kind === 'issue' ? 'badge-amber' : it.kind === 'project' ? 'badge-teal' : 'badge-neutral';
    const meta = [];
    if (it.priority > 0) {
      const pm = priorityMeta(it.priority);
      meta.push(`<span class="prio-badge ${pm.cls}"><span class="prio-dot"></span>${pm.label}</span>`);
    }
    if (it.needs_review) meta.push(`<span class="badge badge-teal">待审核</span>`);
    if (it.source) meta.push(`<span class="badge badge-amber">${esc(it.source)}</span>`);
    if (it.is_overdue && !opts.isArchived) {
      meta.push(`<span class="badge badge-danger">${icon('clock', 'icon-sm')}${esc(it.due_at || it.due || '已逾期')}</span>`);
    } else if (it.due_at || it.due) {
      meta.push(`<span class="badge badge-neutral">${icon('clock', 'icon-sm')}${esc(it.due || it.due_at)}</span>`);
    }
    if (it.is_stale && !opts.isArchived) {
      meta.push(`<span class="badge badge-amber">${it.stale_days} 天未动</span>`);
    }
    if (it.waiting_on && !opts.isArchived) {
      meta.push(`<span class="badge badge-neutral">等 ${esc(it.waiting_on)}</span>`);
    }
    const { totalTasks, doneTasks } = parseMarkdownLines(it.markdown);
    if (it.kind === 'project' && totalTasks > 0) {
      meta.push(`<span class="badge badge-neutral mono">${doneTasks}/${totalTasks}</span>`);
    }

    const actions = [];
    if (it.needs_review) {
      actions.push(`<button type="button" class="card-action-btn is-primary" data-confirm-review="${esc(it.id)}">${icon('check', 'icon-sm')}收入</button>`);
      actions.push(`<button type="button" class="card-action-btn" data-delete-id="${esc(it.id)}">${icon('trash', 'icon-sm')}丢弃</button>`);
    } else if (!opts.isArchived) {
      if (it.kind === 'quick' && it.markdown && it.markdown.trim()) {
        actions.push(`<button type="button" class="card-action-btn" data-copy-md="${esc(it.id)}">${icon('copy', 'icon-sm')}复制</button>`);
        actions.push(`<button type="button" class="card-action-btn is-primary" data-copy-archive="${esc(it.id)}">${icon('check', 'icon-sm')}${it.repeat ? '进入下期' : '归档'}</button>`);
      } else if (it.kind === 'quick') {
        actions.push(`<button type="button" class="card-action-btn is-primary" data-complete-id="${esc(it.id)}">${icon('check', 'icon-sm')}${it.repeat ? '完成本期' : '归档'}</button>`);
      } else if (it.kind === 'issue') {
        actions.push(`<button type="button" class="card-action-btn is-primary" data-resolve-id="${esc(it.id)}">${icon('check', 'icon-sm')}解决</button>`);
      }
    }

    return `
      <article class="${classes.join(' ')}" draggable="${opts.isSearch ? 'false' : 'true'}" data-item-id="${esc(it.id)}">
        <div class="list-row-main">
          <span class="badge ${kindCls}">${icon(kindIcon(it.kind), 'icon-sm')}${esc(kindLabel(it.kind))}</span>
          <span class="item-id mono">${esc(it.id)}</span>
          <span class="list-row-title">${esc(it.title)}</span>
          ${meta.length ? `<div class="list-row-meta">${meta.join('')}</div>` : ''}
        </div>
        ${actions.length ? `<div class="list-row-actions">${actions.join('')}</div>` : ''}
      </article>`;
  }

  function renderBoard() {
    const searchSec = $('searchResultsSection');
    const activeGrid = $('activeColumnsGrid');
    const foldedGrid = $('foldedColumnsGrid');
    const mobileTabs = $('mobileColTabs');
    const isList = state.viewMode === 'list';

    if (state.searchResults !== null) {
      searchSec.hidden = false;
      activeGrid.hidden = true;
      foldedGrid.hidden = true;
      mobileTabs.hidden = true;

      const archIds = new Set(state.columns.filter((c) => c.is_archive).map((c) => c.id));
      $('searchResultsTitle').textContent = `“${state.searchQuery}” 的搜索结果（共 ${state.searchResults.length} 条，含已归档）`;
      $('searchResultsList').innerHTML = state.searchResults.length
        ? state.searchResults.map((it) => renderCard(it, { isArchived: archIds.has(it.column_id), isSearch: true })).join('')
        : `<div class="col-empty" style="grid-column:1/-1;">没有找到匹配的条目或历史方案</div>`;
      return;
    }

    searchSec.hidden = true;
    activeGrid.hidden = false;
    foldedGrid.hidden = false;
    mobileTabs.hidden = isList;
    activeGrid.classList.toggle('is-list-mode', isList);

    const activeCols = state.columns.filter((c) => !c.is_archive && !c.is_future);
    const foldedCols = state.columns.filter((c) => c.is_archive || c.is_future);
    const byCol = {};
    state.columns.forEach((c) => { byCol[c.id] = []; });
    state.items.filter(itemPassesFilter).forEach((it) => {
      if (byCol[it.column_id]) byCol[it.column_id].push(it);
    });
    Object.keys(byCol).forEach((cid) => {
      byCol[cid] = sortColumnItems(byCol[cid]);
    });

    // Mobile tab strip (Board mode only, includes active + folded columns + Add Column)
    mobileTabs.innerHTML = state.columns.map((c) => {
      const cnt = (byCol[c.id] || []).length;
      const isActive = c.id === state.mobileColId;
      return `<button type="button" class="chip ${isActive ? 'is-active' : ''}" data-mobile-col="${esc(c.id)}">${esc(c.name)} <span class="chip-count mono">${cnt}</span></button>`;
    }).join('') + `<button type="button" class="chip" data-open-add-col="1">${icon('plus', 'icon-sm')}<span>列表</span></button>`;

    const renderQuickAddForCol = (col) => {
      if (col.is_archive) return '';
      const draft = state.colDrafts[col.id];
      const hasDraftText = !!(draft && (draft.title || '').trim());
      const draftKind = draft?.kind || defaultKindForColumn(col.id);
      return draft?.open
        ? `
          <form class="col-quick-form" data-col-quick-form="${esc(col.id)}">
            <textarea class="col-quick-input" rows="2" placeholder="输入卡片标题，回车创建…" data-col-draft-input="${esc(col.id)}">${esc(draft.title || '')}</textarea>
            <div class="col-quick-bar">
              <div class="col-quick-kinds" role="radiogroup" aria-label="卡片类型">
                ${['quick', 'issue', 'project'].map((k) => `
                  <button type="button" class="col-kind-pill${draftKind === k ? ' is-active' : ''}" data-col-draft-kind="${k}" data-col-id="${esc(col.id)}">${esc(kindLabel(k))}</button>
                `).join('')}
              </div>
              <div class="col-quick-acts">
                <button type="button" class="btn btn-ghost btn-xs" data-col-draft-expand="${esc(col.id)}" title="在完整表单中继续编辑">展开</button>
                <button type="button" class="col-action-btn" data-col-draft-discard="${esc(col.id)}" title="丢弃草稿">${icon('x', 'icon-sm')}</button>
                <button type="submit" class="btn btn-primary btn-xs">添加</button>
              </div>
            </div>
          </form>`
        : `
          <button type="button" class="col-add-btn${hasDraftText ? ' has-draft' : ''}" data-col-quick-open="${esc(col.id)}">
            ${icon('plus', 'icon-sm')}
            <span>${hasDraftText ? `继续编辑草稿：${esc(draft.title.trim().slice(0, 18))}` : '添加卡片'}</span>
          </button>`;
    };

    if (!isList) {
      // Horizontal single-row Kanban board: active columns + collapsible folded rails + rightmost "+ 添加列表"
      foldedGrid.hidden = true;
      const activeHTML = activeCols.map((col, idx) => {
        const list = byCol[col.id] || [];
        const hiddenMobile = col.id !== state.mobileColId ? 'is-mobile-hidden' : '';
        const itemsHTML = list.length
          ? list.map((it) => renderCard(it)).join('')
          : `<div class="col-empty">拖动卡片到此，或点击下方「添加卡片」</div>`;
        return `
          <div class="column-bed ${hiddenMobile}" data-drop-col="${esc(col.id)}">
            <div class="column-head">
              <div class="column-title-wrap">
                <h2 class="column-title">${esc(col.name)}</h2>
                <span class="column-count mono">${list.length}</span>
              </div>
              <div class="column-actions">
                ${idx > 0 ? `<button type="button" class="col-action-btn" data-col-move="left" data-col-id="${esc(col.id)}" title="左移">${icon('arrowLeft', 'icon-sm')}</button>` : ''}
                ${idx < activeCols.length - 1 ? `<button type="button" class="col-action-btn" data-col-move="right" data-col-id="${esc(col.id)}" title="右移">${icon('arrowRight', 'icon-sm')}</button>` : ''}
                <button type="button" class="col-action-btn" data-col-rename="${esc(col.id)}" title="重命名列">${icon('edit', 'icon-sm')}</button>
                <button type="button" class="col-action-btn" data-col-delete="${esc(col.id)}" title="删除列">${icon('trash', 'icon-sm')}</button>
              </div>
            </div>
            <div class="col-cards">
              ${itemsHTML}
            </div>
            ${renderQuickAddForCol(col)}
          </div>`;
      }).join('');

      const railsHTML = foldedCols.map((col) => {
        const list = byCol[col.id] || [];
        const isOpen = !!state.foldedOpen[col.id] || (window.innerWidth < 640 && col.id === state.mobileColId);
        const hiddenMobile = window.innerWidth < 640 && col.id !== state.mobileColId ? 'is-mobile-hidden' : '';
        if (!isOpen) {
          return `
            <div class="column-rail is-collapsed ${hiddenMobile}" data-drop-col="${esc(col.id)}" data-toggle-folded="${esc(col.id)}" role="button" tabindex="0" aria-label="展开「${esc(col.name)}」" title="点击展开「${esc(col.name)}」，也可直接拖入卡片">
              <span class="rail-chevron">${icon('chevronRight', 'icon-sm')}</span>
              <span class="rail-count mono">${list.length}</span>
              <span class="rail-title">${esc(col.name)}</span>
            </div>`;
        }
        return `
          <div class="column-bed is-folded-expanded ${hiddenMobile}" data-drop-col="${esc(col.id)}">
            <div class="column-head">
              <div class="column-title-wrap">
                <h2 class="column-title">${esc(col.name)}</h2>
                <span class="column-count mono">${list.length}</span>
              </div>
              <div class="column-actions" style="opacity:1;">
                <button type="button" class="col-action-btn" data-col-rename="${esc(col.id)}" title="重命名列">${icon('edit', 'icon-sm')}</button>
                <button type="button" class="col-action-btn rail-collapse-btn" data-toggle-folded="${esc(col.id)}" title="折叠为窄栏">${icon('arrowLeft', 'icon-sm')}</button>
              </div>
            </div>
            <div class="col-cards">
              ${list.length ? list.map((it) => renderCard(it, { isArchived: col.is_archive })).join('') : `<div class="col-empty">暂无卡片，可直接拖入</div>`}
            </div>
            ${renderQuickAddForCol(col)}
          </div>`;
      }).join('');

      const addColRailHTML = `
        <button type="button" class="board-add-col-btn" data-open-add-col="1">
          ${icon('plus', 'icon-sm')}
          <span>添加列表</span>
        </button>`;

      activeGrid.innerHTML = activeHTML + railsHTML + addColRailHTML;
      return;
    }

    // List View
    foldedGrid.hidden = false;
    activeGrid.innerHTML = activeCols.map((col, idx) => {
      const list = byCol[col.id] || [];
      const itemsHTML = list.length
        ? list.map((it) => renderListRow(it)).join('')
        : `<div class="col-empty">拖动卡片到此，或点击下方「添加卡片」</div>`;
      return `
        <div class="column-bed is-list-group" data-drop-col="${esc(col.id)}">
          <div class="column-head">
            <div class="column-title-wrap">
              <h2 class="column-title">${esc(col.name)}</h2>
              <span class="column-count mono">${list.length}</span>
            </div>
            <div class="column-actions">
              ${idx > 0 ? `<button type="button" class="col-action-btn" data-col-move="left" data-col-id="${esc(col.id)}" title="上移" aria-label="上移">${icon('arrowUp', 'icon-sm')}</button>` : ''}
              ${idx < activeCols.length - 1 ? `<button type="button" class="col-action-btn" data-col-move="right" data-col-id="${esc(col.id)}" title="下移" aria-label="下移">${icon('arrowDown', 'icon-sm')}</button>` : ''}
              <button type="button" class="col-action-btn" data-col-rename="${esc(col.id)}" title="重命名列" aria-label="重命名列">${icon('edit', 'icon-sm')}</button>
              <button type="button" class="col-action-btn" data-col-delete="${esc(col.id)}" title="删除列" aria-label="删除列">${icon('trash', 'icon-sm')}</button>
            </div>
          </div>
          <div class="list-rows">
            ${itemsHTML}
          </div>
          ${renderQuickAddForCol(col)}
        </div>`;
    }).join('') + `
      <div>
        <button type="button" class="btn btn-ghost btn-sm" data-open-add-col="1">${icon('plus', 'icon-sm')}<span>添加列表</span></button>
      </div>`;

    foldedGrid.innerHTML = foldedCols.map((col) => {
      const list = byCol[col.id] || [];
      const isOpen = !!state.foldedOpen[col.id];
      return `
        <div class="folded-col" data-drop-col="${esc(col.id)}">
          <div class="folded-toggle">
            <button type="button" data-toggle-folded="${esc(col.id)}" aria-expanded="${isOpen}" style="display:inline-flex;align-items:center;gap:6px;flex:1;background:transparent;border:none;color:inherit;font:inherit;cursor:pointer;padding:0;text-align:left;">
              ${icon(isOpen ? 'chevronDown' : 'chevronRight', 'icon-sm')}
              <strong>${esc(col.name)}</strong>
              <span class="column-count mono">${list.length}</span>
            </button>
            <button type="button" class="col-action-btn" data-col-rename="${esc(col.id)}" title="重命名列" aria-label="重命名列">${icon('edit', 'icon-sm')}</button>
          </div>
          ${isOpen ? `
            <div class="list-rows folded-list-body">
              ${list.length ? list.map((it) => renderListRow(it, { isArchived: col.is_archive })).join('') : `<div class="col-empty">暂无条目</div>`}
            </div>` : ''}
        </div>`;
    }).join('');
  }

  /* ---------- Overlays Management ---------- */
  function hideAllSheets() {
    $('captureSheet').hidden = true;
    $('smartPasteSheet').hidden = true;
    $('settingsSheet').hidden = true;
    $('resolveSheet').hidden = true;
    $('columnSheet').hidden = true;
  }

  function syncBackdrop() {
    const anyOpen = $('itemDrawer').classList.contains('is-open')
      || !$('captureSheet').hidden
      || !$('smartPasteSheet').hidden
      || !$('settingsSheet').hidden
      || !$('resolveSheet').hidden
      || !$('columnSheet').hidden;
    $('backdrop').hidden = !anyOpen;
  }

  function syncDrawerExpandUI() {
    $('itemDrawer').classList.toggle('is-expanded', state.drawerExpanded);
    $('drawerExpandBtn').innerHTML = icon(state.drawerExpanded ? 'minimize' : 'expand');
    $('drawerExpandBtn').title = state.drawerExpanded ? '还原居中弹窗' : '切换大页面视图';
    $('drawerExpandBtn').setAttribute('aria-label', state.drawerExpanded ? '还原居中弹窗' : '切换大页面视图');
  }

  async function flushMdAutoSave() {
    if (state.mdSaveTimer) {
      clearTimeout(state.mdSaveTimer);
      state.mdSaveTimer = null;
    }
    const it = state.activeItem;
    if (!it || state.mdDirtyValue === null) return;
    const nextMd = state.mdDirtyValue;
    state.mdDirtyValue = null;
    if (nextMd === (it.markdown || '')) return;
    try {
      await api(`/api/items/${encodeURIComponent(it.id)}`, { method: 'PATCH', body: { markdown: nextMd } });
      if (state.activeItem && state.activeItem.id === it.id) {
        state.activeItem.markdown = nextMd;
      }
      const listItem = state.items.find((x) => x.id === it.id);
      if (listItem) listItem.markdown = nextMd;
      renderBoard();
    } catch (err) {
      showToast(`保存失败：${err.message}`);
    }
  }

  function scheduleMdAutoSave(nextMd, immediate = false) {
    state.mdDirtyValue = nextMd;
    if (state.mdSaveTimer) clearTimeout(state.mdSaveTimer);
    if (immediate) {
      flushMdAutoSave();
      return;
    }
    state.mdSaveTimer = setTimeout(() => {
      state.mdSaveTimer = null;
      flushMdAutoSave();
    }, 350);
  }

  function flushMdKeepaliveOnUnload() {
    const it = state.activeItem;
    if (!it || state.mdDirtyValue === null) return;
    const nextMd = state.mdDirtyValue;
    state.mdDirtyValue = null;
    if (nextMd === (it.markdown || '')) return;
    try {
      fetch(`/api/items/${encodeURIComponent(it.id)}`, {
        method: 'PATCH',
        credentials: 'same-origin',
        keepalive: true,
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ markdown: nextMd }),
      });
    } catch { /* ignore */ }
  }

  function closeAllOverlays() {
    flushMdAutoSave();
    hideAllSheets();
    $('itemDrawer').classList.remove('is-open');
    $('itemDrawer').setAttribute('aria-hidden', 'true');
    state.activeItem = null;
    state.addingRef = false;
    state.editingRefIdx = -1;
    state.editingLogId = '';
    state.addingTag = false;
    hideMdContextMenu();
    closeDatePopover();
    closePropPopover();
    syncBackdrop();
  }

  /* ---------- Item Detail Drawer ---------- */
  async function openItemDrawer(id) {
    try {
      await flushMdAutoSave();
      const detail = await api(`/api/items/${encodeURIComponent(id)}`);
      state.activeItem = detail;
      state.drawerEditMd = false;
      state.addingRef = false;
      state.editingRefIdx = -1;
      state.editingLogId = '';
      state.addingTag = false;
      hideMdContextMenu();
      closeDatePopover();
      closePropPopover();
      hideAllSheets();
      renderDrawerContent();
      $('itemDrawer').classList.add('is-open');
      $('itemDrawer').setAttribute('aria-hidden', 'false');
      syncBackdrop();
    } catch (err) {
      showToast(err.message);
    }
  }

  function renderDrawerContent() {
    const it = state.activeItem;
    if (!it) return;
    $('drawerId').textContent = it.id;

    $('drawerColSelect').innerHTML = state.columns.map((c) =>
      `<option value="${esc(c.id)}" ${c.id === it.column_id ? 'selected' : ''}>${esc(c.name)}</option>`
    ).join('');
    $('drawerKindSelect').value = it.kind;

    const projects = state.items.filter((x) => x.kind === 'project' && x.id !== it.id);
    const knownPersons = [...new Set(state.items.map((x) => (x.person || '').trim()).filter(Boolean))];
    const knownSources = [...new Set(state.items.map((x) => (x.source || '').trim()).filter(Boolean))];
    const vp = state.visibleProps;
    const isArchived = state.columns.find((c) => c.id === it.column_id)?.is_archive;

    const showPriority = vp.priority || (it.priority || 0) > 0;
    const showDue = vp.due || !!it.due_at;
    const showWaiting = vp.waiting || !!it.waiting_on;
    const showRefs = vp.refs || (it.refs || []).length > 0 || state.addingRef || state.editingRefIdx >= 0;
    const showTags = vp.tags || (it.tags || []).length > 0 || state.addingTag;
    const showSource = vp.source || !!it.source || it.kind === 'issue';
    const showPerson = vp.person || !!it.person;
    const showParent = it.kind !== 'project' && (vp.parent || !!it.parent_id);
    const showRepeat = it.kind === 'quick' && (vp.repeat || !!it.repeat);
    const showResolution = vp.resolution || !!it.resolution || isArchived;

    const parentObj = projects.find((p) => p.id === it.parent_id);
    const parentRow = showParent
      ? `
        <div class="prop-row">
          <span class="prop-key">${icon('corner', 'icon-sm')}<span>所属项目</span></span>
          <div class="prop-val">
            <button type="button" id="dParentTrigger" class="prop-select-btn${parentObj ? '' : ' is-empty'}">
              <span class="prop-select-label">${parentObj ? `${esc(parentObj.id)} · ${esc(parentObj.title)}` : '空'}</span>
              ${icon('chevronDown', 'icon-sm')}
            </button>
          </div>
        </div>`
      : '';

    const repeatText = it.repeat ? repeatLabel(it.repeat) : '不重复';
    const repeatRow = showRepeat
      ? `
        <div class="prop-row">
          <span class="prop-key">${icon('repeat', 'icon-sm')}<span>周期重复</span></span>
          <div class="prop-val">
            <button type="button" id="dRepeatTrigger" class="prop-select-btn${it.repeat ? '' : ' is-empty'}">
              <span class="prop-select-label">${esc(repeatText)}</span>
              ${icon('chevronDown', 'icon-sm')}
            </button>
          </div>
        </div>`
      : '';

    const tagsChipsHTML = (it.tags || []).map((t, idx) => `
      <span class="prop-tag-chip">
        <span>${esc(t)}</span>
        <button type="button" class="prop-ref-act" data-del-tag="${idx}" title="移除标签">${icon('x', 'icon-sm')}</button>
      </span>`).join('');

    const tagAddHTML = state.addingTag
      ? `<form id="dAddTagForm" class="prop-tag-form"><input id="dTagInput" type="text" class="prop-tag-input" maxlength="24" placeholder="输入标签按回车" /></form>`
      : `<button type="button" id="dStartAddTagBtn" class="prop-inline-add">+ 添加标签</button>`;

    const childrenHTML = it.kind === 'project'
      ? `
        <section class="drawer-section">
          <div class="label-row">
            <h3 class="section-heading">关联子项（${(it.children || []).length}）</h3>
            <div style="display:flex;gap:6px;">
              <button type="button" class="btn btn-secondary btn-xs" data-spawn-kind="quick" data-parent-id="${esc(it.id)}">${icon('plus', 'icon-sm')}添加待办</button>
              <button type="button" class="btn btn-secondary btn-xs" data-spawn-kind="issue" data-parent-id="${esc(it.id)}">${icon('plus', 'icon-sm')}添加问题</button>
            </div>
          </div>
          ${(it.children || []).length ? `
            <div class="flat-list">
              ${it.children.map((ch) => {
                const col = state.columns.find((c) => c.id === ch.column_id);
                return `
                  <div class="flat-row">
                    <button type="button" class="flat-row-btn" data-open-id="${esc(ch.id)}">
                      <span class="badge ${ch.kind === 'issue' ? 'badge-amber' : 'badge-neutral'}">${esc(kindLabel(ch.kind))}</span>
                      <span class="item-id mono">${esc(ch.id)}</span>
                      <span class="flat-row-title">${esc(ch.title)}</span>
                    </button>
                    <span class="badge ${col?.is_archive ? 'badge-success' : 'badge-neutral'}">${esc(col?.name || '')}</span>
                  </div>`;
              }).join('')}
            </div>` : `<p class="helper-text">暂无关联子项。子项归档时会自动同步到本项目活动记录。</p>`}
        </section>`
      : '';

    const refsChipsHTML = (it.refs || []).map((rf, idx) => {
      if (state.editingRefIdx === idx) return '';
      const meta = detectRefMeta(rf.uri, rf.type);
      const linkEl = isLocalPath(rf.uri)
        ? `<button type="button" class="prop-ref-link" data-copy-path="${esc(displayPath(rf.uri))}" title="${esc(displayPath(rf.uri))}">${icon(meta.icon, 'icon-sm')}<span>${esc(rf.label)}</span></button>`
        : `<a class="prop-ref-link" href="${esc(safeURL(rf.uri) || '#')}" ${String(rf.uri).startsWith('http') ? 'target="_blank" rel="noopener noreferrer"' : ''} title="${esc(rf.uri)}">${icon(meta.icon, 'icon-sm')}<span>${esc(rf.label)}</span></a>`;
      return `
        <span class="prop-ref-chip">
          ${linkEl}
          <button type="button" class="prop-ref-act" data-edit-ref="${idx}" title="编辑名称或链接">${icon('edit', 'icon-sm')}</button>
          <button type="button" class="prop-ref-act" data-del-ref="${idx}" title="移除链接">${icon('x', 'icon-sm')}</button>
        </span>`;
    }).join('');

    const editingRef = state.editingRefIdx >= 0 && (it.refs || [])[state.editingRefIdx]
      ? (it.refs || [])[state.editingRefIdx]
      : null;

    const refInlineFormHTML = editingRef
      ? `
        <form class="ref-edit-row" data-save-ref-form="${state.editingRefIdx}">
          <input type="text" class="input ref-edit-label" value="${esc(editingRef.label)}" maxlength="80" placeholder="显示名称（如 ob / 复盘）" aria-label="链接显示名称" />
          <input type="text" class="input input-mono ref-edit-uri" value="${esc(editingRef.uri)}" maxlength="500" placeholder="链接或本地路径" aria-label="链接地址" required />
          <div class="ref-edit-actions">
            <button type="submit" class="btn btn-primary btn-xs">保存</button>
            <button type="button" class="btn btn-ghost btn-xs" data-cancel-ref-edit="1">取消</button>
          </div>
        </form>`
      : state.addingRef
        ? `
          <form id="dAddRefForm" class="ref-edit-row">
            <input id="dRefLabelInput" type="text" class="input ref-edit-label" maxlength="80" placeholder="显示名称（可选，如 ob）" />
            <input id="dRefUriInput" type="text" class="input input-mono ref-edit-uri" maxlength="500" placeholder="粘贴网址、Obsidian 链接或本地路径" required />
            <div class="ref-edit-actions">
              <button type="submit" class="btn btn-primary btn-xs">添加</button>
              <button type="button" class="btn btn-ghost btn-xs" id="dCancelAddRefBtn">取消</button>
            </div>
          </form>`
        : '';

    const logsHTML = (it.logs || []).length
      ? (it.logs || []).map((lg) => {
          const actorBadge = lg.actor === 'ai'
            ? `<span class="badge badge-teal">AI</span>`
            : lg.actor === 'system'
              ? `<span class="badge badge-neutral">系统</span>`
              : '';
          if (state.editingLogId === lg.id) {
            return `
              <form class="log-edit-form" data-save-log-form="${esc(lg.id)}">
                <div class="log-meta">
                  <span class="mono">${esc(lg.created_at)}</span>
                  ${actorBadge}
                </div>
                <textarea class="textarea log-edit-textarea" rows="2" required>${esc(lg.text)}</textarea>
                <div class="log-edit-actions">
                  <button type="button" class="btn btn-ghost btn-xs" data-cancel-log-edit="1">取消</button>
                  <button type="submit" class="btn btn-primary btn-xs">保存</button>
                </div>
              </form>`;
          }
          return `
            <div class="log-row">
              <div class="log-meta">
                <span class="mono">${esc(lg.created_at)}</span>
                ${actorBadge}
                ${lg.evidence ? `<span class="mono">${esc(lg.evidence)}</span>` : ''}
                <span class="log-row-actions">
                  <button type="button" class="col-action-btn" data-edit-log="${esc(lg.id)}" title="编辑记录">${icon('edit', 'icon-sm')}</button>
                  <button type="button" class="col-action-btn" data-del-log="${esc(lg.id)}" title="删除记录">${icon('trash', 'icon-sm')}</button>
                </span>
              </div>
              <div class="log-text">${esc(lg.text)}</div>
            </div>`;
        }).join('')
      : `<p class="helper-text">暂无活动记录</p>`;

    const primaryActionsEl = $('drawerPrimaryActions');
    if (primaryActionsEl) {
      primaryActionsEl.innerHTML = `
        ${it.needs_review ? `<button type="button" class="btn btn-primary btn-xs" id="dConfirmReviewBtn">确认收入</button>` : ''}
        ${!isArchived ? `<button type="button" class="btn btn-secondary btn-xs" id="dDoneBtn">${it.kind === 'quick' && it.repeat ? '完成本期' : it.kind === 'issue' ? '标记解决' : '归档'}</button>` : ''}
      `;
    }

    const statusBadgesHTML = [
      it.needs_review ? `<span class="badge badge-teal">待审核</span>` : '',
      it.is_stale ? `<span class="badge badge-amber">${it.stale_days} 天未动</span>` : '',
      it.is_overdue ? `<span class="badge badge-danger">已逾期</span>` : '',
    ].filter(Boolean).join('');

    $('drawerBody').innerHTML = `
      <div class="drawer-main">
        <section class="drawer-section drawer-header-block">
          ${statusBadgesHTML ? `<div class="card-badges">${statusBadgesHTML}</div>` : ''}
          <input id="dTitleInput" type="text" class="drawer-title-input" value="${esc(it.title)}" maxlength="200" aria-label="标题" />

          <div class="prop-table" aria-label="卡片属性">
            ${showPriority ? `
              <div class="prop-row">
                <span class="prop-key">${icon('bolt', 'icon-sm')}<span>优先级</span></span>
                <div class="prop-val">
                  <button type="button" id="dPriorityTrigger" class="prop-select-btn${(it.priority || 0) > 0 ? '' : ' is-empty'}">
                    ${(it.priority || 0) > 0
                      ? `<span class="prio-badge ${priorityMeta(it.priority).cls}"><span class="prio-dot"></span>${priorityMeta(it.priority).label}</span>`
                      : `<span class="prop-select-label">无</span>`}
                    ${icon('chevronDown', 'icon-sm')}
                  </button>
                </div>
              </div>` : ''}

            ${showDue ? `
              <div class="prop-row">
                <span class="prop-key">${icon('clock', 'icon-sm')}<span>提醒时间</span></span>
                <div class="prop-val prop-val-due">
                  <button type="button" id="dDueTrigger" class="prop-due-btn${it.due_at ? '' : ' is-empty'}${it.is_overdue && !isArchived ? ' is-overdue' : ''}">
                    <span class="mono">${it.due_at ? esc(formatFriendlyDue(it.due_at)) : '空'}</span>
                  </button>
                  ${it.due_at ? `<button type="button" id="dDueClearBtn" class="prop-due-clear" title="清除提醒时间" aria-label="清除提醒时间">${icon('x', 'icon-sm')}</button>` : ''}
                </div>
              </div>` : ''}

            ${showWaiting ? `
              <div class="prop-row">
                <label class="prop-key" for="dWaitingInput">${icon('alert', 'icon-sm')}<span>等待回复</span></label>
                <div class="prop-val">
                  <input id="dWaitingInput" type="text" class="prop-input" value="${esc(it.waiting_on)}" placeholder="空" />
                </div>
              </div>` : ''}

            ${showRefs ? `
              <div class="prop-row prop-row-top">
                <span class="prop-key">${icon('link', 'icon-sm')}<span>相关链接</span></span>
                <div class="prop-val prop-val-refs">
                  <div class="prop-refs-wrap">
                    ${refsChipsHTML}
                    <button type="button" id="dStartAddRefBtn" class="prop-inline-add">+ 添加链接</button>
                  </div>
                  ${refInlineFormHTML}
                </div>
              </div>` : ''}

            ${showTags ? `
              <div class="prop-row prop-row-top">
                <span class="prop-key">${icon('edit', 'icon-sm')}<span>标签</span></span>
                <div class="prop-val">
                  <div class="prop-refs-wrap">
                    ${tagsChipsHTML}
                    ${tagAddHTML}
                  </div>
                </div>
              </div>` : ''}

            ${showSource ? `
              <div class="prop-row">
                <label class="prop-key" for="dSourceInput">${icon('box', 'icon-sm')}<span>来源</span></label>
                <div class="prop-val">
                  <input id="dSourceInput" type="text" list="dSourceList" class="prop-input" value="${esc(it.source)}" placeholder="空" />
                </div>
              </div>` : ''}

            ${showPerson ? `
              <div class="prop-row">
                <label class="prop-key" for="dPersonInput">${icon('user', 'icon-sm')}<span>联系人</span></label>
                <div class="prop-val">
                  <input id="dPersonInput" type="text" list="dPersonList" class="prop-input" value="${esc(it.person)}" placeholder="空" />
                </div>
              </div>` : ''}

            ${parentRow}
            ${repeatRow}

            ${showResolution ? `
              <div class="prop-row prop-row-top">
                <label class="prop-key" for="dResolutionInput">${icon('check', 'icon-sm')}<span>解决结论</span></label>
                <div class="prop-val">
                  <textarea id="dResolutionInput" class="prop-input prop-textarea" rows="1" placeholder="空">${esc(it.resolution)}</textarea>
                </div>
              </div>` : ''}

            <div class="prop-foot">
              <button type="button" id="dPropPrefsBtn" class="btn btn-ghost btn-xs prop-more-btn">
                ${icon('plus', 'icon-sm')}<span>添加 / 隐藏属性</span>
              </button>
              <span class="helper-text mono">更新于 ${esc(it.updated_at)}</span>
            </div>
          </div>

          <datalist id="dPersonList">${knownPersons.map((p) => `<option value="${esc(p)}"></option>`).join('')}</datalist>
          <datalist id="dSourceList">${knownSources.map((s) => `<option value="${esc(s)}"></option>`).join('')}</datalist>
        </section>

        <section class="drawer-section drawer-content-section">
          <div class="label-row">
            <h3 class="section-heading">描述与清单</h3>
            <div style="display:flex;gap:4px;">
              <button type="button" class="btn btn-ghost btn-xs" id="dCopyMdBtn">${icon('copy', 'icon-sm')}复制</button>
              <button type="button" class="btn btn-ghost btn-xs" id="dToggleMdBtn">${state.drawerEditMd ? '所见即所得' : '源码'}</button>
            </div>
          </div>
          <div class="md-editor-wrap">
            <div class="md-toolbar" role="toolbar" aria-label="Markdown 格式工具栏">
              <button type="button" class="md-tb-btn mono" data-md-fmt="h1" title="一级标题">H1</button>
              <button type="button" class="md-tb-btn mono" data-md-fmt="h2" title="二级标题">H2</button>
              <button type="button" class="md-tb-btn mono" data-md-fmt="h3" title="三级标题">H3</button>
              <span class="md-tb-sep" aria-hidden="true"></span>
              <button type="button" class="md-tb-btn" data-md-fmt="bold" title="加粗 (Ctrl+B)"><strong>B</strong></button>
              <button type="button" class="md-tb-btn" data-md-fmt="italic" title="斜体 (Ctrl+I)"><em>I</em></button>
              <button type="button" class="md-tb-btn" data-md-fmt="strike" title="删除线"><del>S</del></button>
              <button type="button" class="md-tb-btn mono" data-md-fmt="code" title="行内代码">&lt;/&gt;</button>
              <span class="md-tb-sep" aria-hidden="true"></span>
              <button type="button" class="md-tb-btn" data-md-fmt="todo" title="待办清单">☐ 清单</button>
              <button type="button" class="md-tb-btn" data-md-fmt="ul" title="无序列表">• 列表</button>
              <button type="button" class="md-tb-btn" data-md-fmt="quote" title="引用块">“ 引用</button>
            </div>
            ${state.drawerEditMd
              ? `<textarea id="dMdTextarea" class="textarea md-textarea" rows="8" placeholder="Markdown 源码模式，修改自动保存…">${esc(it.markdown)}</textarea>`
              : `<div id="dMdWysiwyg" class="md-body md-wysiwyg" contenteditable="true" spellcheck="false" data-placeholder="直接开始输入，支持 # 标题、- 列表、- [ ] 清单，选中右键可排版，自动保存…">${renderWysiwygHTML(it.markdown)}</div>`
            }
          </div>
          ${it.kind === 'project' ? `
            <form id="dAddSubtaskForm" class="inline-add-row">
              <input id="dSubtaskInput" type="text" class="input" placeholder="添加子任务（开头加 ⚡ 可标记为待讨论）" />
              <button type="submit" class="btn btn-secondary btn-sm">添加</button>
            </form>` : ''}
        </section>
      </div>

      <div class="drawer-side">
        ${childrenHTML}

        <section class="drawer-section">
          <h3 class="section-heading">活动记录</h3>
          <form id="dAddLogForm" class="inline-add-row">
            <input id="dLogTextInput" type="text" class="input" placeholder="添加一条进展备注…" required />
            <button type="submit" class="btn btn-secondary btn-sm">发送</button>
          </form>
          <div class="flat-list">${logsHTML}</div>
        </section>
      </div>
    `;

    bindDrawerDynamicEvents(it);
  }

  function bindDrawerDynamicEvents(it) {
    const saveMetaPatch = async (patch, toastMsg = '') => {
      await api(`/api/items/${encodeURIComponent(it.id)}`, { method: 'PATCH', body: patch });
      if (toastMsg) showToast(toastMsg);
      await refreshAll();
    };

    $('dPropPrefsBtn')?.addEventListener('click', (e) => {
      e.stopPropagation();
      const defs = [
        { key: 'priority', label: '优先级', icon: 'bolt', show: true },
        { key: 'due', label: '提醒时间', icon: 'clock', show: true },
        { key: 'waiting', label: '等待回复', icon: 'alert', show: true },
        { key: 'refs', label: '相关链接', icon: 'link', show: true },
        { key: 'tags', label: '标签', icon: 'edit', show: true },
        { key: 'source', label: '来源', icon: 'box', show: true },
        { key: 'person', label: '联系人', icon: 'user', show: true },
        { key: 'parent', label: '所属项目', icon: 'corner', show: it.kind !== 'project' },
        { key: 'repeat', label: '周期重复', icon: 'repeat', show: it.kind === 'quick' },
        { key: 'resolution', label: '解决结论', icon: 'check', show: true },
      ].filter((d) => d.show);

      const renderPrefsHTML = () => `
        <div class="pp-head">
          <span class="pp-title">显示 / 隐藏属性</span>
          <span class="pp-sub">关闭后为空时自动隐藏</span>
        </div>
        <div class="pp-list">
          ${defs.map((d) => `
            <button type="button" class="pp-item" data-pp-toggle="${d.key}">
              <span class="pp-item-left">${icon(d.icon, 'icon-sm')}<span>${d.label}</span></span>
              <span class="pp-switch${state.visibleProps[d.key] ? ' is-on' : ''}" aria-hidden="true"></span>
            </button>`).join('')}
        </div>`;

      openPropPopover($('dPropPrefsBtn'), renderPrefsHTML(), (ev) => {
        const btn = ev.target.closest('[data-pp-toggle]');
        if (!btn) return;
        const k = btn.dataset.ppToggle;
        state.visibleProps[k] = !state.visibleProps[k];
        localStorage.setItem('tally_visible_props', JSON.stringify(state.visibleProps));
        renderDrawerContent();
        const pop = $('propPopover');
        if (pop && !pop.hidden) pop.innerHTML = renderPrefsHTML();
      });
    });

    const autoGrowRes = () => {
      const el = $('dResolutionInput');
      if (!el) return;
      el.style.height = 'auto';
      el.style.height = `${Math.max(28, el.scrollHeight)}px`;
    };
    autoGrowRes();
    $('dResolutionInput')?.addEventListener('input', autoGrowRes);

    $('dStartAddTagBtn')?.addEventListener('click', () => {
      state.addingTag = true;
      renderDrawerContent();
      $('dTagInput')?.focus();
    });

    $('dAddTagForm')?.addEventListener('submit', async (e) => {
      e.preventDefault();
      const val = ($('dTagInput')?.value || '').trim();
      state.addingTag = false;
      if (!val) { renderDrawerContent(); return; }
      const nextTags = [...new Set([...(it.tags || []), val])];
      await saveMetaPatch({ tags: nextTags });
    });

    $('dTagInput')?.addEventListener('blur', () => {
      if (state.addingTag && !($('dTagInput')?.value || '').trim()) {
        state.addingTag = false;
        renderDrawerContent();
      }
    });

    $('drawerBody').querySelectorAll('[data-del-tag]').forEach((btn) => {
      btn.addEventListener('click', async () => {
        const idx = Number(btn.dataset.delTag);
        const nextTags = (it.tags || []).filter((_, i) => i !== idx);
        await saveMetaPatch({ tags: nextTags });
      });
    });

    $('dPriorityTrigger')?.addEventListener('click', (e) => {
      e.stopPropagation();
      const curP = Number(it.priority) || 0;
      const html = `
        <div class="pp-list">
          ${PRIORITY_META.map((p) => `
            <button type="button" class="pp-item${curP === p.val ? ' is-selected' : ''}" data-pp-val="${p.val}">
              <span class="pp-item-left">${p.val > 0 ? `<span class="prio-badge ${p.cls}"><span class="prio-dot"></span>${p.label}</span>` : `<span>无优先级</span>`}</span>
              ${curP === p.val ? icon('check', 'icon-sm') : ''}
            </button>`).join('')}
        </div>`;
      openPropPopover($('dPriorityTrigger'), html, async (ev) => {
        const btn = ev.target.closest('[data-pp-val]');
        if (!btn) return;
        const next = Number(btn.dataset.ppVal) || 0;
        closePropPopover();
        if (next === curP) return;
        await saveMetaPatch({ priority: next });
      });
    });

    $('dParentTrigger')?.addEventListener('click', (e) => {
      e.stopPropagation();
      const projects = state.items.filter((x) => x.kind === 'project' && x.id !== it.id);
      const html = `
        <div class="pp-list">
          <button type="button" class="pp-item${!it.parent_id ? ' is-selected' : ''}" data-pp-val="">
            <span class="pp-item-left"><span>无关联项目</span></span>
            ${!it.parent_id ? icon('check', 'icon-sm') : ''}
          </button>
          ${projects.map((p) => `
            <button type="button" class="pp-item${p.id === it.parent_id ? ' is-selected' : ''}" data-pp-val="${esc(p.id)}">
              <span class="pp-item-left"><span class="item-id mono">${esc(p.id)}</span><span class="pp-ellipsis">${esc(p.title)}</span></span>
              ${p.id === it.parent_id ? icon('check', 'icon-sm') : ''}
            </button>`).join('')}
        </div>`;
      openPropPopover($('dParentTrigger'), html, async (ev) => {
        const btn = ev.target.closest('[data-pp-val]');
        if (!btn) return;
        const next = btn.dataset.ppVal;
        closePropPopover();
        if (next === (it.parent_id || '')) return;
        await saveMetaPatch({ parent_id: next });
      });
    });

    $('dRepeatTrigger')?.addEventListener('click', (e) => {
      e.stopPropagation();
      const opts = [
        { val: '', label: '不重复' },
        { val: 'daily', label: '每天' },
        { val: 'weekdays', label: '每个工作日' },
        { val: 'weekly', label: '每周' },
        { val: 'monthly', label: '每月' },
      ];
      const html = `
        <div class="pp-list">
          ${opts.map((o) => `
            <button type="button" class="pp-item${(it.repeat || '') === o.val ? ' is-selected' : ''}" data-pp-val="${o.val}">
              <span class="pp-item-left"><span>${o.label}</span></span>
              ${(it.repeat || '') === o.val ? icon('check', 'icon-sm') : ''}
            </button>`).join('')}
        </div>`;
      openPropPopover($('dRepeatTrigger'), html, async (ev) => {
        const btn = ev.target.closest('[data-pp-val]');
        if (!btn) return;
        const next = btn.dataset.ppVal;
        closePropPopover();
        if (next === (it.repeat || '')) return;
        await saveMetaPatch({ repeat: next });
      });
    });

    $('dTitleInput')?.addEventListener('change', async (e) => {
      const next = e.target.value.trim();
      if (!next || next === it.title) return;
      await saveMetaPatch({ title: next }, '已更新标题');
    });

    $('dWaitingInput')?.addEventListener('change', async (e) => {
      const next = e.target.value.trim();
      if (next === (it.waiting_on || '')) return;
      await saveMetaPatch({ waiting_on: next });
    });

    $('dSourceInput')?.addEventListener('change', async (e) => {
      const next = e.target.value.trim();
      if (next === (it.source || '')) return;
      await saveMetaPatch({ source: next });
    });

    $('dPersonInput')?.addEventListener('change', async (e) => {
      const next = e.target.value.trim();
      if (next === (it.person || '')) return;
      await saveMetaPatch({ person: next });
    });

    $('dResolutionInput')?.addEventListener('change', async (e) => {
      const next = e.target.value.trim();
      if (next === (it.resolution || '')) return;
      await saveMetaPatch({ resolution: next });
    });

    $('dDueTrigger')?.addEventListener('click', (e) => {
      e.stopPropagation();
      openDatePopover($('dDueTrigger'), it.due_at || '', async (nextDue) => {
        if (nextDue === (it.due_at || '')) return;
        await saveMetaPatch({ due_at: nextDue, due: nextDue });
      });
    });

    $('dDueClearBtn')?.addEventListener('click', async () => {
      closeDatePopover();
      await saveMetaPatch({ due_at: '', due: '' });
    });

    $('dConfirmReviewBtn')?.addEventListener('click', async () => {
      await api(`/api/items/${encodeURIComponent(it.id)}`, { method: 'PATCH', body: { needs_review: false } });
      showToast('已确认采纳草稿');
      await refreshAll();
    });

    $('dDoneBtn')?.addEventListener('click', () => {
      if (it.kind === 'issue') openResolveSheet(it.id);
      else completeItem(it.id);
    });

    $('dToggleMdBtn')?.addEventListener('click', async () => {
      await flushMdAutoSave();
      state.drawerEditMd = !state.drawerEditMd;
      hideMdContextMenu();
      renderDrawerContent();
      if (state.drawerEditMd) $('dMdTextarea')?.focus();
      else $('dMdWysiwyg')?.focus();
    });

    const applyCurrentEditorFormat = (fmt) => {
      if (state.drawerEditMd) {
        const ta = $('dMdTextarea');
        applyMdFormat(ta, fmt);
        if (ta) scheduleMdAutoSave(ta.value);
      } else {
        applyWysiwygFormat($('dMdWysiwyg'), fmt);
      }
    };

    $('drawerBody').querySelectorAll('.md-toolbar [data-md-fmt]').forEach((btn) => {
      btn.addEventListener('mousedown', (e) => e.preventDefault());
      btn.addEventListener('click', () => applyCurrentEditorFormat(btn.dataset.mdFmt));
    });

    const wy = $('dMdWysiwyg');
    if (wy) {
      const syncEmptyClass = () => {
        const isEmpty = !serializeWysiwygToMd(wy);
        wy.classList.toggle('is-empty', isEmpty);
      };
      syncEmptyClass();

      wy.addEventListener('input', () => {
        tryWysiwygMarkdownShortcut(wy);
        syncEmptyClass();
        scheduleMdAutoSave(serializeWysiwygToMd(wy));
      });

      wy.addEventListener('change', (e) => {
        const cb = e.target.closest('input.wy-cb');
        if (!cb) return;
        const row = cb.closest('.wy-task');
        if (row) {
          row.classList.toggle('is-done', cb.checked);
          const txt = row.querySelector('.wy-task-text')?.textContent || '';
          row.classList.toggle('is-sync', !cb.checked && txt.trim().startsWith('⚡'));
        }
        scheduleMdAutoSave(serializeWysiwygToMd(wy), true);
      });

      wy.addEventListener('paste', (e) => {
        e.preventDefault();
        const text = (e.clipboardData || window.clipboardData).getData('text/plain');
        document.execCommand('insertText', false, text);
      });

      wy.addEventListener('blur', () => {
        flushMdAutoSave();
      });

      wy.addEventListener('keydown', (e) => {
        if ((e.metaKey || e.ctrlKey) && !e.altKey) {
          const k = e.key.toLowerCase();
          if (k === 'b') { e.preventDefault(); applyWysiwygFormat(wy, 'bold'); return; }
          if (k === 'i') { e.preventDefault(); applyWysiwygFormat(wy, 'italic'); return; }
          if (k === 'e') { e.preventDefault(); applyWysiwygFormat(wy, 'code'); return; }
          if (e.shiftKey && k === 'x') { e.preventDefault(); applyWysiwygFormat(wy, 'strike'); return; }
        }
        if (e.key === 'Enter' && !e.shiftKey && !e.isComposing) {
          const block = getWysiwygCurrentBlock(wy);
          if (block && block.classList?.contains('wy-task')) {
            e.preventDefault();
            const txt = (block.querySelector('.wy-task-text')?.textContent || '').trim();
            if (!txt) {
              const p = document.createElement('p');
              p.innerHTML = '<br>';
              block.replaceWith(p);
              placeCaretAtEnd(p);
            } else {
              const nextTask = createWyTaskEl('', false);
              block.after(nextTask);
              placeCaretAtEnd(nextTask.querySelector('.wy-task-text'));
            }
            scheduleMdAutoSave(serializeWysiwygToMd(wy));
          }
        }
      });

      wy.addEventListener('contextmenu', (e) => {
        e.preventDefault();
        showMdContextMenu(e.clientX, e.clientY);
      });
    }

    $('dMdTextarea')?.addEventListener('input', (e) => {
      scheduleMdAutoSave(e.target.value);
    });

    $('dMdTextarea')?.addEventListener('blur', () => {
      flushMdAutoSave();
    });

    $('dMdTextarea')?.addEventListener('keydown', (e) => {
      if ((e.metaKey || e.ctrlKey) && e.key === 'Enter') {
        e.preventDefault();
        flushMdAutoSave();
        return;
      }
      if ((e.metaKey || e.ctrlKey) && !e.altKey) {
        const k = e.key.toLowerCase();
        if (k === 'b') { e.preventDefault(); applyCurrentEditorFormat('bold'); }
        else if (k === 'i') { e.preventDefault(); applyCurrentEditorFormat('italic'); }
        else if (k === 'e') { e.preventDefault(); applyCurrentEditorFormat('code'); }
        else if (e.shiftKey && k === 'x') { e.preventDefault(); applyCurrentEditorFormat('strike'); }
      }
    });

    $('dMdTextarea')?.addEventListener('contextmenu', (e) => {
      const ta = e.target;
      if (ta.selectionStart !== ta.selectionEnd || ta.value.trim().length > 0) {
        e.preventDefault();
        showMdContextMenu(e.clientX, e.clientY);
      }
    });

    $('dStartAddRefBtn')?.addEventListener('click', () => {
      state.editingRefIdx = -1;
      state.addingRef = !state.addingRef;
      renderDrawerContent();
      if (state.addingRef) $('dRefUriInput')?.focus();
    });

    $('dCancelAddRefBtn')?.addEventListener('click', () => {
      state.addingRef = false;
      renderDrawerContent();
    });

    $('dCopyMdBtn')?.addEventListener('click', async () => {
      await flushMdAutoSave();
      copyText(state.activeItem?.markdown || it.title, '已复制正文');
    });

    $('dAddSubtaskForm')?.addEventListener('submit', async (e) => {
      e.preventDefault();
      const inp = $('dSubtaskInput');
      const text = inp.value.trim();
      if (!text) return;
      const nextMd = (it.markdown ? it.markdown.trimEnd() + '\n' : '') + `- [ ] ${text}`;
      await api(`/api/items/${encodeURIComponent(it.id)}`, { method: 'PATCH', body: { markdown: nextMd } });
      inp.value = '';
      await refreshAll();
    });

    $('dRefUriInput')?.addEventListener('input', (e) => {
      const lblInput = $('dRefLabelInput');
      if (!lblInput || lblInput.value.trim()) return;
      const uri = e.target.value.trim();
      lblInput.placeholder = uri ? `留空自动命名：${suggestRefLabel(uri)}` : '显示名称（可选，如 ob）';
    });

    $('dAddRefForm')?.addEventListener('submit', async (e) => {
      e.preventDefault();
      const uri = $('dRefUriInput').value.trim();
      if (!uri) return;
      const meta = detectRefMeta(uri);
      const label = $('dRefLabelInput').value.trim() || suggestRefLabel(uri);
      await api(`/api/items/${encodeURIComponent(it.id)}/refs`, { method: 'POST', body: { type: meta.type, label, uri } });
      state.addingRef = false;
      showToast('已添加相关链接');
      await refreshAll();
    });

    $('drawerBody').querySelectorAll('[data-edit-ref]').forEach((btn) => {
      btn.addEventListener('click', () => {
        state.addingRef = false;
        state.editingRefIdx = Number(btn.dataset.editRef);
        renderDrawerContent();
        $('drawerBody').querySelector('.ref-edit-label')?.focus();
      });
    });

    $('drawerBody').querySelectorAll('[data-cancel-ref-edit]').forEach((btn) => {
      btn.addEventListener('click', () => {
        state.editingRefIdx = -1;
        renderDrawerContent();
      });
    });

    $('drawerBody').querySelectorAll('[data-save-ref-form]').forEach((form) => {
      form.addEventListener('submit', async (e) => {
        e.preventDefault();
        const idx = Number(form.dataset.saveRefForm);
        const uri = form.querySelector('.ref-edit-uri').value.trim();
        if (!uri) return;
        const meta = detectRefMeta(uri);
        const label = form.querySelector('.ref-edit-label').value.trim() || suggestRefLabel(uri);
        await api(`/api/items/${encodeURIComponent(it.id)}/refs/${idx}`, {
          method: 'PATCH',
          body: { type: meta.type, label, uri },
        });
        state.editingRefIdx = -1;
        showToast('已更新相关链接');
        await refreshAll();
      });
    });

    $('dAddLogForm')?.addEventListener('submit', async (e) => {
      e.preventDefault();
      const inp = $('dLogTextInput');
      const text = inp.value.trim();
      if (!text) return;
      await api(`/api/items/${encodeURIComponent(it.id)}/logs`, { method: 'POST', body: { text } });
      inp.value = '';
      showToast('已添加活动记录');
      await refreshAll();
    });

    $('drawerBody').querySelectorAll('[data-edit-log]').forEach((btn) => {
      btn.addEventListener('click', () => {
        state.editingLogId = btn.dataset.editLog;
        renderDrawerContent();
        const ta = $('drawerBody').querySelector('.log-edit-textarea');
        if (ta) {
          ta.focus();
          ta.setSelectionRange(ta.value.length, ta.value.length);
        }
      });
    });

    $('drawerBody').querySelectorAll('[data-cancel-log-edit]').forEach((btn) => {
      btn.addEventListener('click', () => {
        state.editingLogId = '';
        renderDrawerContent();
      });
    });

    $('drawerBody').querySelectorAll('[data-save-log-form]').forEach((form) => {
      const submitLog = async () => {
        const logId = form.dataset.saveLogForm;
        const text = form.querySelector('.log-edit-textarea').value.trim();
        if (!text) return;
        await api(`/api/items/${encodeURIComponent(it.id)}/logs/${encodeURIComponent(logId)}`, {
          method: 'PATCH',
          body: { text },
        });
        state.editingLogId = '';
        showToast('已更新活动记录');
        await refreshAll();
      };
      form.addEventListener('submit', async (e) => {
        e.preventDefault();
        await submitLog();
      });
      form.querySelector('.log-edit-textarea')?.addEventListener('keydown', (e) => {
        if ((e.metaKey || e.ctrlKey) && e.key === 'Enter') {
          e.preventDefault();
          submitLog();
        } else if (e.key === 'Escape') {
          e.stopPropagation();
          state.editingLogId = '';
          renderDrawerContent();
        }
      });
    });

    $('drawerBody').querySelectorAll('[data-del-log]').forEach((btn) => {
      btn.addEventListener('click', async () => {
        const logId = btn.dataset.delLog;
        await api(`/api/items/${encodeURIComponent(it.id)}/logs/${encodeURIComponent(logId)}`, { method: 'DELETE' });
        showToast('已删除活动记录');
        await refreshAll();
      });
    });
  }

  /* ---------- Quick Capture Sheet ---------- */
  function syncCapDueDisplay() {
    const val = $('capDueAt')?.value || '';
    const disp = $('capDueDisplay');
    if (!disp) return;
    if (val) {
      disp.textContent = formatFriendlyDue(val);
      disp.classList.remove('is-empty');
      disp.classList.add('mono');
    } else {
      disp.textContent = '选择日期与时间…';
      disp.classList.add('is-empty');
      disp.classList.remove('mono');
    }
  }

  function persistColDrafts() {
    try { localStorage.setItem('tally_col_drafts', JSON.stringify(state.colDrafts)); } catch { /* ignore */ }
  }

  function hasCaptureDraftContent(d) {
    if (!d) return false;
    return !!(
      (d.title || '').trim() ||
      (d.markdown || '').trim() ||
      (d.source || '').trim() ||
      (d.person || '').trim() ||
      (d.waiting_on || '').trim() ||
      (d.due_at || '').trim() ||
      (d.tags || '').trim()
    );
  }

  function saveCaptureDraft() {
    if ($('captureSheet')?.hidden) return;
    const d = {
      kind: state.captureKind,
      column_id: $('capColSelect').value,
      col_touched: state.captureColTouched,
      title: $('capTitle').value,
      priority: $('capPriority')?.value || '0',
      source: $('capSource').value,
      parent_id: $('capParentSelect').value,
      person: $('capPerson').value,
      waiting_on: $('capWaiting').value,
      due_at: $('capDueAt').value,
      repeat: $('capRepeat').value,
      markdown: $('capMarkdown').value,
      tags: $('capTags').value,
    };
    if (hasCaptureDraftContent(d)) {
      state.captureDraft = d;
      try { localStorage.setItem('tally_capture_draft', JSON.stringify(d)); } catch { /* ignore */ }
      if ($('clearCaptureDraftBtn')) $('clearCaptureDraftBtn').hidden = false;
    } else {
      state.captureDraft = null;
      try { localStorage.removeItem('tally_capture_draft'); } catch { /* ignore */ }
      if ($('clearCaptureDraftBtn')) $('clearCaptureDraftBtn').hidden = true;
    }
  }

  function clearCaptureDraft() {
    state.captureDraft = null;
    state.captureColTouched = false;
    try { localStorage.removeItem('tally_capture_draft'); } catch { /* ignore */ }
    if ($('clearCaptureDraftBtn')) $('clearCaptureDraftBtn').hidden = true;
  }

  function openCaptureSheet(kind = '', parentId = '', opts = {}) {
    closeAllOverlays();
    $('capColSelect').innerHTML = state.columns.filter((c) => !c.is_archive).map((c) =>
      `<option value="${esc(c.id)}">${esc(c.name)}</option>`
    ).join('');
    const projects = state.items.filter((x) => x.kind === 'project');
    $('capParentSelect').innerHTML = `<option value="">无关联项目</option>` + projects.map((p) =>
      `<option value="${esc(p.id)}" ${p.id === parentId ? 'selected' : ''}>${esc(p.id)} · ${esc(p.title)}</option>`
    ).join('');

    const useDraft = !opts.fresh && !parentId && !opts.columnId && !opts.title && hasCaptureDraftContent(state.captureDraft);
    if (useDraft) {
      const d = state.captureDraft;
      state.captureColTouched = !!d.col_touched;
      $('capTitle').value = d.title || '';
      if ($('capPriority')) $('capPriority').value = d.priority || '0';
      $('capSource').value = d.source || '';
      $('capPerson').value = d.person || '';
      $('capWaiting').value = d.waiting_on || '';
      $('capDueAt').value = d.due_at || '';
      $('capRepeat').value = d.repeat || '';
      $('capMarkdown').value = d.markdown || '';
      $('capTags').value = d.tags || '';
      if (d.parent_id) $('capParentSelect').value = d.parent_id;
      applyCaptureKind(d.kind || 'quick', { keepColumn: true });
      if (d.column_id && state.columns.some((c) => c.id === d.column_id && !c.is_archive)) {
        $('capColSelect').value = d.column_id;
      }
      if ($('clearCaptureDraftBtn')) $('clearCaptureDraftBtn').hidden = false;
    } else {
      $('captureForm').reset();
      $('capDueAt').value = '';
      if (parentId) $('capParentSelect').value = parentId;
      if (opts.title) $('capTitle').value = opts.title;
      const targetKind = kind || 'quick';
      state.captureColTouched = !!opts.columnId;
      applyCaptureKind(targetKind, { keepColumn: !!opts.columnId });
      if (opts.columnId && state.columns.some((c) => c.id === opts.columnId && !c.is_archive)) {
        $('capColSelect').value = opts.columnId;
      }
      if ($('clearCaptureDraftBtn')) $('clearCaptureDraftBtn').hidden = !hasCaptureDraftContent(state.captureDraft);
    }
    syncCapDueDisplay();
    $('captureSheet').hidden = false;
    syncBackdrop();
    setTimeout(() => $('capTitle').focus(), 40);
  }

  function applyCaptureKind(kind, opts = {}) {
    state.captureKind = kind;
    document.querySelectorAll('.kind-segment .segment-btn').forEach((b) => {
      b.classList.toggle('is-active', b.dataset.kind === kind);
    });
    $('capSourceGroup').hidden = kind !== 'issue';
    $('insertIssueTplBtn').hidden = kind !== 'issue';
    $('capParentGroup').hidden = kind === 'project';
    const repGroup = $('capRepeatGroup');
    if (repGroup) repGroup.hidden = kind !== 'quick';
    else $('capRepeat').hidden = kind !== 'quick';
    $('capMdLabel').textContent = kind === 'quick'
      ? '描述 / 待发内容'
      : kind === 'issue'
        ? '问题描述与排查'
        : '项目描述与清单（用 - [ ] 添加子任务，⚡ 标记待讨论）';

    if (!opts.keepColumn && !state.captureColTouched) {
      const pref = kind === 'issue' ? 'issues' : kind === 'project' ? 'doing' : 'inbox';
      const found = state.columns.find((c) => c.id === pref && !c.is_archive);
      if (found) $('capColSelect').value = found.id;
    }
  }

  /* ---------- Resolve Issue Sheet ---------- */
  function openResolveSheet(id) {
    const it = state.items.find((x) => x.id === id) || state.activeItem;
    if (!it) return;
    state.resolveTargetId = id;
    $('resolveItemTitle').textContent = `${it.id} · ${it.title}`;
    $('resolveText').value = it.resolution || '';
    $('resolveSheet').hidden = false;
    syncBackdrop();
    setTimeout(() => $('resolveText').focus(), 40);
  }

  async function archiveItemWithResolution(id, resolution) {
    const it = state.items.find((x) => x.id === id) || state.activeItem;
    const prevCol = it?.column_id;
    const prevRes = it?.resolution || '';
    const archCol = state.columns.find((c) => c.is_archive);
    if (!archCol) { showToast('未找到归档列'); return; }
    const body = { column_id: archCol.id };
    if (resolution !== undefined) body.resolution = resolution;
    await api(`/api/items/${encodeURIComponent(id)}`, { method: 'PATCH', body });
    $('resolveSheet').hidden = true;
    await refreshAll();
    showToast('已归档', '撤销', async () => {
      if (!prevCol) return;
      await api(`/api/items/${encodeURIComponent(id)}`, { method: 'PATCH', body: { column_id: prevCol, resolution: prevRes } });
      await refreshAll();
    }, 5000);
  }

  async function completeItem(id) {
    const res = await api(`/api/items/${encodeURIComponent(id)}/complete`, { method: 'POST' });
    await refreshAll();
    if (res.mode === 'recurred') {
      showToast(`已完成本期，下次提醒：${res.next_due_at}`);
    } else {
      const prevCol = res.previous_column_id;
      showToast('已归档', '撤销', async () => {
        if (!prevCol) return;
        await api(`/api/items/${encodeURIComponent(id)}`, { method: 'PATCH', body: { column_id: prevCol } });
        await refreshAll();
      }, 5000);
    }
  }

  function scheduleDeleteItem(id) {
    if (state.pendingDelete) {
      clearTimeout(state.pendingDelete.timer);
      fetch(`/api/items/${encodeURIComponent(state.pendingDelete.id)}`, { method: 'DELETE', credentials: 'same-origin' });
    }
    const idx = state.items.findIndex((x) => x.id === id);
    const snapshot = idx >= 0 ? state.items[idx] : null;
    if (idx >= 0) state.items.splice(idx, 1);
    if (state.activeItem?.id === id) closeAllOverlays();
    renderHeader();
    renderBoard();

    const timer = setTimeout(async () => {
      state.pendingDelete = null;
      await fetch(`/api/items/${encodeURIComponent(id)}`, { method: 'DELETE', credentials: 'same-origin' });
      await refreshAll();
    }, 5000);
    state.pendingDelete = { id, timer, snapshot };

    showToast('已删除条目', '撤销', () => {
      if (!state.pendingDelete || state.pendingDelete.id !== id) return;
      clearTimeout(state.pendingDelete.timer);
      if (state.pendingDelete.snapshot) state.items.push(state.pendingDelete.snapshot);
      state.pendingDelete = null;
      renderHeader();
      renderBoard();
    }, 5000);
  }

  /* ---------- Settings Sheet ---------- */
  async function openSettingsSheet(tab = 'push') {
    closeAllOverlays();
    state.settingsTab = tab;
    $('settingsSheet').hidden = false;
    syncBackdrop();
    await loadSettingsTabData();
    renderSettingsSheet();
  }

  async function loadSettingsTabData() {
    const [settings, authStatus, sessionsRes, backupRes, updateRes] = await Promise.all([
      api('/api/settings'),
      api('/api/auth/status'),
      api('/api/auth/sessions'),
      api('/api/backup'),
      api('/api/update/check').catch(() => null),
    ]);
    state.settingsData = settings;
    state.auth = authStatus;
    state.sessions = sessionsRes.sessions || [];
    state.backups = backupRes.files || [];
    state.backupMeta = backupRes;
    if (updateRes) {
      state.updateInfo = updateRes;
      renderUpdateBadge();
    }
  }

  function renderUpdateBadge() {
    const btn = $('updateBadgeBtn');
    const u = state.updateInfo;
    if (!btn) return;
    if (u && u.has_update && u.latest_version) {
      btn.innerHTML = `${icon('download', 'icon-sm')}<span>新版本 ${esc(u.latest_version)}</span>`;
      btn.hidden = false;
    } else {
      btn.hidden = true;
    }
  }

  function renderSettingsSheet() {
    document.querySelectorAll('.settings-tabs .tab-btn').forEach((b) => {
      b.classList.toggle('is-active', b.dataset.stab === state.settingsTab);
    });
    const body = $('settingsBody');
    const s = state.settingsData;
    if (!s) { body.innerHTML = '<p class="helper-text">加载中…</p>'; return; }

    if (state.settingsTab === 'push') {
      body.innerHTML = `
        <div class="settings-group">
          <h3 class="settings-group-title">基础与每日早报</h3>
          <div class="field-group">
            <label class="field-label" for="sBaseURL">Tally 公网/访问地址（推送消息直达链接）</label>
            <input id="sBaseURL" type="url" class="input input-mono" value="${esc(s.base_url)}" placeholder="https://tally.yourdomain.com" />
          </div>
          <div class="field-row">
            <label class="checkbox-row"><input id="sBriefEn" type="checkbox" ${s.briefing_enabled ? 'checked' : ''} /><span>开启每日早报推送</span></label>
            <label class="checkbox-row"><input id="sBriefWk" type="checkbox" ${s.briefing_weekdays_only ? 'checked' : ''} /><span>仅工作日推送</span></label>
          </div>
          <div class="field-group" style="max-width:160px;">
            <label class="field-label" for="sBriefTime">早报时间</label>
            <input id="sBriefTime" type="time" class="input input-mono" value="${esc(s.briefing_time || '08:45')}" />
          </div>
        </div>

        <div class="settings-group">
          <div class="settings-group-head">
            <h3 class="settings-group-title">Telegram Bot</h3>
            <label class="checkbox-row"><input id="sTgEn" type="checkbox" ${s.telegram.enabled ? 'checked' : ''} /><span>启用</span></label>
          </div>
          <div class="field-row">
            <div class="field-group"><label class="field-label" for="sTgTok">Bot Token</label><input id="sTgTok" type="password" class="input input-mono" value="${esc(s.telegram.bot_token)}" placeholder="123456:ABC..." /></div>
            <div class="field-group"><label class="field-label" for="sTgChat">Chat ID</label><input id="sTgChat" type="text" class="input input-mono" value="${esc(s.telegram.chat_id)}" placeholder="-100..." /></div>
          </div>
          <div class="field-group"><label class="field-label" for="sTgBase">API Base URL（可选反代）</label><input id="sTgBase" type="url" class="input input-mono" value="${esc(s.telegram.api_base || 'https://api.telegram.org')}" /></div>
        </div>

        <div class="settings-group">
          <div class="settings-group-head">
            <h3 class="settings-group-title">企业微信群机器人</h3>
            <label class="checkbox-row"><input id="sWcEn" type="checkbox" ${s.wecom.enabled ? 'checked' : ''} /><span>启用</span></label>
          </div>
          <input id="sWcUrl" type="password" class="input input-mono" value="${esc(s.wecom.webhook_url)}" placeholder="https://qyapi.weixin.qq.com/cgi-bin/webhook/send?key=..." />
        </div>

        <div class="settings-group">
          <div class="settings-group-head">
            <h3 class="settings-group-title">钉钉自定义机器人</h3>
            <label class="checkbox-row"><input id="sDtEn" type="checkbox" ${s.dingtalk.enabled ? 'checked' : ''} /><span>启用</span></label>
          </div>
          <div class="field-row">
            <div class="field-group"><label class="field-label" for="sDtUrl">Webhook URL</label><input id="sDtUrl" type="password" class="input input-mono" value="${esc(s.dingtalk.webhook_url)}" placeholder="https://oapi.dingtalk.com/robot/send?access_token=..." /></div>
            <div class="field-group"><label class="field-label" for="sDtSec">加签 Secret（可选）</label><input id="sDtSec" type="password" class="input input-mono" value="${esc(s.dingtalk.secret)}" placeholder="SEC..." /></div>
          </div>
        </div>

        <div class="settings-group">
          <div class="settings-group-head">
            <h3 class="settings-group-title">通用 Webhook（ntfy / Bark / 自定义）</h3>
            <label class="checkbox-row"><input id="sWhEn" type="checkbox" ${s.generic_webhook.enabled ? 'checked' : ''} /><span>启用</span></label>
          </div>
          <input id="sWhUrl" type="url" class="input input-mono" value="${esc(s.generic_webhook.url)}" placeholder="https://..." />
        </div>

        <div id="pushTestResult"></div>
        <div class="sheet-foot">
          <button type="button" id="sTestPushBtn" class="btn btn-secondary">发送测试消息</button>
          <button type="button" id="sSavePushBtn" class="btn btn-primary">保存推送设置</button>
        </div>`;

      const collectPush = () => ({
        ...s,
        base_url: $('sBaseURL').value.trim(),
        briefing_enabled: $('sBriefEn').checked,
        briefing_weekdays_only: $('sBriefWk').checked,
        briefing_time: $('sBriefTime').value || '08:45',
        telegram: { enabled: $('sTgEn').checked, bot_token: $('sTgTok').value.trim(), chat_id: $('sTgChat').value.trim(), api_base: $('sTgBase').value.trim() },
        wecom: { enabled: $('sWcEn').checked, webhook_url: $('sWcUrl').value.trim() },
        dingtalk: { enabled: $('sDtEn').checked, webhook_url: $('sDtUrl').value.trim(), secret: $('sDtSec').value.trim() },
        generic_webhook: { enabled: $('sWhEn').checked, url: $('sWhUrl').value.trim() },
      });

      $('sSavePushBtn').addEventListener('click', async () => {
        const next = collectPush();
        const res = await api('/api/settings', { method: 'PUT', body: next });
        state.settingsData = res.settings;
        showToast('推送设置已保存');
      });

      $('sTestPushBtn').addEventListener('click', async () => {
        const box = $('pushTestResult');
        box.innerHTML = '<p class="helper-text">发送中…</p>';
        try {
          const res = await api('/api/notify/test', { method: 'POST', body: collectPush() });
          const summary = (res.results || []).map((r) => `${r.channel}: ${r.ok ? '成功' : r.error}`).join('；');
          box.innerHTML = `<div class="status-note ${res.ok ? 'is-ok' : 'is-err'}">${esc(summary)}</div>`;
        } catch (err) {
          box.innerHTML = `<div class="status-note is-err">${esc(err.message)}</div>`;
        }
      });
      return;
    }

    if (state.settingsTab === 'ai') {
      const llm = s.llm || { enabled: false, base_url: 'https://api.openai.com/v1', api_key: '', model: '', custom_prompt: '' };
      const originBase = (s.base_url || window.location.origin).replace(/\/+$/, '');
      const shareEntryUrl = `${originBase}/?share=1&text=`;
      body.innerHTML = `
        <div class="settings-group">
          <div class="settings-group-head">
            <h3 class="settings-group-title">OpenAI 兼容接口（粘贴聊天自动整理）</h3>
            <label class="checkbox-row"><input id="sLlmEn" type="checkbox" ${llm.enabled ? 'checked' : ''} /><span>启用 AI 整理</span></label>
          </div>
          <p class="helper-text">支持任何兼容 OpenAI <code>/chat/completions</code> 协议的服务（DeepSeek、Kimi、通义千问、OpenAI、本地 Ollama 等）。关闭或未配置时自动使用本地规则提取链接与时间。</p>
          <div class="llm-presets">
            <button type="button" class="btn btn-secondary btn-xs" data-llm-preset="deepseek">DeepSeek</button>
            <button type="button" class="btn btn-secondary btn-xs" data-llm-preset="moonshot">Kimi (Moonshot)</button>
            <button type="button" class="btn btn-secondary btn-xs" data-llm-preset="openai">OpenAI</button>
            <button type="button" class="btn btn-secondary btn-xs" data-llm-preset="ollama">Ollama 本地</button>
          </div>
          <div class="field-group">
            <label class="field-label" for="sLlmBase">API Base URL</label>
            <input id="sLlmBase" type="url" class="input input-mono" value="${esc(llm.base_url || 'https://api.openai.com/v1')}" placeholder="https://api.deepseek.com/v1" />
          </div>
          <div class="field-row">
            <div class="field-group">
              <label class="field-label" for="sLlmKey">API Key</label>
              <input id="sLlmKey" type="password" class="input input-mono" value="${esc(llm.api_key || '')}" placeholder="sk-..." />
            </div>
            <div class="field-group">
              <label class="field-label" for="sLlmModel">模型名称 (Model)</label>
              <input id="sLlmModel" type="text" class="input input-mono" value="${esc(llm.model || '')}" placeholder="例如：deepseek-chat / gpt-4o-mini" />
            </div>
          </div>
          <div class="field-group">
            <label class="field-label" for="sLlmPrompt">自定义整理规则（可选）</label>
            <textarea id="sLlmPrompt" class="textarea" rows="3" placeholder="例如：含“停线/报错”默认设为紧急问题；群名带“华东”的来源填华东A厂；正文用要点+待办清单输出。">${esc(llm.custom_prompt || '')}</textarea>
          </div>
          <div id="llmTestResult"></div>
        </div>

        <div class="settings-group">
          <h3 class="settings-group-title">手机端 PWA 快捷导入（安卓 / iOS）</h3>
          <div class="pwa-share-box">
            <p class="helper-text"><strong>Android（Chrome / Edge）：</strong>将 Tally「添加到主屏幕 / 安装应用」后，Tally 会自动出现在系统「分享」菜单中；在微信或浏览器选中文字/链接点分享 → 选 <strong>Tally</strong>，即可直达「粘贴整理」弹窗。长按桌面图标也支持快捷入口。</p>
            <p class="helper-text"><strong>iOS 快捷指令：</strong>新建快捷指令 → 获取剪贴板 → URL 编码 → 打开下方链接拼上编码文本，即可 1 键把微信复制内容送入整理弹窗：</p>
            <div class="pwa-share-url">
              <input id="sShareUrl" type="text" class="input input-mono" readonly value="${esc(shareEntryUrl)}" />
              <button type="button" id="sCopyShareUrlBtn" class="btn btn-secondary btn-sm">复制</button>
            </div>
          </div>
        </div>

        <div class="sheet-foot">
          <button type="button" id="sTestLlmBtn" class="btn btn-secondary">测试连接</button>
          <button type="button" id="sSaveLlmBtn" class="btn btn-primary">保存 AI 设置</button>
        </div>`;

      const presets = {
        deepseek: { base: 'https://api.deepseek.com/v1', model: 'deepseek-chat' },
        moonshot: { base: 'https://api.moonshot.cn/v1', model: 'moonshot-v1-8k' },
        openai: { base: 'https://api.openai.com/v1', model: 'gpt-4o-mini' },
        ollama: { base: 'http://127.0.0.1:11434/v1', model: 'qwen2.5:7b' },
      };
      body.querySelectorAll('[data-llm-preset]').forEach((btn) => {
        btn.addEventListener('click', () => {
          const p = presets[btn.dataset.llmPreset];
          if (!p) return;
          $('sLlmBase').value = p.base;
          $('sLlmModel').value = p.model;
          $('sLlmEn').checked = true;
          if (btn.dataset.llmPreset === 'ollama' && !$('sLlmKey').value.trim()) {
            $('sLlmKey').value = 'ollama';
          }
          showToast(`已填充 ${btn.textContent} 默认配置`);
        });
      });

      const collectLLM = () => ({
        enabled: $('sLlmEn').checked,
        base_url: $('sLlmBase').value.trim(),
        api_key: $('sLlmKey').value.trim(),
        model: $('sLlmModel').value.trim(),
        custom_prompt: $('sLlmPrompt').value.trim(),
      });

      $('sSaveLlmBtn').addEventListener('click', async () => {
        const next = { ...s, llm: collectLLM() };
        const res = await api('/api/settings', { method: 'PUT', body: next });
        state.settingsData = res.settings;
        showToast('AI 整理设置已保存');
      });

      $('sTestLlmBtn').addEventListener('click', async () => {
        const box = $('llmTestResult');
        box.innerHTML = '<p class="helper-text">正在测试模型接口连接…</p>';
        try {
          const res = await api('/api/ai/test', { method: 'POST', body: collectLLM() });
          if (res.ok) {
            box.innerHTML = `<div class="status-note is-ok">连接成功（${esc(res.model)} · ${res.latency_ms}ms）</div>`;
          } else {
            box.innerHTML = `<div class="status-note is-err">${esc(res.error || '连接失败')}</div>`;
          }
        } catch (err) {
          box.innerHTML = `<div class="status-note is-err">${esc(err.message)}</div>`;
        }
      });

      $('sCopyShareUrlBtn').addEventListener('click', () => copyText(shareEntryUrl, '已复制分享入口链接'));
      return;
    }

    if (state.settingsTab === 'rules') {
      const rules = s.custom_ref_rules || [];
      body.innerHTML = `
        <div class="settings-group">
          <h3 class="settings-group-title">久未更新提醒阈值（天）</h3>
          <p class="helper-text">设为 0 关闭检测。已设置未来提醒时间的卡片会自动免打扰。</p>
          <div class="field-row" style="grid-template-columns:repeat(3,minmax(0,1fr));">
            <div class="field-group"><label class="field-label" for="sStaleIssue">问题</label><input id="sStaleIssue" type="number" min="0" class="input input-mono" value="${s.stale_days_issue}" /></div>
            <div class="field-group"><label class="field-label" for="sStaleWait">等待回复</label><input id="sStaleWait" type="number" min="0" class="input input-mono" value="${s.stale_days_waiting}" /></div>
            <div class="field-group"><label class="field-label" for="sStaleProj">项目</label><input id="sStaleProj" type="number" min="0" class="input input-mono" value="${s.stale_days_project}" /></div>
          </div>
        </div>

        <div class="settings-group">
          <h3 class="settings-group-title">自定义链接识别规则</h3>
          <p class="helper-text">已内置识别 Obsidian、本地路径、GitHub、GitLab、PingCode、OneDrive、腾讯文档、阿里云盘、百度网盘、语雀、飞书、钉钉与 Notion。可为内部系统或图床域名添加自定义名称。</p>
          <div class="flat-list">
            ${rules.length ? rules.map((r, i) => `
              <div class="flat-row">
                <span><strong>${esc(r.name)}</strong> · <span class="mono">${esc(r.match)}</span></span>
                <button type="button" class="col-action-btn" data-del-rule="${i}" title="删除规则">${icon('x', 'icon-sm')}</button>
              </div>`).join('') : '<p class="helper-text">暂无自定义规则</p>'}
          </div>
          <div class="inline-add-row">
            <input id="newRuleName" type="text" class="input" style="max-width:140px;" placeholder="显示名（如 内部图床）" />
            <input id="newRuleMatch" type="text" class="input input-mono" placeholder="匹配域名或前缀（如 img.yourdomain.com）" />
            <button type="button" id="addRuleBtn" class="btn btn-secondary btn-sm">添加</button>
          </div>
        </div>

        <div class="sheet-foot">
          <button type="button" id="sSaveRulesBtn" class="btn btn-primary">保存规则</button>
        </div>`;

      body.querySelectorAll('[data-del-rule]').forEach((btn) => {
        btn.addEventListener('click', () => {
          s.custom_ref_rules.splice(Number(btn.dataset.delRule), 1);
          renderSettingsSheet();
        });
      });

      $('addRuleBtn').addEventListener('click', () => {
        const name = $('newRuleName').value.trim();
        const match = $('newRuleMatch').value.trim();
        if (!name || !match) return;
        s.custom_ref_rules = [...(s.custom_ref_rules || []), { name, match, icon: 'link' }];
        renderSettingsSheet();
      });

      $('sSaveRulesBtn').addEventListener('click', async () => {
        const next = {
          ...s,
          stale_days_issue: Math.max(0, Number($('sStaleIssue').value) || 0),
          stale_days_waiting: Math.max(0, Number($('sStaleWait').value) || 0),
          stale_days_project: Math.max(0, Number($('sStaleProj').value) || 0),
          custom_ref_rules: s.custom_ref_rules || [],
        };
        const res = await api('/api/settings', { method: 'PUT', body: next });
        state.settingsData = res.settings;
        state.customRefRules = res.settings.custom_ref_rules || [];
        showToast('提醒与链接规则已保存');
        await refreshAll();
      });
      return;
    }

    if (state.settingsTab === 'security') {
      const a = state.auth;
      const qrBlock = state.pending2FA
        ? `
          <div class="qr-box">
            <div class="qr-frame">${state.pending2FA.qr_svg}</div>
            <div style="flex:1;min-width:200px;display:flex;flex-direction:column;gap:8px;">
              <p class="helper-text">用 Google Authenticator / Apple 密码 / 1Password 扫码，或手动录入密钥：</p>
              <div class="inline-add-row">
                <input type="text" readonly class="input input-mono" value="${esc(state.pending2FA.secret)}" />
                <button type="button" class="btn btn-secondary btn-sm" id="copy2FASecretBtn">复制</button>
              </div>
              <form id="confirm2FAForm" class="inline-add-row">
                <input id="confirm2FACode" type="text" inputmode="numeric" maxlength="6" class="input input-mono" placeholder="输入 6 位验证码确认" required />
                <button type="submit" class="btn btn-primary btn-sm">启用 2FA</button>
              </form>
            </div>
          </div>`
        : '';

      body.innerHTML = `
        <div class="settings-group">
          <div class="settings-group-head">
            <h3 class="settings-group-title">TOTP 两步验证（2FA）</h3>
            <span class="badge ${a.totp_enabled ? 'badge-success' : 'badge-neutral'}">${a.totp_enabled ? (a.totp_from_env ? '已启用（环境变量托管）' : '已启用') : '未开启'}</span>
          </div>
          <p class="helper-text">访问口令为可选（当前${a.password_enabled ? '已开启' : '未开启'}）。启用 2FA 后，新设备只需验证一次 6 位动态码，即可签发 90 天长期免登 Session Cookie；连续输错 5 次会自动限流锁定 15 分钟。</p>
          ${!a.totp_enabled ? `
            <div><button type="button" id="setup2FABtn" class="btn btn-primary btn-sm">${icon('shield', 'icon-sm')}生成绑定二维码</button></div>
            ${qrBlock}
          ` : !a.totp_from_env ? `
            <form id="disable2FAForm" class="inline-add-row" style="max-width:320px;">
              <input id="disable2FACode" type="text" inputmode="numeric" maxlength="6" class="input input-mono" placeholder="输入 6 位验证码关闭" required />
              <button type="submit" class="btn btn-danger btn-sm">关闭 2FA</button>
            </form>
          ` : `<p class="helper-text">如需变更密钥，请修改服务器环境变量 TALLY_2FA_SECRET 后重启。</p>`}
          <div id="secMsg"></div>
        </div>

        <div class="settings-group">
          <div class="settings-group-head">
            <h3 class="settings-group-title">已登录设备（${state.sessions.length}）</h3>
            ${state.sessions.length > 0 ? `<button type="button" id="revokeAllBtn" class="btn btn-danger btn-xs">下线其他全部设备</button>` : ''}
          </div>
          <div class="flat-list">
            ${state.sessions.length ? state.sessions.map((sess) => `
              <div class="flat-row">
                <div>
                  <strong>${esc(sess.label)}</strong> ${sess.current ? '<span class="badge badge-teal">当前设备</span>' : ''}
                  <div class="helper-text mono">${esc(sess.ip)} · 最近活跃 ${esc(sess.last_seen_at)} · 到期 ${esc(sess.expires_at)}</div>
                </div>
                <button type="button" class="btn btn-ghost btn-xs btn-danger-ghost" data-revoke-sess="${esc(sess.id)}">下线</button>
              </div>`).join('') : '<p class="helper-text">当前无活动登录会话。</p>'}
          </div>
        </div>`;

      $('setup2FABtn')?.addEventListener('click', async () => {
        state.pending2FA = await api('/api/auth/2fa/setup', { method: 'POST' });
        renderSettingsSheet();
      });

      $('copy2FASecretBtn')?.addEventListener('click', () => copyText(state.pending2FA.secret, '已复制 2FA 密钥'));

      $('confirm2FAForm')?.addEventListener('submit', async (e) => {
        e.preventDefault();
        try {
          await api('/api/auth/2fa/confirm', { method: 'POST', body: { code: $('confirm2FACode').value.trim() } });
          state.pending2FA = null;
          showToast('2FA 已启用，本设备已自动保持登录');
          await loadSettingsTabData();
          renderSettingsSheet();
          await checkAuth();
        } catch (err) {
          $('secMsg').innerHTML = `<div class="status-note is-err">${esc(err.message)}</div>`;
        }
      });

      $('disable2FAForm')?.addEventListener('submit', async (e) => {
        e.preventDefault();
        try {
          await api('/api/auth/2fa/disable', { method: 'POST', body: { code: $('disable2FACode').value.trim() } });
          showToast('2FA 已关闭');
          await loadSettingsTabData();
          renderSettingsSheet();
          await checkAuth();
        } catch (err) {
          $('secMsg').innerHTML = `<div class="status-note is-err">${esc(err.message)}</div>`;
        }
      });

      $('revokeAllBtn')?.addEventListener('click', async () => {
        await api('/api/auth/sessions?keep_current=1', { method: 'DELETE' });
        showToast('已下线其他设备');
        await loadSettingsTabData();
        renderSettingsSheet();
      });

      body.querySelectorAll('[data-revoke-sess]').forEach((btn) => {
        btn.addEventListener('click', async () => {
          await api(`/api/auth/sessions/${encodeURIComponent(btn.dataset.revokeSess)}`, { method: 'DELETE' });
          showToast('设备已下线');
          await loadSettingsTabData();
          await checkAuth();
          renderSettingsSheet();
        });
      });
      return;
    }

    if (state.settingsTab === 'backup') {
      const bm = state.backupMeta || {};
      const u = state.updateInfo || {};
      const relHref = safeURL(u.release_url) || 'https://github.com/jefine/tally/releases';
      const dlHref = safeURL(u.download_url);
      body.innerHTML = `
        <div class="settings-group">
          <div class="settings-group-head">
            <h3 class="settings-group-title">版本与 GitHub OTA 更新</h3>
            <span class="badge ${u.has_update ? 'badge-amber' : 'badge-success'}">${u.has_update ? `发现新版本 ${esc(u.latest_version)}` : `当前 ${esc(u.current_version || 'v1.0.0')}`}</span>
          </div>
          <p class="helper-text mono">当前版本：${esc(u.current_version || 'v1.0.0')} · 最新 Release：${esc(u.latest_version || '未检测')} · 仓库：${esc(u.repo || 'jefine/tally')}</p>
          ${u.error ? `<div class="status-note is-err">${esc(u.error)}</div>` : ''}
          ${u.has_update && u.release_notes ? `<p class="helper-text" style="white-space:pre-wrap;">${esc(u.release_notes)}</p>` : ''}
          <div style="display:flex;gap:8px;flex-wrap:wrap;align-items:center;">
            <button type="button" id="checkUpdateBtn" class="btn btn-secondary btn-sm">检查更新</button>
            <a class="btn btn-secondary btn-sm" href="${esc(relHref)}" target="_blank" rel="noopener noreferrer" style="text-decoration:none;">${icon('git', 'icon-sm')}GitHub Release</a>
            ${u.has_update && dlHref ? `<a class="btn btn-secondary btn-sm" href="${esc(dlHref)}" target="_blank" rel="noopener noreferrer" style="text-decoration:none;">${icon('download', 'icon-sm')}下载安装包 (${esc(u.asset_name || 'binary')})</a>` : ''}
            ${u.has_update && u.can_self_update && dlHref ? `<button type="button" id="applyOtaBtn" class="btn btn-primary btn-sm">${icon('download', 'icon-sm')}一键 OTA 更新</button>` : ''}
          </div>
          <div id="otaMsg"></div>
        </div>
        <div class="settings-group">
          <h3 class="settings-group-title">一键导出（零锁死）</h3>
          <p class="helper-text">随时导出全量结构化 JSON 备份，或按列整理好的 Obsidian 友好 Markdown 归档文件。</p>
          <div style="display:flex;gap:8px;flex-wrap:wrap;">
            <a class="btn btn-secondary btn-sm" href="/api/export/json" download style="text-decoration:none;">${icon('download', 'icon-sm')}导出 JSON 备份</a>
            <a class="btn btn-secondary btn-sm" href="/api/export/markdown" download style="text-decoration:none;">${icon('download', 'icon-sm')}导出 Markdown 归档</a>
          </div>
        </div>
        <div class="settings-group">
          <div class="settings-group-head">
            <h3 class="settings-group-title">SQLite 自动滚动热备</h3>
            <button type="button" id="runBackupBtn" class="btn btn-primary btn-sm">立即热备一次</button>
          </div>
          <p class="helper-text mono">目录：${esc(bm.dir || './backups')} · 保留最近 ${bm.keep || 14} 份 · 上次日期：${esc(bm.last_backup_date || '尚未执行')}</p>
          <div class="flat-list">
            ${state.backups.length ? state.backups.map((f) => `
              <div class="flat-row">
                <span class="mono">${esc(f.name)}</span>
                <span class="helper-text mono">${(f.size_bytes / 1024).toFixed(1)} KB · ${esc(f.created_at)}</span>
              </div>`).join('') : '<p class="helper-text">暂无热备快照，系统会在每天凌晨自动执行一次。</p>'}
          </div>
        </div>`;

      $('checkUpdateBtn')?.addEventListener('click', async () => {
        const btn = $('checkUpdateBtn');
        btn.disabled = true;
        btn.textContent = '检查中…';
        try {
          state.updateInfo = await api('/api/update/check?force=1');
          renderUpdateBadge();
          renderSettingsSheet();
          showToast(state.updateInfo.has_update ? `发现新版本 ${state.updateInfo.latest_version}` : '当前已是最新版本');
        } catch (err) {
          showToast(err.message);
          btn.disabled = false;
          btn.textContent = '检查更新';
        }
      });

      $('applyOtaBtn')?.addEventListener('click', async () => {
        if (!window.confirm(`确认从 GitHub Release 下载并校验 ${u.latest_version} 覆盖当前程序？更新后服务会自动退出重启（systemd 托管时会自动拉起）。`)) return;
        const btn = $('applyOtaBtn');
        const msg = $('otaMsg');
        btn.disabled = true;
        btn.textContent = '正在下载并校验…';
        try {
          const res = await api('/api/update/apply', { method: 'POST' });
          msg.innerHTML = `<div class="status-note is-ok">${esc(res.message || '更新成功，正在重启…')}</div>`;
          setTimeout(() => window.location.reload(), 3500);
        } catch (err) {
          msg.innerHTML = `<div class="status-note is-err">${esc(err.message)}</div>`;
          btn.disabled = false;
          btn.textContent = '一键 OTA 更新';
        }
      });

      $('runBackupBtn')?.addEventListener('click', async () => {
        const res = await api('/api/backup', { method: 'POST' });
        state.backups = res.files || [];
        showToast(`热备完成：${res.file}`);
        await loadSettingsTabData();
        renderSettingsSheet();
      });
    }
  }

  /* ---------- Search ---------- */
  let searchTimer = null;
  function handleSearchInput(val) {
    clearTimeout(searchTimer);
    const q = val.trim();
    state.searchQuery = q;
    if (!q) {
      state.searchResults = null;
      renderBriefing();
      renderBoard();
      return;
    }
    searchTimer = setTimeout(async () => {
      try {
        const res = await api(`/api/items?q=${encodeURIComponent(q)}&include_archived=1`);
        state.searchResults = res.items || [];
        renderBriefing();
        renderBoard();
      } catch (err) {
        showToast(err.message);
      }
    }, 180);
  }

  /* ---------- Smart Paste / Chat Ingest Sheet ---------- */
  let smartPasteRefs = [];

  function syncSmartPasteActionUI() {
    const isAppend = $('spAction').value === 'append_log';
    $('spTargetItemGroup').hidden = !isAppend;
    $('spCreateFields').hidden = isAppend;
    $('spAppendFields').hidden = !isAppend;
    $('spCommitBtn').textContent = isAppend ? '追加进展' : '确认入库';
  }

  function populateSmartPasteSelects() {
    const colMap = new Map((state.columns || []).map((c) => [c.id, c]));
    const activeCols = (state.columns || []).filter((c) => !c.is_archive);
    $('spColumn').innerHTML = activeCols.map((c) => `<option value="${esc(c.id)}">${esc(c.name)}</option>`).join('');

    const projects = (state.items || []).filter((it) => it.kind === 'project' && !colMap.get(it.column_id)?.is_archive);
    $('spParent').innerHTML = '<option value="">无所属项目</option>' +
      projects.map((p) => `<option value="${esc(p.id)}">${esc(p.id)} · ${esc(p.title)}</option>`).join('');

    const activeItems = (state.items || []).filter((it) => !colMap.get(it.column_id)?.is_archive);
    $('spTargetItem').innerHTML = activeItems.map((it) => `<option value="${esc(it.id)}">${esc(it.id)} · ${esc(it.title)}</option>`).join('');
  }

  function renderSmartPasteRefs() {
    const grp = $('spRefsGroup');
    const list = $('spRefsList');
    if (!smartPasteRefs.length) {
      grp.hidden = true;
      list.innerHTML = '';
      return;
    }
    grp.hidden = false;
    list.innerHTML = smartPasteRefs.map((rf, idx) => `
      <span class="prop-ref-chip">
        <span class="prop-ref-link">${icon('link', 'icon-sm')}<span>${esc(rf.label || rf.uri)}</span></span>
        <button type="button" class="prop-ref-act" data-sp-del-ref="${idx}" title="移除链接">${icon('x', 'icon-xs')}</button>
      </span>`).join('');
  }

  async function openSmartPasteSheet(prefillText = '', autoParse = false) {
    closeAllOverlays();
    populateSmartPasteSelects();
    smartPasteRefs = [];
    $('spInputStep').hidden = false;
    $('spPreviewForm').hidden = true;
    $('spStatusNote').hidden = true;
    $('spRawText').value = prefillText || '';
    $('smartPasteSheet').hidden = false;
    syncBackdrop();

    // Update engine badge from settings if loaded
    if (!state.settingsData) {
      api('/api/settings').then((cfg) => {
        state.settingsData = cfg;
        updateSmartPasteBadge();
      }).catch(() => {});
    } else {
      updateSmartPasteBadge();
    }

    if (prefillText && autoParse) {
      await runSmartPasteParse('auto');
    } else {
      setTimeout(() => $('spRawText').focus(), 40);
    }
  }

  function updateSmartPasteBadge() {
    const badge = $('spEngineBadge');
    const llm = state.settingsData?.llm;
    if (llm && llm.enabled && llm.api_key && llm.model) {
      badge.textContent = `AI 提炼 · ${llm.model}`;
      badge.className = 'badge badge-teal';
    } else {
      badge.textContent = '本地规则';
      badge.className = 'badge';
    }
  }

  async function runSmartPasteParse(mode = 'auto') {
    const raw = $('spRawText').value.trim();
    if (!raw) {
      showToast('请先粘贴聊天记录或文本内容');
      $('spRawText').focus();
      return;
    }
    const btn = $('spParseBtn');
    const rulesBtn = $('spParseRulesBtn');
    btn.disabled = true;
    rulesBtn.disabled = true;
    btn.textContent = '整理中…';
    try {
      const res = await api('/api/ai/parse-chat', {
        method: 'POST',
        body: { text: raw, mode },
      });
      populateSmartPasteSelects();
      $('spAction').value = res.action === 'append_log' && res.target_item_id ? 'append_log' : 'create';
      if (res.target_item_id) $('spTargetItem').value = res.target_item_id;
      $('spTitle').value = res.title || '';
      $('spKind').value = res.kind || 'quick';
      if (res.column_id) $('spColumn').value = res.column_id;
      $('spPriority').value = String(res.priority || 2);
      $('spSource').value = res.source || '';
      $('spDueAt').value = res.due_at || '';
      $('spParent').value = res.parent_id || '';
      $('spPerson').value = res.person || '';
      $('spWaitingOn').value = res.waiting_on || '';
      $('spMarkdown').value = res.markdown || '';
      $('spTags').value = (res.tags || []).join(', ');
      $('spLogText').value = res.log_text || res.title || '';
      smartPasteRefs = Array.isArray(res.refs) ? res.refs.slice() : [];
      renderSmartPasteRefs();
      syncSmartPasteActionUI();

      const note = $('spStatusNote');
      if (res.warning) {
        note.className = 'status-note is-err';
        note.textContent = res.warning;
        note.hidden = false;
      } else if (res.used_llm) {
        note.className = 'status-note is-ok';
        note.textContent = `已由 ${res.model || 'AI'} 自动提炼完成，可微调后点「确认入库」。`;
        note.hidden = false;
      } else {
        note.className = 'status-note is-ok';
        note.textContent = '已按本地规则完成清洗与字段提取，可微调后点「确认入库」。';
        note.hidden = false;
      }

      $('spInputStep').hidden = true;
      $('spPreviewForm').hidden = false;
    } catch (err) {
      showToast('整理失败：' + err.message);
    } finally {
      btn.disabled = false;
      rulesBtn.disabled = false;
      btn.textContent = '一键整理';
    }
  }

  async function commitSmartPaste(e) {
    e.preventDefault();
    const action = $('spAction').value;
    const btn = $('spCommitBtn');
    btn.disabled = true;
    try {
      if (action === 'append_log') {
        const targetId = $('spTargetItem').value;
        const text = $('spLogText').value.trim();
        if (!targetId || !text) {
          showToast('请选择目标卡片并填写进展摘要');
          return;
        }
        await api(`/api/items/${encodeURIComponent(targetId)}/logs`, {
          method: 'POST',
          body: { text, evidence: '粘贴聊天整理' },
        });
        for (const rf of smartPasteRefs) {
          await api(`/api/items/${encodeURIComponent(targetId)}/refs`, { method: 'POST', body: rf }).catch(() => {});
        }
        closeAllOverlays();
        await refreshAll();
        showToast(`已追加进展到 ${targetId}`);
      } else {
        const title = $('spTitle').value.trim();
        if (!title) {
          showToast('请填写标题');
          $('spTitle').focus();
          return;
        }
        const tags = $('spTags').value.split(/[,，]/).map((t) => t.trim()).filter(Boolean);
        const created = await api('/api/items', {
          method: 'POST',
          body: {
            kind: $('spKind').value,
            column_id: $('spColumn').value,
            priority: Number($('spPriority').value) || 2,
            title,
            source: $('spSource').value.trim(),
            due_at: $('spDueAt').value.trim(),
            parent_id: $('spKind').value === 'project' ? '' : $('spParent').value,
            person: $('spPerson').value.trim(),
            waiting_on: $('spWaitingOn').value.trim(),
            markdown: $('spMarkdown').value.trim(),
            tags,
            refs: smartPasteRefs,
            evidence: '粘贴聊天整理',
          },
        });
        closeAllOverlays();
        await refreshAll();
        showToast(`已创建 ${created.id}`);
      }
    } catch (err) {
      showToast('入库失败：' + err.message);
    } finally {
      btn.disabled = false;
    }
  }

  /* ---------- Global Event Wiring ---------- */
  function bindEvents() {
    // Hydrate static icon slots
    $('searchIconSlot').innerHTML = icon('search', 'icon-sm');
    $('smartPasteIconSlot').innerHTML = icon('sparkles', 'icon-sm');
    $('newItemIconSlot').innerHTML = icon('plus', 'icon-sm');
    $('settingsBtn').innerHTML = icon('settings');
    $('logoutBtn').innerHTML = icon('logout');
    $('viewBoardIconSlot').innerHTML = icon('columns', 'icon-sm');
    $('viewListIconSlot').innerHTML = icon('list', 'icon-sm');
    $('briefingIconSlot').innerHTML = icon('sun', 'icon-sm');
    $('mobileFab').innerHTML = icon('plus');
    syncDrawerExpandUI();
    $('drawerExportBtn').innerHTML = icon('download');
    $('drawerDeleteBtn').innerHTML = icon('trash');
    $('closeDrawerBtn').innerHTML = icon('x');
    $('closeCaptureBtn').innerHTML = icon('x');
    $('closeSmartPasteBtn').innerHTML = icon('x');
    $('closeSettingsBtn').innerHTML = icon('x');
    $('closeResolveBtn').innerHTML = icon('x');
    $('closeColumnBtn').innerHTML = icon('x');

    $('themeBtn').addEventListener('click', toggleTheme);
    $('smartPasteBtn').addEventListener('click', () => openSmartPasteSheet());
    $('closeSmartPasteBtn').addEventListener('click', closeAllOverlays);
    $('cancelSmartPasteBtn').addEventListener('click', closeAllOverlays);
    $('spCancelPreviewBtn').addEventListener('click', closeAllOverlays);
    $('spParseBtn').addEventListener('click', () => runSmartPasteParse('auto'));
    $('spParseRulesBtn').addEventListener('click', () => runSmartPasteParse('rules'));
    $('spBackBtn').addEventListener('click', () => {
      $('spPreviewForm').hidden = true;
      $('spInputStep').hidden = false;
      $('spRawText').focus();
    });
    $('spAction').addEventListener('change', syncSmartPasteActionUI);
    $('spPreviewForm').addEventListener('submit', commitSmartPaste);
    $('spPasteClipBtn').addEventListener('click', async () => {
      try {
        const text = await navigator.clipboard.readText();
        if (text) {
          $('spRawText').value = text;
          showToast('已粘贴剪贴板内容');
        } else {
          showToast('剪贴板为空');
        }
      } catch {
        showToast('请直接在输入框长按或按 Ctrl+V 粘贴');
        $('spRawText').focus();
      }
    });
    $('spRefsList').addEventListener('click', (e) => {
      const btn = e.target.closest('[data-sp-del-ref]');
      if (!btn) return;
      const idx = Number(btn.dataset.spDelRef);
      if (Number.isInteger(idx) && idx >= 0 && idx < smartPasteRefs.length) {
        smartPasteRefs.splice(idx, 1);
        renderSmartPasteRefs();
      }
    });

    $('newItemBtn').addEventListener('click', () => openCaptureSheet());
    $('mobileFab').addEventListener('click', () => openCaptureSheet());
    $('settingsBtn').addEventListener('click', () => openSettingsSheet('push'));
    $('logoutBtn').addEventListener('click', async () => {
      await fetch('/api/auth/logout', { method: 'POST', credentials: 'same-origin' });
      await checkAuth();
    });

    const openCreateColumnModal = () => {
      closeAllOverlays();
      state.columnSheetMode = 'create';
      state.columnEditId = null;
      $('columnHeading').textContent = '添加列表';
      $('colNameInput').value = '';
      $('colFutureInput').checked = false;
      $('colFutureInput').closest('label').hidden = false;
      $('columnSheet').hidden = false;
      syncBackdrop();
      setTimeout(() => $('colNameInput').focus(), 40);
    };

    $('addColBtn')?.addEventListener('click', openCreateColumnModal);
    document.addEventListener('click', (e) => {
      if (e.target.closest('[data-open-add-col]')) openCreateColumnModal();
    });

    $('overdueFilterBtn')?.addEventListener('click', () => {
      state.filterOverdue = !state.filterOverdue;
      renderHeader();
      renderBoard();
    });

    $('tagFilterBtn')?.addEventListener('click', (e) => {
      e.stopPropagation();
      const allTags = [...new Set(state.items.flatMap((it) => it.tags || []).filter(Boolean))].sort();
      const html = `
        <div class="pp-list">
          <button type="button" class="pp-item${!state.filterTag ? ' is-selected' : ''}" data-pp-tag="">
            <span class="pp-item-left"><span>全部标签</span></span>
            ${!state.filterTag ? icon('check', 'icon-sm') : ''}
          </button>
          ${allTags.length ? allTags.map((t) => `
            <button type="button" class="pp-item${state.filterTag === t ? ' is-selected' : ''}" data-pp-tag="${esc(t)}">
              <span class="pp-item-left"><span># ${esc(t)}</span></span>
              ${state.filterTag === t ? icon('check', 'icon-sm') : ''}
            </button>`).join('') : `<div class="helper-text" style="padding:6px 8px;">暂无标签，可在卡片属性中添加</div>`}
        </div>`;
      openPropPopover($('tagFilterBtn'), html, (ev) => {
        const btn = ev.target.closest('[data-pp-tag]');
        if (!btn) return;
        state.filterTag = btn.dataset.ppTag;
        closePropPopover();
        renderHeader();
        renderBoard();
      });
    });

    $('sortBtn')?.addEventListener('click', (e) => {
      e.stopPropagation();
      const opts = [
        { val: 'manual', label: '手动顺序（支持拖拽排序）' },
        { val: 'priority', label: '按优先级（高 → 低）' },
        { val: 'due', label: '按提醒时间（近 → 远）' },
        { val: 'updated', label: '按最近更新' },
      ];
      const html = `
        <div class="pp-list">
          ${opts.map((o) => `
            <button type="button" class="pp-item${state.sortBy === o.val ? ' is-selected' : ''}" data-pp-sort="${o.val}">
              <span class="pp-item-left"><span>${o.label}</span></span>
              ${state.sortBy === o.val ? icon('check', 'icon-sm') : ''}
            </button>`).join('')}
        </div>`;
      openPropPopover($('sortBtn'), html, (ev) => {
        const btn = ev.target.closest('[data-pp-sort]');
        if (!btn) return;
        state.sortBy = btn.dataset.ppSort;
        localStorage.setItem('tally_sort_by', state.sortBy);
        closePropPopover();
        renderHeader();
        renderBoard();
      });
    });

    $('columnForm').addEventListener('submit', async (e) => {
      e.preventDefault();
      const name = $('colNameInput').value.trim();
      if (!name) return;
      if (state.columnSheetMode === 'create') {
        await api('/api/columns', { method: 'POST', body: { name, is_future: $('colFutureInput').checked } });
        showToast('已新增列');
      } else {
        await api(`/api/columns/${encodeURIComponent(state.columnEditId)}`, { method: 'PATCH', body: { name } });
        showToast('列已重命名');
      }
      closeAllOverlays();
      await refreshAll();
    });

    $('backdrop').addEventListener('click', closeAllOverlays);
    $('mdContextMenu')?.addEventListener('mousedown', (e) => e.preventDefault());
    $('mdContextMenu')?.addEventListener('click', (e) => {
      const item = e.target.closest('[data-md-fmt]');
      if (!item) return;
      if (state.drawerEditMd) {
        const ta = $('dMdTextarea');
        applyMdFormat(ta, item.dataset.mdFmt);
        if (ta) scheduleMdAutoSave(ta.value);
      } else {
        applyWysiwygFormat($('dMdWysiwyg'), item.dataset.mdFmt);
      }
      hideMdContextMenu();
    });
    document.addEventListener('click', (e) => {
      if (!e.target.closest('#mdContextMenu')) hideMdContextMenu();
      if (!e.target.closest('#datePopover') && !e.target.closest('#dDueTrigger') && !e.target.closest('#capDueTrigger')) {
        closeDatePopover();
      }
      if (!e.target.closest('#propPopover') && !e.target.closest('#dPropPrefsBtn') && !e.target.closest('#dPriorityTrigger') && !e.target.closest('#dParentTrigger') && !e.target.closest('#dRepeatTrigger') && !e.target.closest('#tagFilterBtn') && !e.target.closest('#sortBtn')) {
        closePropPopover();
      }
    });

    $('propPopover')?.addEventListener('click', (e) => {
      e.stopPropagation();
      if (propPopoverHandler) propPopoverHandler(e);
    });

    $('capDueTrigger')?.addEventListener('click', (e) => {
      e.stopPropagation();
      openDatePopover($('capDueTrigger'), $('capDueAt').value || '', (nextDue) => {
        $('capDueAt').value = nextDue;
        syncCapDueDisplay();
        saveCaptureDraft();
      });
    });

    $('datePopover')?.addEventListener('click', (e) => {
      e.stopPropagation();
      const presetBtn = e.target.closest('[data-dp-preset]');
      if (presetBtn) {
        const due = localInputToDueAt(presetDueAt(presetBtn.dataset.dpPreset));
        const cb = datePickerState.onCommit;
        closeDatePopover();
        if (cb) cb(due);
        return;
      }
      const navBtn = e.target.closest('[data-dp-nav]');
      if (navBtn) {
        const dir = navBtn.dataset.dpNav;
        if (dir === 'prev') {
          datePickerState.viewMonth--;
          if (datePickerState.viewMonth < 0) { datePickerState.viewMonth = 11; datePickerState.viewYear--; }
        } else if (dir === 'next') {
          datePickerState.viewMonth++;
          if (datePickerState.viewMonth > 11) { datePickerState.viewMonth = 0; datePickerState.viewYear++; }
        } else if (dir === 'today') {
          const now = new Date();
          const pad = (n) => String(n).padStart(2, '0');
          datePickerState.viewYear = now.getFullYear();
          datePickerState.viewMonth = now.getMonth();
          datePickerState.selDate = `${now.getFullYear()}-${pad(now.getMonth() + 1)}-${pad(now.getDate())}`;
        }
        renderDatePopover();
        return;
      }
      const dayBtn = e.target.closest('[data-dp-date]');
      if (dayBtn) {
        datePickerState.selDate = dayBtn.dataset.dpDate;
        renderDatePopover();
        return;
      }
      const qtBtn = e.target.closest('[data-dp-time]');
      if (qtBtn) {
        const [hh, mm] = qtBtn.dataset.dpTime.split(':');
        datePickerState.selHour = hh;
        datePickerState.selMin = mm;
        renderDatePopover();
        return;
      }
      if (e.target.closest('[data-dp-clear]')) {
        const cb = datePickerState.onCommit;
        closeDatePopover();
        if (cb) cb('');
        return;
      }
      if (e.target.closest('[data-dp-apply]')) {
        const pad = (n) => String(n).padStart(2, '0');
        const hRaw = Number($('dpHourInput')?.value ?? datePickerState.selHour);
        const mRaw = Number($('dpMinInput')?.value ?? datePickerState.selMin);
        const hh = pad(Math.max(0, Math.min(23, Number.isFinite(hRaw) ? hRaw : 9)));
        const mm = pad(Math.max(0, Math.min(59, Number.isFinite(mRaw) ? mRaw : 0)));
        const due = datePickerState.selDate ? `${datePickerState.selDate} ${hh}:${mm}` : '';
        const cb = datePickerState.onCommit;
        closeDatePopover();
        if (cb) cb(due);
      }
    });
    window.addEventListener('beforeunload', flushMdKeepaliveOnUnload);
    document.addEventListener('visibilitychange', () => {
      if (document.visibilityState === 'hidden') flushMdKeepaliveOnUnload();
    });
    $('drawerExportBtn')?.addEventListener('click', async () => {
      if (!state.activeItem) return;
      await flushMdAutoSave();
      copyText(buildObsidianMarkdown(state.activeItem), '已复制完整卡片 Markdown');
    });
    $('drawerExpandBtn').addEventListener('click', () => {
      state.drawerExpanded = !state.drawerExpanded;
      syncDrawerExpandUI();
    });
    $('closeDrawerBtn').addEventListener('click', closeAllOverlays);
    $('closeCaptureBtn').addEventListener('click', closeAllOverlays);
    $('cancelCaptureBtn').addEventListener('click', closeAllOverlays);
    $('closeSettingsBtn').addEventListener('click', closeAllOverlays);
    $('closeResolveBtn').addEventListener('click', closeAllOverlays);
    $('closeColumnBtn').addEventListener('click', closeAllOverlays);
    $('cancelColumnBtn').addEventListener('click', closeAllOverlays);

    $('toggleBriefingBtn').addEventListener('click', () => {
      state.briefingOpen = !state.briefingOpen;
      localStorage.setItem('tally_briefing', state.briefingOpen ? '1' : '0');
      renderBriefing();
    });

    $('globalSearchInput').addEventListener('input', (e) => handleSearchInput(e.target.value));
    $('clearSearchBtn').addEventListener('click', () => {
      $('globalSearchInput').value = '';
      handleSearchInput('');
    });

    document.querySelectorAll('.filter-pills .chip').forEach((btn) => {
      btn.addEventListener('click', () => {
        state.filter = btn.dataset.filter;
        renderHeader();
        renderBoard();
      });
    });

    document.querySelectorAll('.view-switch .view-btn').forEach((btn) => {
      btn.addEventListener('click', () => {
        state.viewMode = btn.dataset.view === 'list' ? 'list' : 'board';
        localStorage.setItem('tally_view_mode', state.viewMode);
        renderHeader();
        renderBoard();
      });
    });

    $('toastUndoBtn').addEventListener('click', async () => {
      const fn = state.undoAction;
      clearTimeout(state.toastTimer);
      $('toast').hidden = true;
      state.undoAction = null;
      if (fn) await fn();
    });

    // Auth Login Form
    $('authLoginForm').addEventListener('submit', async (e) => {
      e.preventDefault();
      const errBox = $('authError');
      errBox.hidden = true;
      try {
        await api('/api/auth/login', {
          method: 'POST',
          body: {
            password: $('authPasswordInput').value,
            code: $('authTotpInput').value,
            label: $('authLabelInput').value.trim(),
          },
        });
        $('authPasswordInput').value = '';
        $('authTotpInput').value = '';
        const ok = await checkAuth();
        if (ok) await refreshAll();
      } catch (err) {
        errBox.textContent = err.message;
        errBox.hidden = false;
      }
    });

    // Quick Capture Form
    document.querySelectorAll('.kind-segment .segment-btn').forEach((btn) => {
      btn.addEventListener('click', () => {
        applyCaptureKind(btn.dataset.kind);
        saveCaptureDraft();
      });
    });
    $('capColSelect').addEventListener('change', () => {
      state.captureColTouched = true;
      saveCaptureDraft();
    });
    $('captureForm').addEventListener('input', saveCaptureDraft);
    $('captureForm').addEventListener('change', saveCaptureDraft);
    $('clearCaptureDraftBtn')?.addEventListener('click', () => {
      clearCaptureDraft();
      $('captureForm').reset();
      $('capDueAt').value = '';
      syncCapDueDisplay();
      applyCaptureKind('quick');
      $('capTitle').focus();
    });
    $('insertIssueTplBtn').addEventListener('click', () => {
      $('capMarkdown').value = '## 现象\n\n\n## 临时处理\n\n\n## 排查线索\n';
      $('capMarkdown').focus();
      saveCaptureDraft();
    });

    $('captureForm').addEventListener('submit', async (e) => {
      e.preventDefault();
      const tags = $('capTags').value.split(/[,，]/).map((s) => s.trim()).filter(Boolean);
      const dueRaw = $('capDueAt').value;
      const body = {
        kind: state.captureKind,
        column_id: $('capColSelect').value,
        title: $('capTitle').value.trim(),
        priority: Number($('capPriority')?.value) || 0,
        source: state.captureKind === 'issue' ? $('capSource').value.trim() : '',
        parent_id: state.captureKind !== 'project' ? $('capParentSelect').value : '',
        person: $('capPerson').value.trim(),
        waiting_on: $('capWaiting').value.trim(),
        due_at: localInputToDueAt(dueRaw),
        due: localInputToDueAt(dueRaw),
        repeat: state.captureKind === 'quick' ? $('capRepeat').value : '',
        markdown: $('capMarkdown').value,
        tags,
      };
      await api('/api/items', { method: 'POST', body });
      clearCaptureDraft();
      closeAllOverlays();
      showToast('已创建卡片');
      await refreshAll();
    });

    // Per-column inline quick-add composer (preserves drafts & chosen kind)
    $('activeColumnsGrid').addEventListener('input', (e) => {
      const inp = e.target.closest('[data-col-draft-input]');
      if (!inp) return;
      const colId = inp.dataset.colDraftInput;
      const cur = state.colDrafts[colId] || { open: true, title: '', kind: defaultKindForColumn(colId) };
      cur.title = inp.value;
      cur.open = true;
      state.colDrafts[colId] = cur;
      persistColDrafts();
    });

    $('activeColumnsGrid').addEventListener('keydown', (e) => {
      const inp = e.target.closest('[data-col-draft-input]');
      if (!inp) return;
      if (e.key === 'Enter' && !e.shiftKey && !e.isComposing) {
        e.preventDefault();
        inp.closest('form')?.requestSubmit();
      } else if (e.key === 'Escape') {
        const colId = inp.dataset.colDraftInput;
        if (state.colDrafts[colId]) {
          state.colDrafts[colId].open = false;
          persistColDrafts();
          renderBoard();
        }
      }
    });

    $('activeColumnsGrid').addEventListener('submit', async (e) => {
      const form = e.target.closest('[data-col-quick-form]');
      if (!form) return;
      e.preventDefault();
      const colId = form.dataset.colQuickForm;
      const draft = state.colDrafts[colId] || {};
      const title = (form.querySelector('[data-col-draft-input]')?.value || '').trim();
      if (!title) return;
      const kind = draft.kind || defaultKindForColumn(colId);
      await api('/api/items', { method: 'POST', body: { kind, column_id: colId, title } });
      delete state.colDrafts[colId];
      persistColDrafts();
      showToast('已创建卡片');
      await refreshAll();
    });

    $('activeColumnsGrid').addEventListener('click', (e) => {
      const openBtn = e.target.closest('[data-col-quick-open]');
      if (openBtn) {
        const colId = openBtn.dataset.colQuickOpen;
        const cur = state.colDrafts[colId] || { title: '', kind: defaultKindForColumn(colId) };
        cur.open = true;
        state.colDrafts[colId] = cur;
        persistColDrafts();
        renderBoard();
        const ta = $('activeColumnsGrid').querySelector(`[data-col-draft-input="${CSS.escape(colId)}"]`);
        if (ta) { ta.focus(); ta.setSelectionRange(ta.value.length, ta.value.length); }
        return;
      }
      const kindBtn = e.target.closest('[data-col-draft-kind]');
      if (kindBtn) {
        const colId = kindBtn.dataset.colId;
        const cur = state.colDrafts[colId] || { open: true, title: '' };
        cur.kind = kindBtn.dataset.colDraftKind;
        cur.open = true;
        state.colDrafts[colId] = cur;
        persistColDrafts();
        renderBoard();
        $('activeColumnsGrid').querySelector(`[data-col-draft-input="${CSS.escape(colId)}"]`)?.focus();
        return;
      }
      const expandBtn = e.target.closest('[data-col-draft-expand]');
      if (expandBtn) {
        const colId = expandBtn.dataset.colDraftExpand;
        const cur = state.colDrafts[colId] || { title: '', kind: defaultKindForColumn(colId) };
        const title = (cur.title || '').trim();
        const kind = cur.kind || defaultKindForColumn(colId);
        delete state.colDrafts[colId];
        persistColDrafts();
        renderBoard();
        openCaptureSheet(kind, '', { fresh: true, columnId: colId, title });
        return;
      }
      const discardBtn = e.target.closest('[data-col-draft-discard]');
      if (discardBtn) {
        const colId = discardBtn.dataset.colDraftDiscard;
        delete state.colDrafts[colId];
        persistColDrafts();
        renderBoard();
      }
    });

    // Resolve Form
    $('resolveForm').addEventListener('submit', async (e) => {
      e.preventDefault();
      if (!state.resolveTargetId) return;
      await archiveItemWithResolution(state.resolveTargetId, $('resolveText').value.trim());
    });
    $('resolveSkipBtn').addEventListener('click', async () => {
      if (!state.resolveTargetId) return;
      await archiveItemWithResolution(state.resolveTargetId, undefined);
    });

    // Settings Tabs
    document.querySelectorAll('.settings-tabs .tab-btn').forEach((btn) => {
      btn.addEventListener('click', () => {
        state.settingsTab = btn.dataset.stab;
        renderSettingsSheet();
      });
    });

    // Drawer header controls
    $('drawerColSelect').addEventListener('change', async (e) => {
      if (!state.activeItem) return;
      const col = state.columns.find((c) => c.id === e.target.value);
      if (col?.is_archive && state.activeItem.kind === 'issue' && !state.activeItem.resolution) {
        openResolveSheet(state.activeItem.id);
        return;
      }
      await api(`/api/items/${encodeURIComponent(state.activeItem.id)}`, { method: 'PATCH', body: { column_id: e.target.value } });
      await refreshAll();
    });

    $('drawerKindSelect').addEventListener('change', async (e) => {
      if (!state.activeItem) return;
      const body = { kind: e.target.value };
      if (e.target.value === 'project') body.parent_id = '';
      await api(`/api/items/${encodeURIComponent(state.activeItem.id)}`, { method: 'PATCH', body });
      await refreshAll();
    });

    $('drawerDeleteBtn').addEventListener('click', () => {
      if (!state.activeItem) return;
      scheduleDeleteItem(state.activeItem.id);
    });

    // Delegated click handler across dynamic board, search, briefing, and drawer
    document.addEventListener('click', async (e) => {
      const stopLink = e.target.closest('[data-stop-card]');
      if (stopLink) return;

      const copyPathBtn = e.target.closest('[data-copy-path]');
      if (copyPathBtn) {
        e.stopPropagation();
        await copyText(copyPathBtn.dataset.copyPath, '已复制本地路径');
        return;
      }

      const openBtn = e.target.closest('[data-open-id]');
      if (openBtn) {
        e.stopPropagation();
        await openItemDrawer(openBtn.dataset.openId);
        return;
      }

      const mobileTab = e.target.closest('[data-mobile-col]');
      if (mobileTab) {
        state.mobileColId = mobileTab.dataset.mobileCol;
        renderBoard();
        return;
      }

      const colRename = e.target.closest('[data-col-rename]');
      if (colRename) {
        e.stopPropagation();
        const col = state.columns.find((c) => c.id === colRename.dataset.colRename);
        if (!col) return;
        closeAllOverlays();
        state.columnSheetMode = 'rename';
        state.columnEditId = col.id;
        $('columnHeading').textContent = '重命名列';
        $('colNameInput').value = col.name;
        $('colFutureInput').closest('label').hidden = true;
        $('columnSheet').hidden = false;
        syncBackdrop();
        setTimeout(() => $('colNameInput').focus(), 40);
        return;
      }

      const colMove = e.target.closest('[data-col-move]');
      if (colMove) {
        e.stopPropagation();
        await api(`/api/columns/${encodeURIComponent(colMove.dataset.colId)}`, { method: 'PATCH', body: { move: colMove.dataset.colMove } });
        await refreshAll();
        return;
      }

      const colDel = e.target.closest('[data-col-delete]');
      if (colDel) {
        e.stopPropagation();
        const col = state.columns.find((c) => c.id === colDel.dataset.colDelete);
        if (!col || !window.confirm(`确认删除列「${col.name}」？该列下的条目会自动移入首个活跃列。`)) return;
        await api(`/api/columns/${encodeURIComponent(col.id)}`, { method: 'DELETE' });
        showToast('列已删除');
        await refreshAll();
        return;
      }

      const foldedToggle = e.target.closest('[data-toggle-folded]');
      if (foldedToggle) {
        const id = foldedToggle.dataset.toggleFolded;
        state.foldedOpen[id] = !state.foldedOpen[id];
        renderBoard();
        return;
      }

      const confirmRev = e.target.closest('[data-confirm-review]');
      if (confirmRev) {
        e.stopPropagation();
        await api(`/api/items/${encodeURIComponent(confirmRev.dataset.confirmReview)}`, { method: 'PATCH', body: { needs_review: false } });
        showToast('已确认采纳');
        await refreshAll();
        return;
      }

      const delBtn = e.target.closest('[data-delete-id]');
      if (delBtn) {
        e.stopPropagation();
        scheduleDeleteItem(delBtn.dataset.deleteId);
        return;
      }

      const copyMdBtn = e.target.closest('[data-copy-md]');
      if (copyMdBtn) {
        e.stopPropagation();
        const it = state.items.find((x) => x.id === copyMdBtn.dataset.copyMd);
        if (it) await copyText(it.markdown || it.title, '已复制待发文案');
        return;
      }

      const copyArchBtn = e.target.closest('[data-copy-archive]');
      if (copyArchBtn) {
        e.stopPropagation();
        const id = copyArchBtn.dataset.copyArchive;
        const it = state.items.find((x) => x.id === id);
        if (it) {
          await copyText(it.markdown || it.title, '已复制文案');
          await completeItem(id);
        }
        return;
      }

      const completeBtn = e.target.closest('[data-complete-id]');
      if (completeBtn) {
        e.stopPropagation();
        await completeItem(completeBtn.dataset.completeId);
        return;
      }

      const resolveBtn = e.target.closest('[data-resolve-id]');
      if (resolveBtn) {
        e.stopPropagation();
        openResolveSheet(resolveBtn.dataset.resolveId);
        return;
      }

      const spawnBtn = e.target.closest('[data-spawn-kind]');
      if (spawnBtn) {
        e.stopPropagation();
        openCaptureSheet(spawnBtn.dataset.spawnKind, spawnBtn.dataset.parentId);
        return;
      }

      const delRefBtn = e.target.closest('[data-del-ref]');
      if (delRefBtn && state.activeItem) {
        await api(`/api/items/${encodeURIComponent(state.activeItem.id)}/refs/${delRefBtn.dataset.delRef}`, { method: 'DELETE' });
        await refreshAll();
        return;
      }

      const card = e.target.closest('.card[data-item-id], .list-row[data-item-id]');
      if (card) {
        await openItemDrawer(card.dataset.itemId);
      }
    });

    // Interactive Markdown Checkboxes inside Drawer
    document.addEventListener('change', async (e) => {
      const cb = e.target.closest('input[type="checkbox"][data-md-line]');
      if (!cb || !state.activeItem) return;
      const lineIdx = Number(cb.dataset.mdLine);
      const lines = (state.activeItem.markdown || '').split('\n');
      if (lines[lineIdx] === undefined) return;
      lines[lineIdx] = cb.checked
        ? lines[lineIdx].replace(/\[ \]/, '[x]')
        : lines[lineIdx].replace(/\[[xX]\]/, '[ ]');
      const nextMd = lines.join('\n');
      await api(`/api/items/${encodeURIComponent(state.activeItem.id)}`, { method: 'PATCH', body: { markdown: nextMd } });
      await refreshAll();
    });

    // Desktop Drag & Drop: cross-column move + within-column vertical reorder
    const clearDropIndicators = () => {
      document.querySelectorAll('.drop-before, .drop-after').forEach((el) => {
        el.classList.remove('drop-before', 'drop-after');
      });
    };

    document.addEventListener('dragstart', (e) => {
      const card = e.target.closest('.card[data-item-id], .list-row[data-item-id]');
      if (!card) return;
      state.dragItemId = card.dataset.itemId;
      card.classList.add('is-dragging');
      e.dataTransfer.effectAllowed = 'move';
      e.dataTransfer.setData('text/plain', state.dragItemId);
    });
    document.addEventListener('dragend', () => {
      state.dragItemId = null;
      document.querySelectorAll('.is-dragging').forEach((el) => el.classList.remove('is-dragging'));
      document.querySelectorAll('.drag-over').forEach((el) => el.classList.remove('drag-over'));
      clearDropIndicators();
    });
    document.addEventListener('dragover', (e) => {
      const col = e.target.closest('[data-drop-col]');
      if (!col || !state.dragItemId) return;
      e.preventDefault();
      col.classList.add('drag-over');
      clearDropIndicators();
      const targetCard = e.target.closest('.card[data-item-id], .list-row[data-item-id]');
      if (targetCard && targetCard.dataset.itemId !== state.dragItemId) {
        const rect = targetCard.getBoundingClientRect();
        const isBefore = e.clientY < rect.top + rect.height / 2;
        targetCard.classList.add(isBefore ? 'drop-before' : 'drop-after');
      }
    });
    document.addEventListener('dragleave', (e) => {
      const col = e.target.closest('[data-drop-col]');
      if (col && !col.contains(e.relatedTarget)) {
        col.classList.remove('drag-over');
        clearDropIndicators();
      }
    });
    document.addEventListener('drop', async (e) => {
      const col = e.target.closest('[data-drop-col]');
      if (!col || !state.dragItemId) return;
      e.preventDefault();
      col.classList.remove('drag-over');
      const targetCard = e.target.closest('.card[data-item-id], .list-row[data-item-id]');
      const isBefore = targetCard ? targetCard.classList.contains('drop-before') : false;
      clearDropIndicators();

      const itemId = state.dragItemId;
      const targetColId = col.dataset.dropCol;
      state.dragItemId = null;
      const it = state.items.find((x) => x.id === itemId);
      if (!it) return;

      const targetCol = state.columns.find((c) => c.id === targetColId);
      if (it.column_id !== targetColId && targetCol?.is_archive && it.kind === 'issue' && !it.resolution) {
        openResolveSheet(itemId);
        return;
      }

      // Build new ordered list of IDs in target column
      const colItems = sortColumnItems(state.items.filter((x) => x.column_id === targetColId && x.id !== itemId));
      const ids = colItems.map((x) => x.id);
      if (targetCard && targetCard.dataset.itemId !== itemId) {
        const refIdx = ids.indexOf(targetCard.dataset.itemId);
        if (refIdx >= 0) {
          ids.splice(isBefore ? refIdx : refIdx + 1, 0, itemId);
        } else {
          ids.push(itemId);
        }
      } else {
        ids.push(itemId);
      }

      if (it.column_id !== targetColId && targetCol?.is_archive) {
        await api(`/api/items/${encodeURIComponent(itemId)}`, { method: 'PATCH', body: { column_id: targetColId } });
      }
      await api('/api/items/reorder', { method: 'POST', body: { column_id: targetColId, item_ids: ids } });
      if (state.sortBy !== 'manual') {
        state.sortBy = 'manual';
        localStorage.setItem('tally_sort_by', 'manual');
      }
      await refreshAll();
    });

    // Keyboard shortcuts: / or Cmd/Ctrl+K to search, layered Escape, Enter/Space on collapsed rails
    document.addEventListener('keydown', (e) => {
      const active = document.activeElement;
      const tag = active?.tagName;
      const isEditing = tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT' || !!active?.isContentEditable;

      if ((e.key === 'k' || e.key === 'K') && (e.metaKey || e.ctrlKey)) {
        e.preventDefault();
        $('globalSearchInput').focus();
      } else if (e.key === '/' && !isEditing) {
        e.preventDefault();
        $('globalSearchInput').focus();
      } else if ((e.key === 'Enter' || e.key === ' ') && active?.matches?.('.column-rail[data-toggle-folded]')) {
        e.preventDefault();
        const id = active.dataset.toggleFolded;
        state.foldedOpen[id] = !state.foldedOpen[id];
        renderBoard();
      } else if (e.key === 'Escape') {
        const mdMenu = $('mdContextMenu');
        const propPop = $('propPopover');
        const datePop = $('datePopover');
        if ((mdMenu && !mdMenu.hidden) || (propPop && !propPop.hidden) || (datePop && !datePop.hidden)) {
          hideMdContextMenu();
          closePropPopover();
          closeDatePopover();
          return;
        }
        closeAllOverlays();
      }
    });

    $('updateBadgeBtn')?.addEventListener('click', () => openSettingsSheet('backup'));

    // Flush pending delete on page hide
    window.addEventListener('pagehide', () => {
      if (state.pendingDelete) {
        fetch(`/api/items/${encodeURIComponent(state.pendingDelete.id)}`, { method: 'DELETE', keepalive: true, credentials: 'same-origin' });
      }
    });
  }

  /* ---------- Boot ---------- */
  async function boot() {
    initTheme();
    if ('serviceWorker' in navigator) {
      navigator.serviceWorker.register('/sw.js').catch(() => {});
    }
    bindEvents();
    const ok = await checkAuth();
    if (!ok) return;
    await refreshAll();

    // Non-blocking passive OTA check (uses server 1h cache)
    api('/api/update/check').then((res) => {
      state.updateInfo = res;
      renderUpdateBadge();
    }).catch(() => {});

    // Deep links: notification (?item=T-102), Android PWA Share Target / iOS Shortcut (?share=1&title=&text=&url=), PWA shortcut (?new=1)
    const params = new URLSearchParams(window.location.search);
    const openId = params.get('item');
    if (openId) {
      await openItemDrawer(openId);
      return;
    }
    if (params.get('share') === '1' || params.has('text') || params.has('url')) {
      const parts = [params.get('title'), params.get('text'), params.get('url')]
        .map((v) => (v || '').trim())
        .filter(Boolean);
      const uniqueParts = [...new Set(parts)];
      const sharedText = uniqueParts.join('\n');
      window.history.replaceState({}, '', window.location.pathname);
      await openSmartPasteSheet(sharedText, sharedText.length > 0);
      return;
    }
    if (params.get('new') === '1') {
      window.history.replaceState({}, '', window.location.pathname);
      openCaptureSheet();
    }
  }

  boot().catch((err) => {
    console.error('Tally boot failed:', err);
    showToast('加载失败：' + err.message);
  });
})();
