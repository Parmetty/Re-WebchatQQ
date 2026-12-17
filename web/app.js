/* QQWeb 前端 v0.3 —— 原生 JS，无外部依赖
   v0.3: 头像/图片/表情走网关代理；@ 与群名片解析；回复引用块；主题(跟随/浅/深)；
        设置抽屉；滚动条与三档响应式；按内容去重；IndexedDB 缓存 + 断线补拉 */
const $ = (s) => document.querySelector(s);
const el = (tag, cls, html) => { const n = document.createElement(tag); if (cls) n.className = cls; if (html != null) n.innerHTML = html; return n; };

/* ---------------- QQ 表情 id → emoji（常用全集，未命中回落） ---------------- */
const FACE_MAP = {
  0:'😀',1:'😐',2:'😖',3:'😍',4:'😳',5:'😘',6:'😜',7:'😒',8:'😏',9:'😔',10:'😭',11:'😄',12:'😁',13:'😆',
  14:'😊',15:'😡',16:'😱',17:'😞',18:'😴',19:'😵',20:'🙄',21:'😅',22:'😂',23:'😊',24:'😉',25:'😲',26:'😞',
  27:'😝',28:'😋',29:'😎',30:'😱',31:'😨',32:'😫',33:'😤',34:'😰',35:'😭',36:'😇',37:'😷',38:'😈',39:'🤡',
  40:'😀',41:'😄',42:'😆',43:'😃',44:'😊',45:'😉',46:'😍',47:'😘',48:'😜',49:'😝',50:'😋',51:'😎',52:'😏',
  53:'😒',54:'😔',55:'😞',56:'😟',57:'😣',58:'😖',59:'😫',60:'😩',61:'😤',62:'😠',63:'😡',64:'😮',65:'😱',
  66:'😨',67:'😰',68:'😥',69:'😓',70:'😭',71:'😢',72:'😪',73:'😴',74:'😌',75:'😉',76:'😐',77:'😶',78:'😐',
  79:'🙄',80:'😏',81:'😬',82:'😑',83:'😯',84:'😦',85:'😧',86:'😲',87:'😴',88:'😵',89:'😷',90:'🤒',91:'🤕',
  92:'🤢',93:'🤮',94:'🤧',95:'😇',96:'🤠',97:'🤡',98:'🥳',99:'😎',100:'🤓',101:'🧐',102:'🤔',103:'🤨',104:'😐',
  105:'😑',106:'😶',107:'🙄',108:'😏',109:'😣',110:'😥',111:'😮',112:'🤐',113:'😯',114:'😪',115:'😫',116:'😴',
  117:'😌',118:'😛',119:'😜',120:'😝',121:'😒',122:'😓',123:'😔',124:'😕',125:'🙃',126:'🤑',127:'😲',128:'🙁',
  129:'😖',130:'😞',131:'😟',132:'😤',133:'😢',134:'😭',135:'😦',136:'😧',137:'😨',138:'😩',139:'😬',140:'😰',
  141:'😱',142:'😳',143:'😵',144:'😡',145:'😷',146:'😎',147:'😍',148:'😘',149:'😚',150:'😙',151:'😗',152:'😙',
  153:'😚',154:'😘',155:'😍',156:'😊',157:'☺️',158:'😚',159:'😜',160:'😝',161:'😛',162:'🖐️',163:'✋',164:'👌',
  165:'🤞',166:'✌️',167:'🤟',168:'🤘',169:'👈',170:'👉',171:'👆',172:'👇',173:'☝️',174:'✋',175:'🤚',176:'🖐️',
  177:'🖖',178:'👋',179:'🤙',180:'💪',181:'🖕',182:'✍️',183:'🙏',184:'👏',185:'🙌',186:'👐',187:'🤲',188:'🤝',
  189:'👍',190:'👎',191:'👊',192:'✊',193:'🤛',194:'🤜',195:'💅',196:'👂',197:'👃',198:'👀',199:'👁️',200:'👅',
  201:'👄',202:'💋',203:'❤️',204:'💔',205:'💕',206:'💞',207:'💓',208:'💗',209:'💖',210:'💘',211:'💝',212:'💟',
  213:'☮️',214:'✝️',215:'☪️',216:'🕉️',217:'☸️',218:'✡️',219:'🔯',220:'🕎',221:'☯️',222:'☦️',223:'🛐',224:'⛎',
  225:'♈',226:'♉',227:'♊',228:'♋',229:'♌',230:'♍',231:'♎',232:'♏',233:'♐',234:'♑',235:'♒',236:'♓',237:'🆔',
  238:'⚛️',239:'🉑',240:'☢️',241:'☣️',242:'📴',243:'📳',244:'🈶',245:'🈚',246:'🈸',247:'🈺',248:'🈷️',249:'✴️',
  250:'🆚',251:'💮',252:'🉐',253:'㊙️',254:'㊗️',255:'🈴',256:'🈵',257:'🈹',258:'🈲',259:'🅰️',260:'🅱️',
  261:'🆎',262:'🆑',263:'🅾️',264:'🆘',265:'❌',266:'⭕',267:'🛑',268:'⛔',269:'📛',270:'🚫',271:'💯',272:'💢',
  273:'♨️',274:'🚷',275:'🚯',276:'🚳',277:'🚱',278:'🔞',279:'📵',280:'🚭',281:'❗',282:'❕',283:'❓',284:'❔',
  285:'‼️',286:'⁉️',287:'🔅',288:'🔆',289:'〽️',290:'⚠️',291:'🚸',292:'🔱',293:'⚜️',294:'🔰',295:'♻️',296:'✅',
  297:'🈯',298:'💹',299:'❇️',300:'✳️'
};
const EMOJI_PANEL = ['😀','😁','😂','🤣','😊','😍','😘','😜','🤪','🤔','😎','😭','😤','😡','🥺','😴','👍','👎','🙏','👏','💪','🎉','❤️','💔','🔥','⭐','🌙','☀️','🍺','🐶'];

const state = {
  me: null, groups: [], friends: [], convs: {}, active: null,
  ws: null, wsRetry: 0, connected: false, everConnected: false,
  members: [], memberMap: {}, msgIndex: new Map(), emojiOpen: false, replyTo: null, tab: 'message',
  pins: new Set(), muted: new Set(), atTargets: [], convSettingsFor: null,
  opts: { theme: 'auto', time: true, avatar: true, mface: true, stealth: false },
  customFaces: null,
};

/* ---------------- 设置 ---------------- */
function loadOpts() {
  try {
    const raw = localStorage.getItem('qqweb_opts');
    if (raw) state.opts = { ...state.opts, ...JSON.parse(raw) };
  } catch {}
  applyTheme();
  $('#opt-time').checked = state.opts.time;
  $('#opt-avatar').checked = state.opts.avatar;
  $('#opt-mface').checked = state.opts.mface;
  $('#opt-stealth').checked = !!state.opts.stealth;
  [...document.querySelectorAll('#theme-seg button')].forEach(b => b.classList.toggle('on', b.dataset.theme === state.opts.theme));
}
function saveOpts() {
  try { localStorage.setItem('qqweb_opts', JSON.stringify(state.opts)); } catch {}
}
function applyTheme() {
  document.documentElement.dataset.theme = state.opts.theme;
  const dark = state.opts.theme === 'dark' || (state.opts.theme === 'auto' && matchMedia('(prefers-color-scheme: dark)').matches);
  document.querySelectorAll('meta[name="theme-color"]').forEach(m => { m.content = dark ? '#141517' : '#eef0f3'; });
}

/* ---------------- API ---------------- */
let booting = true;
let serverReady = false;
async function api(action, params = {}) {
  const r = await fetch('/onebot/api/' + action, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', 'X-QQWeb': '1' },
    body: JSON.stringify(params), credentials: 'same-origin',
  });
  if (r.status === 401) { location.href = '/pair'; throw new Error('unauthorized'); }
  if (r.status === 429) { toast('请求过于频繁，请稍后再试'); return { status: 'failed', retcode: 429, message: '请求过于频繁' }; }
  const ct = r.headers.get('content-type') || '';
  if (!ct.includes('json')) {
    const t = await r.text();
    const msg = r.ok ? '响应格式异常' : ('请求失败 ' + r.status);
    toast(msg);
    return { status: 'failed', retcode: r.status, message: msg + (t ? '：' + t.slice(0, 60) : '') };
  }
  const j = await r.json().catch(() => ({ status: 'failed', message: '响应解析失败' }));
  if (j.status && j.status !== 'ok') {
    const msg = j.message || j.wording || (action + ' 失败');
    if (!(booting && /协议端不可达|请求失败|响应/.test(msg)) && !(!serverReady && /协议端不可达/.test(msg))) toast(msg);
  }
  return j;
}

/* ---------------- 本地缓存 ---------------- */
const cache = {
  db: null,
  open() {
    return new Promise((res, rej) => {
      if (!('indexedDB' in window)) return rej(new Error('no idb'));
      const rq = indexedDB.open('qqweb', 1);
      rq.onupgradeneeded = () => {
        const db = rq.result;
        if (!db.objectStoreNames.contains('convs')) db.createObjectStore('convs', { keyPath: 'key' });
      };
      rq.onsuccess = () => { cache.db = rq.result; res(cache.db); };
      rq.onerror = () => rej(rq.error);
    });
  },
  tx(mode) { return cache.db.transaction('convs', mode).objectStore('convs'); },
  get(key) {
    return new Promise((res) => { try { const rq = cache.tx('readonly').get(key); rq.onsuccess = () => res(rq.result || null); rq.onerror = () => res(null); } catch { res(null); } });
  },
  all() {
    return new Promise((res) => { try { const rq = cache.tx('readonly').getAll(); rq.onsuccess = () => res(rq.result || []); rq.onerror = () => res([]); } catch { res([]); } });
  },
  put(c) {
    return new Promise((res) => {
      try {
        const msgs = (c.messages || []).slice(-200);
        const rq = cache.tx('readwrite').put({ key: c.key, msgs, preview: c.preview || '', time: c.time || 0, name: c.name, type: c.type, id: c.id, updated: Date.now() });
        rq.onsuccess = () => res(true); rq.onerror = () => res(false);
      } catch { res(false); }
    });
  },
  clear() {
    return new Promise((res) => {
      try { const rq = cache.tx('readwrite').clear(); rq.onsuccess = () => res(true); rq.onerror = () => res(false); } catch { res(false); }
    });
  },
};

/* ---------------- 工具 ---------------- */
function toast(t) {
  const n = $('#toast'); n.textContent = t; n.classList.add('show');
  clearTimeout(n._t); n._t = setTimeout(() => n.classList.remove('show'), 1800);
}
function fmtTime(ts, withDate) {
  const d = new Date(ts * 1000), now = new Date();
  const hm = String(d.getHours()).padStart(2, '0') + ':' + String(d.getMinutes()).padStart(2, '0');
  if (!withDate && d.toDateString() === now.toDateString()) return hm;
  return (d.getMonth() + 1) + '/' + d.getDate() + ' ' + hm;
}
function dayKey(ts) { return new Date(ts * 1000).toDateString(); }
function initials(s) { return (s || '?').trim().slice(0, 1).toUpperCase(); }
function hashColor(s) {
  let h = 0; for (const ch of String(s)) h = (h * 31 + ch.codePointAt(0)) % 360;
  return 'hsl(' + h + ',46%,52%)';
}
/* 头像：先出首字母，异步拉一次并缓存成 dataURL，之后重渲染不再闪烁 */
const avatarCache = new Map();
const avatarPending = new Set();
function avatarURL(type, id) {
  return type === 'group'
    ? '/avatar?gid=' + encodeURIComponent(id) + '&size=100'
    : '/avatar?uin=' + encodeURIComponent(id) + '&size=100';
}
function avatarImg(dataUrl) {
  const img = new Image();
  img.src = dataUrl; img.alt = '';
  img.style.width = '100%'; img.style.height = '100%'; img.style.objectFit = 'cover';
  return img;
}
const avatarQueue = [];
let avatarFlushTimer = null;
function paintAvatar(key, dataUrl) {
  document.querySelectorAll('[data-avkey="' + CSS.escape(key) + '"]').forEach(node => {
    node.innerHTML = '';
    node.appendChild(avatarImg(dataUrl));
  });
}
async function loadAvatarSingle(type, id) {
  const key = type + ':' + id;
  if (avatarCache.has(key) || avatarPending.has(key)) return;
  avatarPending.add(key);
  try {
    const r = await fetch(avatarURL(type, id), { credentials: 'same-origin' });
    if (!r.ok) return;
    const blob = await r.blob();
    if (!blob.size) return;
    const dataUrl = await new Promise((res, rej) => { const fr = new FileReader(); fr.onload = () => res(fr.result); fr.onerror = rej; fr.readAsDataURL(blob); });
    avatarCache.set(key, dataUrl);
    paintAvatar(key, dataUrl);
  } catch {} finally { avatarPending.delete(key); }
}
async function flushAvatars() {
  avatarFlushTimer = null;
  const batch = avatarQueue.splice(0, avatarQueue.length);
  if (!batch.length) return;
  if (batch.length > 100) { avatarQueue.push(...batch.splice(100)); avatarFlushTimer = setTimeout(flushAvatars, 30); }
  try {
    const r = await fetch('/api/avatars', {
      method: 'POST', credentials: 'same-origin',
      headers: { 'Content-Type': 'application/json', 'X-QQWeb': '1' },
      body: JSON.stringify({ items: batch.map(b => b.key) }),
    });
    if (r.ok) {
      const j = await r.json();
      const map = (j && j.avatars) || {};
      for (const b of batch) {
        const v = map[b.key];
        avatarPending.delete(b.key);
        if (v) { avatarCache.set(b.key, v); paintAvatar(b.key, v); }
      }
      return;
    }
  } catch {}
  for (const b of batch) {
    avatarPending.delete(b.key);
    loadAvatarSingle(b.type, b.id).catch(() => {});
  }
}
function loadAvatar(type, id) {
  const key = type + ':' + id;
  if (avatarCache.has(key) || avatarPending.has(key)) return;
  avatarPending.add(key);
  avatarQueue.push({ key, type, id });
  if (!avatarFlushTimer) avatarFlushTimer = setTimeout(flushAvatars, 30);
}
function avatarNode(type, id, name, cls = 'avatar') {
  const n = el('div', cls);
  n.style.setProperty('--seed', hashColor(name || id));
  n.innerHTML = '<span>' + escapeHtml(initials(name)) + '</span>';
  if (!id) return n;
  n.dataset.avkey = type + ':' + id;
  if (!state.opts.avatar) return n;
  const cached = avatarCache.get(type + ':' + id);
  if (cached) { n.innerHTML = ''; n.appendChild(avatarImg(cached)); }
  else loadAvatar(type, id);
  return n;
}
function escapeHtml(s) { return String(s == null ? '' : s).replace(/[&<>"']/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c])); }
function convKey(type, id) { return type + ':' + id; }
function fileToDataURL(file) {
  return new Promise((res, rej) => { const fr = new FileReader(); fr.onload = () => res(fr.result); fr.onerror = rej; fr.readAsDataURL(file); });
}
function contentKeyOf(m) {
  return String(m.uid) + '|' + (m.segs || []).filter(s => s.type !== 'reply').map(s => s.type === 'text' ? ('t:' + ((s.data && s.data.text) || '')) : s.type).join(',');
}
function msgKey(m) {
  const body = m.raw || (m.segs || []).map(s => s.type + JSON.stringify(s.data)).join('');
  return String(m.uid) + '|' + m.time + '|' + body;
}
function mergeMsgs(a, b) {
  const map = new Map();
  for (const m of [...a, ...b]) { if (!m) continue; const k = msgKey(m); if (!map.has(k)) map.set(k, m); }
  return [...map.values()].sort((x, y) => (x.time || 0) - (y.time || 0));
}
function displayName(uid, fallback) {
  const conv = state.convs[state.active];
  const mm = (conv && conv.type === 'group') ? state.memberMap[String(uid)] : null;
  if (mm) return mm.card || mm.nickname || fallback || String(uid);
  return fallback || String(uid);
}
function mediaURL(u) { return u ? ('/media?u=' + encodeURIComponent(u)) : ''; }

let badgeDrag = null;
let suppressConvClickUntil = 0;
function burstAt(x, y) {
  for (let i = 0; i < 10; i++) {
    const d = document.createElement('div');
    d.className = 'burst-dot';
    const a = (Math.PI * 2 * i) / 10 + Math.random() * 0.5, r = 22 + Math.random() * 20;
    d.style.left = (x - 3) + 'px'; d.style.top = (y - 3) + 'px';
    d.style.setProperty('--dx', Math.cos(a) * r + 'px');
    d.style.setProperty('--dy', Math.sin(a) * r + 'px');
    document.body.appendChild(d);
    setTimeout(() => d.remove(), 600);
  }
}
function uidName(uid) {
  if (state.me && String(uid) === String(state.me.user_id)) return state.me.nickname || String(uid);
  const mm = state.memberMap[String(uid)];
  if (mm) return mm.card || mm.nickname || String(uid);
  return String(uid);
}
function pushSystemMsg(c, type, text) {
  const m = { id: 'sys-' + Date.now() + '-' + Math.random().toString(36).slice(2, 7), time: Math.floor(Date.now() / 1000), uid: 0, name: '', segs: [], system: true, event: { type: type, text: text } };
  c.messages.push(m);
  c.time = m.time;
  if (!c.preview || c.preview === '' || true) c.preview = text;
  if (state.active === c.key) renderMessages();
  cache.put(c);
  renderList();
}

/* ---------------- 会话 ---------------- */
function upsertConv(type, id, name, extra = {}) {
  const key = convKey(type, id);
  const c = state.convs[key] || (state.convs[key] = { key, type, id, name, preview: '', time: 0, unread: 0, messages: [], loaded: false });
  if (name) c.name = name;
  Object.assign(c, extra);
  return c;
}

function convRow(c, opts = {}) {
  const pinned = state.pins.has(c.key);
  const node = el('div', 'conv-item' + (state.active === c.key ? ' active' : '') + (pinned ? ' pinned' : ''));
  node.dataset.key = c.key;
  node.addEventListener('contextmenu', (e) => { e.preventDefault(); convMenu(e.clientX, e.clientY, c); });
  node.appendChild(avatarNode(c.type, c.id, c.name));
  const meta = el('div', 'conv-meta');
  meta.appendChild(el('div', 'conv-name', escapeHtml(c.name)));
  meta.appendChild(el('div', 'conv-preview', escapeHtml(opts.sub != null ? opts.sub : (c.preview || ''))));
  node.appendChild(meta);
  if (!opts.plain) {
    const right = el('div', 'conv-right');
    if (c.time) right.appendChild(el('div', 'conv-time', fmtTime(c.time).split(' ').pop()));
    if (pinned) right.appendChild(el('div', 'pin-dot', '📌'));
    if (c.unread && !(badgeDrag && badgeDrag.key === c.key)) {
      const badge = el('div', 'badge', String(c.unread > 99 ? '99+' : c.unread));
      badge.dataset.key = c.key;
      badge.addEventListener('pointerdown', (ev) => {
        ev.preventDefault();
        ev.stopPropagation();
        const rect = badge.getBoundingClientRect();
        const ghost = el('div', 'badge badge-ghost', String(c.unread > 99 ? '99+' : c.unread));
        ghost.style.left = rect.left + 'px';
        ghost.style.top = rect.top + 'px';
        ghost.style.width = rect.width + 'px';
        ghost.style.height = rect.height + 'px';
        document.body.appendChild(ghost);
        badgeDrag = { key: c.key, ghost: ghost, startX: ev.clientX, startY: ev.clientY, moved: 0 };
        badge.style.visibility = 'hidden';
        const move = (e2) => {
          if (!badgeDrag) return;
          const dx = e2.clientX - badgeDrag.startX, dy = e2.clientY - badgeDrag.startY;
          badgeDrag.moved = Math.hypot(dx, dy);
          ghost.style.transform = 'translate(' + dx + 'px,' + dy + 'px) scale(' + Math.max(0.55, 1 - badgeDrag.moved / 180) + ')';
          ghost.style.opacity = String(Math.max(0.35, 1 - badgeDrag.moved / 150));
        };
        const finish = (e2) => {
          window.removeEventListener('pointermove', move);
          window.removeEventListener('pointerup', finish);
          window.removeEventListener('pointercancel', finish);
          if (!badgeDrag || badgeDrag.key !== c.key) return;
          const d = badgeDrag;
          badgeDrag = null;
          d.ghost.remove();
          if (d.moved > 36) {
            burstAt(e2.clientX, e2.clientY);
            c.unread = 0;
            suppressConvClickUntil = Date.now() + 200;
          }
          renderList();
        };
        window.addEventListener('pointermove', move);
        window.addEventListener('pointerup', finish);
        window.addEventListener('pointercancel', finish);
      });
      right.appendChild(badge);
    }
    node.appendChild(right);
  }
  node.addEventListener('click', () => { if (Date.now() < suppressConvClickUntil) return; openConv(c.key); });
  return node;
}

function renderContacts(q) {
  const gf = $('#group-items'), ff = $('#friend-items');
  gf.innerHTML = ''; ff.innerHTML = '';
  const groups = state.groups
    .map(x => upsertConv('group', x.group_id, x.group_name, { memberCount: x.member_count }))
    .filter(c => !q || c.name.toLowerCase().includes(q))
    .sort((a, b) => a.name.localeCompare(b.name, 'zh-Hans-CN'));
  const friends = state.friends
    .map(x => upsertConv('private', x.user_id, x.remark || x.nickname))
    .filter(c => !q || c.name.toLowerCase().includes(q))
    .sort((a, b) => a.name.localeCompare(b.name, 'zh-Hans-CN'));

  for (const c of groups) gf.appendChild(convRow(c, { plain: true, sub: c.memberCount ? c.memberCount + ' 人' : '群聊' }));
  for (const c of friends) ff.appendChild(convRow(c, { plain: true, sub: 'QQ ' + c.id }));
  $('#group-convs').style.display = groups.length ? '' : 'none';
  $('#friend-convs').style.display = friends.length ? '' : 'none';
  $('#group-convs .conv-label').textContent = '群聊（' + groups.length + '）';
  $('#friend-convs .conv-label').textContent = '好友（' + friends.length + '）';
  const shown = groups.length + friends.length;
  $('#list-empty').style.display = shown ? 'none' : '';
  $('#list-empty').textContent = q ? '没有匹配的联系人' : '暂无联系人';
  return shown;
}

function renderList() {
  const q = ($('#search').value || '').trim().toLowerCase();
  $('#search').placeholder = state.tab === 'contacts' ? '搜索联系人' : '搜索';
  if (state.tab === 'contacts') return renderContacts(q);
  $('#group-convs .conv-label').textContent = '群聊';
  $('#friend-convs .conv-label').textContent = '好友';
  const gf = $('#group-items'), ff = $('#friend-items');
  gf.innerHTML = ''; ff.innerHTML = '';
  const list = Object.values(state.convs).sort((a, b) => {
    const pa = state.pins.has(a.key) ? 1 : 0, pb = state.pins.has(b.key) ? 1 : 0;
    if (pa !== pb) return pb - pa;
    return (b.time || 0) - (a.time || 0);
  });
  let shown = 0;
  for (const c of list) {
    if (q && !c.name.toLowerCase().includes(q)) continue;
    (c.type === 'group' ? gf : ff).appendChild(convRow(c));
    shown++;
  }
  $('#group-convs').style.display = state.groups.length ? '' : 'none';
  $('#friend-convs').style.display = state.friends.length ? '' : 'none';
  $('#list-empty').style.display = shown ? 'none' : '';
  if (!state.groups.length && !state.friends.length) $('#list-empty').textContent = '暂无会话';
}

/* ---------------- 打开会话 ---------------- */
async function openConv(key) {
  const c = state.convs[key];
  if (!c) return;
  state.active = key; c.unread = 0;
  clearReply();
  try { localStorage.setItem('qqweb_last', key); } catch {}
  document.body.dataset.view = 'chat';
  $('#chat-name').textContent = c.name;
  $('#chat-sub').textContent = c.type === 'group' ? '群聊' : '好友';
  const isGroup = c.type === 'group';
  const mb = $('#btn-members');
  mb.title = isGroup ? '群成员' : '好友资料';
  mb.setAttribute('aria-label', mb.title);
  $('#member-title').textContent = isGroup ? '群成员' : '好友资料';
  renderList();
  state.members = []; state.memberMap = {};
  if (c.type === 'group') $('#members').innerHTML = '';
  else renderFriendCard(c);
  if (!c.messages.length) {
    const rec = await cache.get(key);
    if (rec && rec.msgs && rec.msgs.length) {
      c.messages = mergeMsgs([], rec.msgs.map(normalize).filter(Boolean)).filter(m => m.uid || m.segs && m.segs.length);
      c.preview = rec.preview || c.preview; c.time = rec.time || c.time;
    }
  }
  renderMessages();
  refreshConv(key, true);
}

async function refreshConv(key, withMembers) {
  const c = state.convs[key];
  if (!c) return 0;
  if (c.type === 'group' && withMembers) {
    api('get_group_member_list', { group_id: Number(c.id) }).then(j => {
      if (j.status === 'ok' && Array.isArray(j.data)) {
        state.members = j.data;
        state.memberMap = {};
        for (const m of j.data) state.memberMap[String(m.user_id)] = m;
        $('#chat-sub').textContent = '群聊 · ' + j.data.length + ' 人';
        renderMembers();
        if (state.active === key) renderMessages(); // 让 @ 与群名片立刻生效
      }
    });
  }
  const action = c.type === 'group' ? 'get_group_msg_history' : 'get_friend_msg_history';
  const params = c.type === 'group' ? { group_id: Number(c.id), count: 40 } : { user_id: Number(c.id), count: 40 };
  const j = await api(action, params);
  const msgs = j && j.data && (j.data.messages || j.data);
  if (Array.isArray(msgs)) {
    const before = c.messages.length;
    const incoming = msgs.map(normalize).filter(Boolean);
    c.messages = mergeMsgs(c.messages, incoming);
    // 服务端回来的自己消息认领本地回显（避免刷新后出现重复气泡）
    const pend = c.messages.filter(x => x.pending);
    for (const p of pend) {
      const hit = c.messages.find(x => x !== p && !x.pending && contentKeyOf(x) === contentKeyOf(p) && Math.abs((x.time || 0) - (p.time || 0)) < 300);
      if (hit) c.messages = c.messages.filter(x => x !== p);
    }
    c.loaded = true;
    if (c.messages.length) { const last = c.messages[c.messages.length - 1]; c.time = last.time; c.preview = previewOf(last); }
    cache.put(c);
    if (state.active === key) renderMessages();
    renderList();
    return c.messages.length - before;
  }
  return 0;
}

function normalize(raw) {
  if (!raw) return null;
  // 已经是内部结构（来自 IndexedDB 缓存）：直接透传，别二次解析把字段洗掉
  if (Array.isArray(raw.segs) && raw.uid !== undefined) {
    return { ...raw, self: state.me ? String(raw.uid) === String(state.me.user_id) : !!raw.self };
  }
  const m = {
    id: raw.message_id != null ? raw.message_id : (raw.message_seq != null ? 'seq' + raw.message_seq : String(Math.random()).slice(2)),
    time: raw.time || Math.floor(Date.now() / 1000),
    uid: raw.user_id || (raw.sender && raw.sender.user_id) || 0,
    name: (raw.sender && (raw.sender.card || raw.sender.nickname)) || '未知',
    role: (raw.sender && raw.sender.role) || '',
    raw: raw.raw_message || '',
    segs: raw.message || raw.message_chain || parseCQ(raw.raw_message || ''),
    self: false,
  };
  if (state.me) m.self = String(m.uid) === String(state.me.user_id);
  return m;
}

function parseCQ(s) {
  const out = []; const re = /\[CQ:([a-zA-Z0-9_.-]+)((?:,[^\]]*)?)\]/g;
  let last = 0, m;
  while ((m = re.exec(s))) {
    if (m.index > last) out.push({ type: 'text', data: { text: s.slice(last, m.index) } });
    const data = {};
    (m[2] || '').split(',').filter(Boolean).forEach(kv => { const i = kv.indexOf('='); if (i > 0) data[kv.slice(0, i)] = kv.slice(i + 1); });
    out.push({ type: m[1], data });
    last = m.index + m[0].length;
  }
  if (last < s.length) out.push({ type: 'text', data: { text: s.slice(last) } });
  return out;
}

/* ---------------- 渲染 ---------------- */
function renderMessages() {
  const box = $('#messages');
  const c = state.convs[state.active];
  box.innerHTML = '';
  if (!c) { box.appendChild(el('div', 'empty', '选择一个会话开始聊天')); return; }
  if (!c.messages.length) { box.appendChild(el('div', 'empty', '暂无消息')); return; }
  state.msgIndex = new Map();
  for (const m of c.messages) state.msgIndex.set(String(m.id), m);
  let lastDay = '', lastTime = 0;
  for (const m of c.messages) {
    const dk = dayKey(m.time);
    if (dk !== lastDay) {
      lastDay = dk;
      const d = new Date(m.time * 1000);
      box.appendChild(el('div', 'day-sep', (d.getMonth() + 1) + '月' + d.getDate() + '日'));
      lastTime = 0;
    }
    if (m.system) {
      box.appendChild(el('div', 'msg-system', escapeHtml((m.event && m.event.text) || '')));
      lastTime = m.time;
      continue;
    }
    const showTime = state.opts.time && (m.time - lastTime > 300 || lastTime === 0);
    box.appendChild(messageNode(m, showTime));
    lastTime = m.time;
  }
  box.scrollTop = box.scrollHeight;
}

function findReply(seg) {
  const id = seg.data && (seg.data.id || seg.data.message_id);
  if (id && state.msgIndex.has(String(id))) return state.msgIndex.get(String(id));
  return null;
}

function messageNode(m, showTime) {
  const wrap = el('div', 'msg' + (m.self ? ' self' : ''));
  wrap.dataset.id = m.id;
  const av = avatarNode('user', m.uid, displayName(m.uid, m.name));
  av.addEventListener('contextmenu', (e) => { e.preventDefault(); e.stopPropagation(); avatarMenu(e.clientX, e.clientY, m.uid, state.convs[state.active]); });
  wrap.appendChild(av);
  const body = el('div', 'msg-body');

  const head = el('div', 'msg-head');
  head.appendChild(el('span', 'msg-name', escapeHtml(displayName(m.uid, m.name))));
  if (m.role === 'owner' || m.role === 'admin') head.appendChild(el('span', 'msg-role', m.role === 'owner' ? '群主' : '管理'));
  if (m.stealth) head.appendChild(el('span', 'stealth-tag', '隐身'));
  if (showTime) head.appendChild(el('span', 'msg-time', fmtTime(m.time)));
  body.appendChild(head);

  const segs = m.segs || [];
  const replySeg = segs.find(s => s.type === 'reply');
  if (replySeg) {
    const quoted = findReply(replySeg);
    const text = quoted ? (displayName(quoted.uid, quoted.name) + '：' + previewOf(quoted)) : '回复了一条消息';
    body.appendChild(el('div', 'reply-quote', escapeHtml(text)));
  }

  const bubble = el('div', 'bubble');
  bubble.appendChild(segmentsNode(segs.filter(s => s.type !== 'reply')));
  body.appendChild(bubble);
  wrap.appendChild(body);

  let pressTimer = null;
  const openMenu = (x, y) => showMenu(x, y, m);
  wrap.addEventListener('contextmenu', (e) => { e.preventDefault(); openMenu(e.clientX, e.clientY); });
  wrap.addEventListener('pointerdown', (e) => { if (e.pointerType === 'mouse') return; pressTimer = setTimeout(() => openMenu(e.clientX, e.clientY), 480); });
  const cancel = () => clearTimeout(pressTimer);
  wrap.addEventListener('pointerup', cancel); wrap.addEventListener('pointermove', cancel); wrap.addEventListener('pointercancel', cancel);
  return wrap;
}

function imgNode(src, alt) {
  const img = new Image();
  img.loading = 'lazy'; img.alt = alt || '';
  img.src = src;
  img.onerror = () => { img.replaceWith(el('span', 'mface', escapeHtml(alt || '图片加载失败'))); };
  img.addEventListener('click', () => window.open(src, '_blank'));
  return img;
}

function segmentsNode(segs) {
  const frag = document.createDocumentFragment();
  for (const s of (segs || [])) {
    const t = s.type, d = s.data || {};
    if (t === 'text') frag.appendChild(document.createTextNode(d.text || ''));
    else if (t === 'at') {
      const name = d.qq === 'all' ? '全体成员' : displayName(d.qq, d.name);
      frag.appendChild(el('span', 'at', '@' + escapeHtml(name)));
    }
    else if (t === 'image') {
      let src = '';
      if (d.url) src = mediaURL(d.url);
      else if (d.file && (d.file.startsWith('base64://') || d.file.startsWith('data:'))) src = d.file;
      if (src) frag.appendChild(imgNode(src, d.summary || '图片'));
      else frag.appendChild(el('span', 'mface', '图片'));
    }
    else if (t === 'mface') {
      const u = d.url || '';
      if (u && state.opts.mface) {
        if (/\.mp4|\.gif\.mp4|\/0\?.*video/i.test(u) || /video/i.test(d.summary || '')) {
          const v = document.createElement('video');
          v.src = mediaURL(u); v.autoplay = true; v.muted = true; v.loop = true; v.playsInline = true;
          v.style.maxWidth = 'min(180px,52vw)'; v.style.borderRadius = '8px';
          v.onerror = () => v.replaceWith(el('span', 'mface', escapeHtml(d.summary || '动画表情')));
          frag.appendChild(v);
        } else {
          frag.appendChild(imgNode(mediaURL(u), d.summary || '动画表情'));
        }
      } else {
        frag.appendChild(el('span', 'mface', escapeHtml(d.summary || '动画表情')));
      }
    }
    else if (t === 'face') {
      const ch = FACE_MAP[Number(d.id)];
      const node = el('span', 'face', ch || '🙂');
      node.title = '表情 ' + (d.id || '');
      frag.appendChild(node);
    }
    else if (t === 'forward' || t === 'node') frag.appendChild(el('span', 'mface', d.summary || '聊天记录'));
    else if (t === 'record') frag.appendChild(el('span', 'mface', '语音'));
    else if (t === 'video') {
      let src = '';
      if (d.url) src = mediaURL(d.url);
      else if (d.file && /^https?:\/\//.test(d.file)) src = mediaURL(d.file);
      if (src) {
        const v = document.createElement('video');
        v.src = src; v.controls = true; v.preload = 'metadata'; v.playsInline = true;
        v.style.maxWidth = 'min(240px, 60vw)'; v.style.borderRadius = '8px';
        if (d.poster) v.poster = mediaURL(d.poster);
        v.onerror = () => v.replaceWith(el('span', 'mface', '视频'));
        frag.appendChild(v);
      } else frag.appendChild(el('span', 'mface', '视频'));
    }
    else if (t === 'file') frag.appendChild(el('span', 'mface', escapeHtml(d.name || '文件')));
    else if (t === 'json' || t === 'xml') frag.appendChild(el('span', 'mface', '卡片消息'));
    else if (d.text) frag.appendChild(document.createTextNode(d.text));
  }
  return frag;
}

function showMenu(x, y, m) {
  document.querySelectorAll('.msg-menu').forEach(n => n.remove());
  const menu = el('div', 'msg-menu');
  const rep = el('button', null, '回复');
  rep.onclick = () => { setReply(m); menu.remove(); };
  menu.appendChild(rep);
  const quote = el('button', null, '引用');
  quote.onclick = () => { setReply(m); menu.remove(); };
  menu.appendChild(quote);
  const copy = el('button', null, '复制');
  copy.onclick = () => { navigator.clipboard?.writeText(m.raw || ''); toast('已复制'); menu.remove(); };
  menu.appendChild(copy);
  if (m.self) {
    const rec = el('button', null, '撤回');
    rec.onclick = () => { recall(m); menu.remove(); };
    menu.appendChild(rec);
  }
  document.body.appendChild(menu);
  const r = menu.getBoundingClientRect();
  menu.style.left = Math.min(x, innerWidth - r.width - 8) + 'px';
  menu.style.top = Math.min(y, innerHeight - r.height - 8) + 'px';
  setTimeout(() => document.addEventListener('click', () => menu.remove(), { once: true }), 0);
}

function setReply(m) {
  state.replyTo = m;
  const bar = $('#reply-bar');
  bar.querySelector('.reply-bar-text').innerHTML = '回复 <b>' + escapeHtml(displayName(m.uid, m.name)) + '</b>：' + escapeHtml(previewOf(m) || '消息');
  bar.hidden = false;
  $('#input').focus();
}
function clearReply() {
  state.replyTo = null;
  const bar = $('#reply-bar');
  if (bar) bar.hidden = true;
}

async function recall(m) {
  const c = state.convs[state.active];
  const j = await api('delete_msg', { message_id: Number(m.id) || m.id });
  if (j.status === 'ok') {
    c.messages = c.messages.filter(x => String(x.id) !== String(m.id));
    cache.put(c);
    renderMessages(); toast('已撤回');
  }
}

/* ---------------- 成员 ---------------- */
function renderMembers() {
  const box = $('#members'); box.innerHTML = '';
  const sorted = [...state.members].sort((a, b) => (rank(a.role) - rank(b.role)) || (a.user_id - b.user_id));
  for (const m of sorted) {
    const node = el('div', 'member');
    node.addEventListener('contextmenu', (e) => { e.preventDefault(); avatarMenu(e.clientX, e.clientY, m.user_id, state.convs[state.active]); });
    node.appendChild(avatarNode('user', m.user_id, m.card || m.nickname));
    const meta = el('div', 'member-meta');
    meta.appendChild(el('div', 'member-name', escapeHtml(m.card || m.nickname)));
    const roleName = m.role === 'owner' ? '群主' : m.role === 'admin' ? '管理员' : (m.title || '');
    if (roleName) meta.appendChild(el('div', 'member-role', escapeHtml(roleName)));
    node.appendChild(meta);
    const poke = el('button', 'poke', '👆');
    poke.title = '戳一戳';
    poke.onclick = () => pokeUser(m.user_id);
    node.appendChild(poke);
    box.appendChild(node);
  }
}
function rank(r) { return r === 'owner' ? 0 : r === 'admin' ? 1 : 2; }

/* 私聊：右侧显示好友资料卡，而不是上一个群的成员列表 */
function renderFriendCard(c) {
  const box = $('#members');
  box.innerHTML = '';
  const card = el('div', 'member-card');
  card.appendChild(avatarNode('user', c.id, c.name));
  card.appendChild(el('div', 'mc-name', escapeHtml(c.name)));
  card.appendChild(el('div', 'mc-id', 'QQ ' + c.id));
  box.appendChild(card);
}
async function pokeUser(uid) {
  const c = state.convs[state.active];
  if (!c || c.type !== 'group') return;
  await api('group_poke', { group_id: Number(c.id), user_id: Number(uid) });
  toast('已戳一戳');
}

/* ---------------- 发送 ---------------- */
async function dispatch(segs, echoSegs) {
  const c = state.convs[state.active];
  if (!c) return null;

  const textOf = (arr) => (echoSegs || arr).map(s => s.type === 'text' ? s.data.text : s.type === 'image' ? '[图片]' : s.type === 'face' ? (FACE_MAP[Number(s.data.id)] || '') : '').join('');

  // 隐身模式：只在本地显示，不发往 QQ
  if (state.opts.stealth) {
    const localMsg = normalize({
      message_id: 'local-' + Date.now() + '-' + Math.random().toString(36).slice(2, 6),
      time: Math.floor(Date.now() / 1000), user_id: state.me.user_id,
      sender: { nickname: state.me.nickname, card: '' }, message: echoSegs || segs,
      raw_message: textOf(segs),
    });
    localMsg.stealth = true;
    c.messages.push(localMsg);
    c.preview = previewOf(c.messages[c.messages.length - 1]); c.time = Math.floor(Date.now() / 1000);
    cache.put(c); renderMessages(); renderList();
    toast('隐身模式：仅本页可见');
    return { status: 'ok', stealth: true };
  }

  const params = { message: segs };
  const echoTime = Math.floor(Date.now() / 1000);
  const text = textOf(echoSegs || segs);
  const echo = normalize({
    message_id: 'pending-' + Date.now() + '-' + Math.random().toString(36).slice(2, 6),
    time: echoTime, user_id: state.me.user_id,
    sender: { nickname: state.me.nickname, card: '' }, message: echoSegs || segs, raw_message: text,
  });
  echo.pending = true;  // 本地先回显，等服务端事件/历史回来认领
  c.messages.push(echo);
  c.preview = previewOf(echo); c.time = echoTime;
  cache.put(c); renderMessages(); renderList();
  let j;
  if (c.type === 'group') { params.group_id = Number(c.id); j = await api('send_group_msg', params); }
  else { params.user_id = Number(c.id); j = await api('send_private_msg', params); }
  if (j && j.status === 'ok') {
    const id = j.data && j.data.message_id;
    if (id != null) echo.id = id;
    cache.put(c);
    return j;
  }
  // 发送失败：移除本地回显
  c.messages = c.messages.filter(x => x !== echo);
  cache.put(c); renderMessages(); renderList();
  toast('发送失败' + (j && (j.message || j.wording) ? '：' + (j.message || j.wording) : ''));
  return j;
}

async function send() {
  const input = $('#input');
  const text = input.value.trim();
  if (!text) return;
  const segs = [];
  if (state.replyTo) segs.push({ type: 'reply', data: { id: String(state.replyTo.id) } });
  for (const t of state.atTargets) segs.push({ type: 'at', data: { qq: String(t.uid) } });
  state.atTargets = [];
  segs.push({ type: 'text', data: { text } });
  input.value = ''; autoGrow(); clearReply();
  await dispatch(segs);
}

async function sendImageFile(file) {
  if (!file) return;
  if (!/^image\//.test(file.type)) return toast('只支持图片文件');
  if (file.size > 6 * 1024 * 1024) return toast('图片超过 6MB');
  const dataUrl = await fileToDataURL(file);
  const b64 = dataUrl.slice(dataUrl.indexOf(',') + 1);
  toast('发送中…');
  await dispatch(
    [{ type: 'image', data: { file: 'base64://' + b64, summary: '[图片]' } }],
    [{ type: 'image', data: { file: dataUrl, summary: '[图片]' } }],
  );
}

function insertAtCursor(text) {
  const i = $('#input');
  const s = i.selectionStart ?? i.value.length;
  i.value = i.value.slice(0, s) + text + i.value.slice(i.selectionEnd ?? s);
  i.selectionStart = i.selectionEnd = s + text.length;
  i.focus(); autoGrow();
}

/* ---------------- 表情面板 ---------------- */
function toggleEmoji() {
  let panel = $('#emoji-panel');
  if (panel) { panel.remove(); return; }
  panel = el('div'); panel.id = 'emoji-panel';
  const tabs = el('div', 'emoji-tabs');
  const body = el('div', 'emoji-body');
  panel.appendChild(tabs); panel.appendChild(body);

  const renderTab = (which) => {
    tabs.innerHTML = ''; body.innerHTML = '';
    const t1 = el('button', which === 'emoji' ? 'on' : '', '表情');
    const t2 = el('button', which === 'face' ? 'on' : '', '收藏表情');
    t1.onclick = (e) => { e.stopPropagation(); renderTab('emoji'); };
    t2.onclick = (e) => { e.stopPropagation(); renderTab('face'); };
    tabs.appendChild(t1); tabs.appendChild(t2);

    if (which === 'emoji') {
      const grid = el('div', 'emoji-grid');
      for (const ch of EMOJI_PANEL) {
        const b = el('button', 'emoji-cell', ch);
        b.onclick = () => insertAtCursor(ch);
        grid.appendChild(b);
      }
      body.appendChild(grid);
      body.appendChild(el('div', 'emoji-label', 'QQ 表情（点击直接发送）'));
      const faces = el('div', 'emoji-grid');
      const ids = [14, 1, 5, 21, 22, 33, 96, 102, 179, 178, 187, 182, 203, 205, 269, 264];
      for (const id of ids) {
        const b = el('button', 'emoji-cell', FACE_MAP[id] || '🙂');
        b.title = 'QQ 表情 ' + id;
        b.onclick = () => { dispatch([{ type: 'face', data: { id: String(id) } }]); };
        faces.appendChild(b);
      }
      body.appendChild(faces);
      return;
    }

    // 收藏表情
    const grid = el('div', 'face-grid');
    body.appendChild(grid);
    const paint = (list) => {
      grid.innerHTML = '';
      for (const it of list) {
        const b = el('button');
        const img = new Image();
        img.loading = 'lazy';
        img.src = mediaURL(it.url);
        img.alt = it.desc || '收藏表情';
        img.onerror = () => { b.textContent = '🙂'; };
        b.appendChild(img);
        b.title = it.desc || '收藏表情';
        b.onclick = (e) => { e.stopPropagation(); dispatch([{ type: 'image', data: { file: it.url, summary: '[动画表情]' } }]); };
        b.addEventListener('contextmenu', (e) => { e.preventDefault(); e.stopPropagation(); faceMenu(e.clientX, e.clientY, it, reload); });
        grid.appendChild(b);
      }
      if (!list.length) grid.appendChild(el('div', 'empty', '没有收藏表情'));
    };
    const reload = () => { state.customFaces = null; renderTab('face'); };
    if (state.customFaces) { paint(state.customFaces); return; }
    grid.appendChild(el('div', 'empty', '加载中…'));
    api('fetch_custom_face_detail', { count: 500 }).then(j => {
      const list = (j && Array.isArray(j.data) ? j.data : []).filter(x => x && x.url);
      state.customFaces = list;
      paint(list);
      if (t2) t2.textContent = '收藏表情（' + list.length + '）';
    }).catch(() => paint([]));
  };

  renderTab('emoji');
  $('.composer').appendChild(panel);
}

/* ---------------- WebSocket ---------------- */
function connectWS() {
  const proto = location.protocol === 'https:' ? 'wss' : 'ws';
  let ws;
  try { ws = new WebSocket(proto + '://' + location.host + '/onebot/ws'); } catch { return retryWS(); }
  state.ws = ws;
  ws.onopen = async () => {
    state.connected = true; state.wsRetry = 0; setDot('on');
    if (state.everConnected) {
      toast('已重连，正在补齐消息…');
      if (state.active) await refreshConv(state.active, false);
    }
    state.everConnected = true;
  };
  ws.onclose = () => { state.connected = false; setDot('err'); retryWS(); };
  ws.onerror = () => setDot('err');
  ws.onmessage = (ev) => { let d; try { d = JSON.parse(ev.data); } catch { return; } handleEvent(d); };
}
function retryWS() {
  const n = Math.min(++state.wsRetry, 10);
  setDot('err');
  setTimeout(connectWS, 800 * n);
}
function setDot(cls) { $('#conn-dot').className = 'dot ' + cls; }

function handleEvent(d) {
  if (d.post_type === 'qqweb' && d.type === 'bridge_down') { setDot('err'); return; }
  if (d.post_type === 'meta_event') return;
  if (d.post_type === 'message' || d.post_type === 'message_sent') {
    const isGroup = d.message_type === 'group';
    const id = isGroup ? d.group_id : (d.user_id === state.me.user_id ? d.target_id : d.user_id);
    if (!id) return;
    const m = normalize(d);
    const key = convKey(isGroup ? 'group' : 'private', id);
    let c = state.convs[key];
    if (!c) c = upsertConv(isGroup ? 'group' : 'private', id, isGroup ? (d.group_name || '群 ' + id) : ((d.sender && d.sender.nickname) || String(id)));
    const isSelf = state.me && String(m.uid) === String(state.me.user_id);
    const ck = contentKeyOf(m);
    if (isSelf) {
      const idx = c.messages.findIndex(x => x.pending && contentKeyOf(x) === ck && Math.abs((x.time || 0) - (m.time || 0)) < 180);
      if (idx >= 0) c.messages[idx] = m;                 // 认领：用服务端版本替换本地回显
      else if (!c.messages.some(x => contentKeyOf(x) === ck && Math.abs((x.time || 0) - (m.time || 0)) < 180)) c.messages.push(m);
    } else if (!c.messages.some(x => msgKey(x) === msgKey(m) || (contentKeyOf(x) === ck && String(x.uid) === String(m.uid) && Math.abs((x.time || 0) - (m.time || 0)) < 30))) {
      c.messages.push(m);
    }
    c.preview = previewOf(m); c.time = m.time;
    if (state.active === key) renderMessages();
    else if (!state.muted.has(key)) c.unread = (c.unread || 0) + 1;
    cache.put(c);
    renderList();
  }
  if (d.post_type === 'notice') {
    if (d.notice_type === 'group_recall') {
      const key = convKey('group', d.group_id);
      const c = state.convs[key];
      if (c) { c.messages = c.messages.filter(x => String(x.id) !== String(d.message_id)); cache.put(c); if (state.active === key) renderMessages(); }
    } else if (d.notice_type === 'notify' && d.sub_type === 'poke') {
      toast('有人戳了你一下');
      const isGroup = !!d.group_id;
      const selfId = state.me && state.me.user_id;
      const from = d.sender_id || d.user_id;
      const to = d.target_id;
      const convId = isGroup ? d.group_id : (String(from) === String(selfId) ? to : from);
      const key = convKey(isGroup ? 'group' : 'private', convId);
      const c = state.convs[key] || upsertConv(isGroup ? 'group' : 'private', convId, isGroup ? ('群 ' + convId) : String(convId));
      pushSystemMsg(c, 'poke', uidName(from) + ' 戳了戳 ' + uidName(to));
    }
  }
}
function previewOf(m) {
  if (m.system) return (m.event && m.event.text) || '';
  const s = (m.segs || []).filter(x => x.type !== 'reply').map(x => {
    const d = x.data || {};
    if (x.type === 'text') return d.text || '';
    if (x.type === 'image') return '[图片]';
    if (x.type === 'mface') return d.summary || '[动画表情]';
    if (x.type === 'face') return FACE_MAP[Number(d.id)] || '[表情]';
    if (x.type === 'record') return '[语音]';
    if (x.type === 'video') return '[视频]';
    return '';
  }).join('');
  return s.slice(0, 60);
}

/* ---------------- 置顶 / 免打扰 ---------------- */
function loadLocalSets() {
  try { state.pins = new Set(JSON.parse(localStorage.getItem('qqweb_pins') || '[]')); } catch {}
  try { state.muted = new Set(JSON.parse(localStorage.getItem('qqweb_muted') || '[]')); } catch {}
}
function saveSets() {
  try { localStorage.setItem('qqweb_pins', JSON.stringify([...state.pins])); } catch {}
  try { localStorage.setItem('qqweb_muted', JSON.stringify([...state.muted])); } catch {}
  try {
    fetch('/api/sets', { method: 'POST', headers: { 'Content-Type': 'application/json', 'X-QQWeb': '1' }, body: JSON.stringify({ pins: [...state.pins], muted: [...state.muted] }) }).catch(() => {});
  } catch {}
}
function togglePin(key) {
  if (state.pins.has(key)) state.pins.delete(key); else state.pins.add(key);
  saveSets(); renderList(); toast(state.pins.has(key) ? '已置顶' : '已取消置顶');
  if (state.convSettingsFor === key) openConvSettings(state.convs[key], true);
}
function toggleMute(key) {
  if (state.muted.has(key)) state.muted.delete(key); else state.muted.add(key);
  saveSets(); toast(state.muted.has(key) ? '已开启免打扰' : '已关闭免打扰');
  if (state.convSettingsFor === key) openConvSettings(state.convs[key], true);
}

/* ---------------- 会话右键菜单 ---------------- */
function convMenu(x, y, c) {
  document.querySelectorAll('.msg-menu').forEach(n => n.remove());
  const menu = el('div', 'msg-menu');
  const mk = (label, fn) => { const b = el('button', null, label); b.onclick = () => { fn(); menu.remove(); }; menu.appendChild(b); };
  mk(state.pins.has(c.key) ? '取消置顶' : '置顶会话', () => togglePin(c.key));
  mk(state.muted.has(c.key) ? '取消免打扰' : '消息免打扰', () => toggleMute(c.key));
  mk('标记已读', () => { c.unread = 0; renderList(); });
  mk('会话设置', () => openConvSettings(c));
  mk('清空本地消息', async () => { c.messages = []; c.preview = ''; await cache.put(c); if (state.active === c.key) renderMessages(); renderList(); toast('已清空本地记录'); });
  document.body.appendChild(menu);
  const r = menu.getBoundingClientRect();
  menu.style.left = Math.min(x, innerWidth - r.width - 8) + 'px';
  menu.style.top = Math.min(y, innerHeight - r.height - 8) + 'px';
  setTimeout(() => document.addEventListener('click', () => menu.remove(), { once: true }), 0);
}

/* ---------------- 会话设置（不是总设置） ---------------- */
function openConvSettings(c, keep) {
  if (!c) { c = state.convs[state.convSettingsFor]; }
  if (!c) return;
  state.convSettingsFor = c.key;
  const body = $('#conv-drawer-body');
  $('#conv-drawer-title').textContent = c.type === 'group' ? '群设置' : '聊天设置';
  body.innerHTML = '';
  const row = (k, v) => { const n = el('div', 'conv-meta-row'); n.appendChild(el('span', null, k)); n.appendChild(el('b', null, v)); body.appendChild(n); };

  if (c.type === 'group') { row('群名称', escapeHtml(c.name)); row('群号', c.id); row('成员数', (state.members.length || c.memberCount || '-') + ' 人'); }
  else { row('昵称', escapeHtml(c.name)); row('QQ 号', c.id); }

  // 我的群名片
  if (c.type === 'group' && state.me) {
    const mine = state.memberMap[String(state.me.user_id)];
    const group = el('div', 'set-group');
    group.appendChild(el('div', 'set-label', '我在本群的昵称'));
    const inp = el('input', 'set-input');
    inp.value = (mine && mine.card) || '';
    inp.placeholder = state.me.nickname;
    group.appendChild(inp);
    const btn = el('button', 'ghost-btn', '保存昵称');
    btn.style.marginTop = '8px';
    btn.onclick = async () => { await api('set_group_card', { group_id: Number(c.id), user_id: state.me.user_id, card: inp.value }); toast('已提交，稍后生效'); };
    group.appendChild(btn);
    body.appendChild(group);
  }

  const g2 = el('div', 'set-group');
  g2.appendChild(el('div', 'set-label', '消息与显示'));
  const mkRow = (label, on, fn) => {
    const l = el('label', 'set-row');
    l.appendChild(el('span', null, label));
    const cb = document.createElement('input'); cb.type = 'checkbox'; cb.checked = on;
    cb.addEventListener('change', fn);
    l.appendChild(cb); g2.appendChild(l);
  };
  mkRow('置顶会话', state.pins.has(c.key), () => togglePin(c.key));
  mkRow('消息免打扰', state.muted.has(c.key), () => toggleMute(c.key));
  body.appendChild(g2);

  const g3 = el('div', 'set-group');
  const clr = el('button', 'ghost-btn', '清空该会话本地记录');
  clr.onclick = async () => { c.messages = []; c.preview = ''; await cache.put(c); if (state.active === c.key) renderMessages(); renderList(); toast('已清空'); };
  g3.appendChild(clr); body.appendChild(g3);

  $('#conv-drawer').hidden = false;
  $('#scrim').hidden = false;
}
function closeConvSettings() { $('#conv-drawer').hidden = true; $('#scrim').hidden = true; state.convSettingsFor = null; }

/* ---------------- 成员 / 头像菜单 ---------------- */
function myRole() {
  const uid = state.me && String(state.me.user_id);
  const mm = uid && state.memberMap[uid];
  return (mm && mm.role) || '';
}
function avatarMenu(x, y, uid, conv) {
  document.querySelectorAll('.msg-menu').forEach(n => n.remove());
  const menu = el('div', 'msg-menu');
  const mk = (label, fn) => { const b = el('button', null, label); b.onclick = () => { fn(); menu.remove(); }; menu.appendChild(b); };
  const isGroup = conv && conv.type === 'group';

  mk('@ ' + displayName(uid, uid), () => atUser(uid));
  mk('戳一戳', () => doPoke(uid, isGroup ? conv : null));
  if (isGroup && myRole()) {
    mk('查看资料', () => { toast('资料卡见右侧面板'); });
    if (myRole() === 'owner' || myRole() === 'admin') mk('禁言 10 分钟', () => groupBan(conv, uid, 600));
    if (myRole() === 'owner' || myRole() === 'admin') mk('解除禁言', () => groupBan(conv, uid, 0));
    if (myRole() === 'owner') {
      mk('设为管理员', () => groupAdmin(conv, uid, true));
      mk('取消管理员', () => groupAdmin(conv, uid, false));
      mk('移出本群', () => groupKick(conv, uid));
    }
  }
  document.body.appendChild(menu);
  const r = menu.getBoundingClientRect();
  menu.style.left = Math.min(x, innerWidth - r.width - 8) + 'px';
  menu.style.top = Math.min(y, innerHeight - r.height - 8) + 'px';
  setTimeout(() => document.addEventListener('click', () => menu.remove(), { once: true }), 0);
}
function atUser(uid) {
  const name = displayName(uid, uid);
  if (!state.atTargets.some(t => String(t.uid) === String(uid))) state.atTargets.push({ uid, name });
  $('#input').value = '@' + name + ' ' + $('#input').value;
  $('#input').focus(); autoGrow();
  toast('已加入 @' + name);
}
async function doPoke(uid, conv) {
  if (conv && conv.type === 'group') await api('group_poke', { group_id: Number(conv.id), user_id: Number(uid) });
  else await api('friend_poke', { user_id: Number(uid), target_id: Number(uid) });
  toast('已戳一戳');
  const key = conv && conv.type === 'group' ? convKey('group', conv.id) : convKey('private', uid);
  const c = state.convs[key] || upsertConv(conv && conv.type === 'group' ? 'group' : 'private', conv ? conv.id : uid, conv ? conv.name : String(uid));
  pushSystemMsg(c, 'poke', ((state.me && state.me.nickname) || '我') + ' 戳了戳 ' + uidName(uid));
}
async function groupBan(conv, uid, dur) {
  await api('set_group_ban', { group_id: Number(conv.id), user_id: Number(uid), duration: dur });
  toast(dur ? '已禁言' : '已解除禁言');
}
async function groupAdmin(conv, uid, on) {
  await api('set_group_admin', { group_id: Number(conv.id), user_id: Number(uid), enable: !!on });
  toast(on ? '已设为管理员' : '已取消管理员');
}
async function groupKick(conv, uid) {
  if (!confirm('确定把 ' + uid + ' 移出本群？')) return;
  await api('set_group_kick', { group_id: Number(conv.id), user_id: Number(uid) });
  toast('已移出');
}

/* ---------------- 收藏表情菜单 ---------------- */
function faceMenu(x, y, it, refresh) {
  document.querySelectorAll('.msg-menu').forEach(n => n.remove());
  const menu = el('div', 'msg-menu');
  const mk = (label, fn) => { const b = el('button', null, label); b.onclick = () => { fn(); menu.remove(); }; menu.appendChild(b); };
  mk('移到最前', async () => { await api('move_custom_face_to_front', { emoji_id: it.emoji_id }); state.customFaces = null; refresh(); toast('已移到最前'); });
  mk('删除', async () => { if (!confirm('从收藏中删除这个表情？')) return; await api('delete_custom_face', { emoji_id: it.emoji_id }); state.customFaces = null; refresh(); toast('已删除'); });
  document.body.appendChild(menu);
  const r = menu.getBoundingClientRect();
  menu.style.left = Math.min(x, innerWidth - r.width - 8) + 'px';
  menu.style.top = Math.min(y, innerHeight - r.height - 8) + 'px';
  setTimeout(() => document.addEventListener('click', () => menu.remove(), { once: true }), 0);
}

/* ---------------- 启动 ---------------- */
function applyBootstrap(b) {
  if (!b || !b.health) return false;
  const health = b.health;
  const av = document.getElementById('about-version'); if (av) av.textContent = health.version || '-';
  const au = document.getElementById('about-uin'); if (au) au.textContent = health.login ? (health.login.nickname + ' (' + health.login.user_id + ')') : (health.uin || '-');
  const ab = document.getElementById('about-bridge'); if (ab) ab.textContent = health.bridgeUp ? '在线' : (health.error ? '离线' : '未知');
  if (health.login && health.login.user_id) {
    state.me = health.login;
    const me = $('#me-avatar');
    if (me && !me.dataset.setted) { me.dataset.setted = '1'; me.innerHTML = ''; me.appendChild(avatarNode('user', state.me.user_id, state.me.nickname)); }
    setDot(health.bridgeUp ? 'on' : 'err');
  }
  if (Array.isArray(b.groups)) state.groups = b.groups;
  if (Array.isArray(b.friends)) state.friends = b.friends;
  for (const x of state.groups) upsertConv('group', x.group_id, x.group_name, { memberCount: x.member_count });
  for (const x of state.friends) upsertConv('private', x.user_id, x.remark || x.nickname);
  renderList();
  const m = health.managed;
  return !!(health.bridgeUp && (!m || !m.enabled || (m.injected && m.loggedIn)));
}
async function fetchBootstrap() {
  const r = await fetch('/api/bootstrap', { credentials: 'same-origin' });
  if (r.status === 401) { location.href = '/pair'; return null; }
  if (!r.ok) throw new Error('bootstrap http ' + r.status);
  return r.json();
}
function isMobileBoot() {
  try { return innerWidth <= 720 || /Android|iPhone|iPad|Mobile/i.test(navigator.userAgent || ''); } catch (e) { return false; }
}
function setHostWait(on, text) {
  const w = document.getElementById('host-wait');
  if (!w) return;
  w.hidden = !on;
  if (on && text) w.textContent = text;
}
function hostWaitMessage(h) {
  const m = h && h.managed;
  if (m && m.enabled) {
    if (!m.qqFound) return '电脑端正在启动 QQ 与协议端…';
    if (!m.injected) return '电脑端已找到 QQ，正在注入…';
    if (!m.loggedIn) return '电脑端 QQ 等待登录…';
  }
  return '正在等待电脑端 QQ 就绪…';
}
function enterReadyUI() {
  if (serverReady) return;
  serverReady = true;
  setHostWait(false);
  connectWS();
  if (innerWidth >= 1080) $('#app').dataset.members = 'on';
  let last = null;
  try { last = localStorage.getItem('qqweb_last'); } catch {}
  if (last && state.convs[last]) openConv(last);
  else if (state.groups[0] && innerWidth > 720) openConv(convKey('group', state.groups[0].group_id));
}
function startBackgroundBoot(firstDelay) {
  let delay = 3000;
  async function tick() {
    try {
      const nb = await fetchBootstrap();
      if (nb === null) return; // 401 已跳转配对页
      if (applyBootstrap(nb)) { enterReadyUI(); return; }
      setHostWait(true, hostWaitMessage(nb.health));
    } catch (e) {
      setHostWait(true, '与电脑端的连接较慢，自动重试中…');
    }
    setTimeout(tick, delay);
    delay = Math.min(15000, Math.round(delay * 1.5));
  }
  setTimeout(tick, firstDelay || 0);
}
async function boot() {
  loadOpts();
  loadLocalSets();
  await cache.open().catch(() => {});
  const cached = await cache.all().catch(() => []);
  for (const rec of cached) {
    let c = state.convs[rec.key];
    if (!c && rec.type && rec.id) c = upsertConv(rec.type, rec.id, rec.name || String(rec.id));
    if (c) {
      if (!c.messages.length) c.messages = mergeMsgs([], (rec.msgs || []).map(normalize).filter(Boolean)).filter(m => m.uid || (m.segs && m.segs.length));
      c.preview = rec.preview || c.preview;
      c.time = rec.time || c.time;
    }
  }
  renderList();

  const mobile = isMobileBoot();
  let ready = false;
  // 手机端与桌面端都保留全屏加载遮罩，刷新后能明确看到正在连接；网络抖动自动重试，
  // 只有 401 才回配对页，避免以前一次请求失败就永久卡在遮罩。
  const bootSub = document.getElementById('boot-sub');
  if (bootSub) bootSub.textContent = '正在连接电脑端 QQ…';
  let tries = 0;
  while (tries < 80) {
    tries++;
    let b = null, netErr = false;
    try { b = await fetchBootstrap(); } catch (e) { netErr = true; }
    if (b === null) {
      if (!netErr) return; // 401 → fetchBootstrap 已跳转 /pair
      if (bootSub) bootSub.textContent = '连接波动，正在自动重试…';
      await new Promise(r => setTimeout(r, 1500));
      continue;
    }
    ready = applyBootstrap(b);
    if (ready) break;
    if (bootSub) bootSub.textContent = hostWaitMessage(b.health) + '（首次冷启动约需 10-30 秒）';
    await new Promise(r => setTimeout(r, 1500));
  }
  booting = false;
  const bl = document.getElementById('boot-loading');
  if (bl) bl.classList.add('hidden');

  // 集合（置顶/免打扰）同步：不阻塞界面
  fetch('/api/sets', { credentials: 'same-origin' }).then(r => (r.ok ? r.json() : null)).then(s => {
    if (!s) return;
    if ((s.pins && s.pins.length) || (s.muted && s.muted.length)) {
      if (s.pins && s.pins.length) state.pins = new Set(s.pins);
      if (s.muted && s.muted.length) state.muted = new Set(s.muted);
      try { localStorage.setItem('qqweb_pins', JSON.stringify([...state.pins])); localStorage.setItem('qqweb_muted', JSON.stringify([...state.muted])); } catch {}
      renderList();
    } else if (state.pins.size || state.muted.size) {
      fetch('/api/sets', { method: 'POST', headers: { 'Content-Type': 'application/json', 'X-QQWeb': '1' }, body: JSON.stringify({ pins: [...state.pins], muted: [...state.muted] }) }).catch(() => {});
    }
  }).catch(() => {});

  if (ready) {
    enterReadyUI();
  } else {
    // 超过等待仍未就绪时转入后台低频重试，期间不弹「协议端不可达」toast
    serverReady = false;
    setHostWait(true, mobile ? '正在连接电脑端 QQ…' : '电脑端尚未就绪，后台重试中…');
    startBackgroundBoot(0);
  }
}

/* ---------------- 设置面板 ---------------- */
function openSettings() {
  $('#settings-drawer').hidden = false;
  $('#scrim').hidden = false;
  $('#btn-settings').classList.add('active');
  if (typeof renderSecurity === 'function') renderSecurity();
}
function closeSettings() {
  $('#settings-drawer').hidden = true;
  $('#scrim').hidden = true;
  $('#btn-settings').classList.remove('active');
}

/* ---------------- 事件 ---------------- */
{
  const bc = document.getElementById('boot-console');
  if (bc) bc.onclick = () => { location.href = '/console'; };
  const hw = document.getElementById('host-wait');
  if (hw) hw.onclick = () => { location.href = '/console'; };
}
$('#send').addEventListener('click', send);
$('#input').addEventListener('input', autoGrow);
$('#input').addEventListener('keydown', (e) => {
  if (e.key === 'Escape' && state.replyTo) { clearReply(); return; }
  if (e.key === 'Enter' && !e.shiftKey && !e.isComposing) { e.preventDefault(); send(); }
});
$('#input').addEventListener('paste', async (e) => {
  const items = [...(e.clipboardData?.items || [])];
  const img = items.find(i => i.type.startsWith('image/'));
  if (img) { e.preventDefault(); await sendImageFile(img.getAsFile()); }
});
async function inputPaste() {
  try {
    const cb = navigator.clipboard;
    if (!cb) { toast('当前环境不支持剪贴板'); return; }
    if (cb.read) {
      let items = [];
      try { items = await cb.read(); } catch (e) {}
      for (const it of items) {
        const imgType = (it.types || []).find(x => x.startsWith('image/'));
        if (imgType) {
          const blob = await it.getType(imgType);
          await sendImageFile(new File([blob], 'paste.png', { type: imgType }));
          return;
        }
      }
    }
    const txt = await cb.readText();
    if (txt) { insertAtCursor(txt); return; }
    toast('剪贴板为空');
  } catch (e) { toast('粘贴失败：' + (e && e.message || e)); }
}
$('#input').addEventListener('contextmenu', (e) => {
  e.preventDefault(); e.stopPropagation();
  document.querySelectorAll('.msg-menu').forEach(n => n.remove());
  const menu = el('div', 'msg-menu');
  const p = el('button', null, '粘贴');
  p.onclick = () => { menu.remove(); inputPaste(); };
  menu.appendChild(p);
  document.body.appendChild(menu);
  const r = menu.getBoundingClientRect();
  menu.style.left = Math.min(e.clientX, innerWidth - r.width - 8) + 'px';
  menu.style.top = Math.min(e.clientY, innerHeight - r.height - 8) + 'px';
  setTimeout(() => document.addEventListener('click', () => menu.remove(), { once: true }), 0);
});
$('#btn-refresh').addEventListener('click', () => location.reload());
$('#btn-back').addEventListener('click', () => { document.body.dataset.view = 'list'; $('#app').dataset.members = 'off'; });
$('#btn-members').addEventListener('click', () => { const a = $('#app'); a.dataset.members = a.dataset.members === 'on' ? 'off' : 'on'; });
$('#btn-member-close').addEventListener('click', () => { $('#app').dataset.members = 'off'; });
$('#search').addEventListener('input', renderList);
$('#btn-emoji').addEventListener('click', toggleEmoji);
$('#btn-image').addEventListener('click', () => $('#img-input').click());
$('#img-input').addEventListener('change', async (e) => { const f = e.target.files[0]; e.target.value = ''; await sendImageFile(f); });
$('#btn-console').addEventListener('click', () => { location.href = '/console'; });
$('#open-console').addEventListener('click', () => { location.href = '/console'; });
$('#btn-settings').addEventListener('click', openSettings);
$('#btn-settings-m').addEventListener('click', openSettings);
$('#settings-close-b').addEventListener('click', closeSettings);

function switchTab(tab) {
  state.tab = tab;
  $('#tab-messages').classList.toggle('active', tab === 'message');
  $('#tab-contacts').classList.toggle('active', tab === 'contacts');
  $('#btn-settings').classList.remove('active');
  [...document.querySelectorAll('#mobile-tabs button')].forEach(b => b.classList.toggle('on', b.dataset.tab === tab));
  if (innerWidth <= 720) document.body.dataset.view = 'list';
  renderList();
}
$('#me-avatar').addEventListener('click', openSettings);
$('#tab-messages').addEventListener('click', () => switchTab('message'));
$('#tab-contacts').addEventListener('click', () => switchTab('contacts'));
$('#mobile-tabs').addEventListener('click', (e) => {
  const b = e.target.closest('button[data-tab]');
  if (b) switchTab(b.dataset.tab === 'contact' ? 'contacts' : 'message');
});
$('#opt-stealth').addEventListener('change', (e) => { state.opts.stealth = e.target.checked; saveOpts(); toast(e.target.checked ? '隐身模式已开启：只在本页显示' : '隐身模式已关闭'); });
$('#settings-close').addEventListener('click', closeSettings);
$('#reply-cancel').addEventListener('click', clearReply);
$('#btn-conv-settings').addEventListener('click', () => {
  const c = state.convs[state.active];
  if (c) openConvSettings(c);
});
$('#conv-drawer-close').addEventListener('click', closeConvSettings);
$('#conv-drawer-close-b').addEventListener('click', closeConvSettings);
$('#scrim').addEventListener('click', () => { closeSettings(); closeConvSettings(); });
$('#theme-seg').addEventListener('click', (e) => {
  const b = e.target.closest('button[data-theme]'); if (!b) return;
  state.opts.theme = b.dataset.theme; saveOpts(); applyTheme();
  [...document.querySelectorAll('#theme-seg button')].forEach(x => x.classList.toggle('on', x === b));
});
$('#opt-time').addEventListener('change', (e) => { state.opts.time = e.target.checked; saveOpts(); renderMessages(); });
$('#opt-avatar').addEventListener('change', (e) => { state.opts.avatar = e.target.checked; saveOpts(); renderList(); renderMessages(); renderMembers(); });
$('#opt-mface').addEventListener('change', (e) => { state.opts.mface = e.target.checked; saveOpts(); renderMessages(); });
$('#clear-cache').addEventListener('click', async () => {
  await cache.clear();
  toast('本地缓存已清空');
});

function autoGrow() {
  const i = $('#input');
  i.style.height = 'auto';
  i.style.height = Math.min(132, i.scrollHeight) + 'px';
}

document.addEventListener('click', (e) => {
  const panel = $('#emoji-panel');
  if (!panel) return;
  if (!document.contains(e.target)) return;          // 目标已在重建中被移除，不算“点外部”
  if (panel.contains(e.target)) return;
  if (e.target.id === 'btn-emoji') return;
  panel.remove();
});
matchMedia('(prefers-color-scheme: dark)').addEventListener('change', () => { if (state.opts.theme === 'auto') applyTheme(); });

/* 首次打开：询问是否安装本地根证书（仅本机） */
(async function caAskCheck() {
  try {
    const hn = location.hostname;
    if (hn !== '127.0.0.1' && hn !== 'localhost') return;
    const j = await fetch('/api/security/ca', { credentials: 'same-origin' }).then(r => r.json());
    if (!j || j.installed || j.promptDone) return;
    const box = document.getElementById('ca-ask');
    if (!box) return;
    box.hidden = false;
    document.getElementById('ca-yes').onclick = async () => {
      try {
        const r = await fetch('/api/security/ca/install', { method: 'POST', headers: { 'X-QQWeb': '1' }, body: '{}' });
        const ok = await r.json();
        if (!r.ok || !ok.installed) { document.getElementById('ca-err').textContent = (ok && ok.message) || '安装失败'; return; }
        box.hidden = true;
        location.reload();
      } catch (e) { document.getElementById('ca-err').textContent = e.message; }
    };
    document.getElementById('ca-no').onclick = async () => {
      box.hidden = true;
      await fetch('/api/security/ca/dismiss', { method: 'POST', headers: { 'X-QQWeb': '1' }, body: '{}' });
    };
  } catch {}
})();
if (typeof bindSecurity === 'function') bindSecurity();

boot();