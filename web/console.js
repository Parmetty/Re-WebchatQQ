/* QQWeb 本机小控制台 */
const $ = (s) => document.querySelector(s);

async function post(url, body) {
  const r = await fetch(url, { method: 'POST', credentials: 'same-origin', headers: { 'Content-Type': 'application/json', 'X-QQWeb': '1' }, body: JSON.stringify(body || {}) });
  const txt = await r.text();
  let j = {};
  try { j = JSON.parse(txt); } catch {}
  if (!r.ok) throw new Error(j.message || ('HTTP ' + r.status));
  return j;
}

function fmtDur(sec) {
  sec = Math.floor(sec || 0);
  const d = Math.floor(sec / 86400), h = Math.floor(sec % 86400 / 3600), m = Math.floor(sec % 3600 / 60), s = sec % 60;
  if (d) return d + ' 天 ' + h + ' 小时';
  if (h) return h + ' 小时 ' + m + ' 分';
  if (m) return m + ' 分 ' + s + ' 秒';
  return s + ' 秒';
}

let state = { ttl: 600, caInstalled: false };

async function refresh() {
  try {
    const [h, sec, ca] = await Promise.all([
      fetch('/healthz', { credentials: 'same-origin' }).then(r => r.json()),
      fetch('/api/security', { credentials: 'same-origin' }).then(r => r.json()),
      fetch('/api/security/ca', { credentials: 'same-origin' }).then(r => r.json()),
    ]);
    const m = h.managed || {};
    $('#ver').textContent = 'v' + (h.version || '-');
    const ready = !m.enabled || (h.bridgeUp && m.injected && m.loggedIn);
    const ld = document.getElementById('loading');
    if (ld && window.__skipLoading) ld.classList.add('hidden');
    else if (ld) {
      ld.classList.toggle('hidden', ready);
      if (!ready) {
        const sub = !m.enabled ? '托管未启用' : (!m.qqFound ? '未找到 QQ 客户端：请在下方「QQ 客户端」选择 QQ.exe 并启动' : (m.injected ? '已找到 QQ，等待登录完成…' : '已找到 QQ，正在注入…'));
        const se = document.getElementById('load-sub'); if (se) se.textContent = sub;
      }
    }
    $('#st-backend').textContent = h.backend || '-';
    $('#st-bridge').textContent = h.bridgeUp ? '在线' : '离线';
    $('#st-bridge').style.color = h.bridgeUp ? 'var(--ok)' : 'var(--warn)';
    $('#st-qq').textContent = m.qqFound ? ('已找到 pid ' + m.qqPid) : (m.enabled ? '未找到' : '托管未启用');
    $('#st-inject').textContent = m.injected ? '已注入' : '未注入';
    $('#st-inject').style.color = m.injected ? 'var(--ok)' : 'var(--dim)';
    $('#st-login').textContent = m.loggedIn ? '已登录' : '未登录';
    $('#st-login').style.color = m.loggedIn ? 'var(--ok)' : 'var(--dim)';
    $('#st-account').textContent = m.uin ? (m.nickname + ' (' + m.uin + ')') : '-';
    $('#st-snow').textContent = m.enabled ? (m.adopted ? '复用已有进程' : ('托管 · 重启 ' + m.restarts + ' 次')) : '未启用';
    $('#st-uptime').textContent = fmtDur(h.uptimeSec);
    $('#st-err').textContent = (m.lastError || h.error || '');

    $('#pair-code').textContent = sec.pairCode || '已过期';
    const t = sec.pairTtl || 0;
    $('#pair-ttl').textContent = sec.pairCode ? ('剩余 ' + Math.floor(t / 60) + ' 分 ' + (t % 60) + ' 秒 · 一次性') : '点右侧按钮生成';

    const pend = $('#pending');
    pend.innerHTML = '';
    if (!sec.pending || !sec.pending.length) pend.appendChild(el('div', 'hint', '无'));
    for (const p of (sec.pending || [])) {
      const row = el('div', 'item');
      row.appendChild(el('div', 'g', escapeHtml(p.name) + ' <span class="s">' + escapeHtml(p.ip || '') + '</span>'));
      const ok = el('button', 'btn', '允许');
      ok.onclick = async () => { await post('/api/pair/approve', { id: p.id }); refresh(); };
      const no = el('button', 'btn', '拒绝');
      no.onclick = async () => { await post('/api/pair/reject', { id: p.id }); refresh(); };
      row.appendChild(ok); row.appendChild(no); pend.appendChild(row);
    }

    const devs = $('#devices');
    devs.innerHTML = '';
    if (!sec.devices || !sec.devices.length) devs.appendChild(el('div', 'hint', '无'));
    for (const d of (sec.devices || [])) {
      const row = el('div', 'item');
      row.appendChild(el('div', 'g', escapeHtml(d.name || '设备') + ' <span class="s">' + escapeHtml(d.ip || '') + (d.local ? ' · 本机' : '') + '</span>'));
      if (!d.local) {
        const b = el('button', 'btn', '吊销');
        b.onclick = async () => { if (confirm('吊销设备 ' + (d.name || '') + '？')) { await post('/api/security/revoke-device', { id: d.id }); refresh(); } };
        row.appendChild(b);
      }
      devs.appendChild(row);
    }

    try {
      const s = await fetch('/api/console/settings', { credentials: 'same-origin' }).then(r => r.json());
      const box = document.getElementById('addrs');
      if (box) {
        box.innerHTML = '';
        (s.addresses || []).forEach(u => box.appendChild(el('div', 'item', '<span class="g">' + escapeHtml(u) + ' <span class="s">/pair 配对登录</span></span>')));
      }
      const ph = document.getElementById('port-https'), pp = document.getElementById('port-http');
      if (ph && document.activeElement !== ph) ph.value = s.httpsPort || '';
      if (pp && document.activeElement !== pp) pp.value = s.httpPort || '';
    } catch {}
    try {
      const q = await fetch('/api/console/qq', { credentials: 'same-origin' }).then(r => r.json());
      const qp = document.getElementById('qq-path'), qs = document.getElementById('qq-state');
      if (qp) qp.textContent = q.path || '未设置';
      if (qs) qs.textContent = q.path ? (q.exists ? (m.qqFound ? '运行中' : '未运行') : '文件不存在') : '未设置路径';
    } catch {}
    try {
      const t = await fetch('/api/console/tunnel', { credentials: 'same-origin' }).then(r => r.json());
      state.tunnel = t;
      const tb = document.getElementById('tunnel-toggle'), ts = document.getElementById('tunnel-state');
      const tu = document.getElementById('tunnel-url'), tq = document.getElementById('tunnel-qr');
      if (tb) tb.textContent = t.running ? '关闭远程访问' : '开启远程访问';
      if (ts) ts.textContent = t.running ? '已开启' : (t.error || '未开启');
      if (tu) tu.textContent = t.running ? (t.url + '/pair') : '';
      if (tq) { if (t.running && t.qr) { tq.src = t.qr; tq.style.display = 'block'; } else { tq.style.display = 'none'; } }
    } catch {}
    $('#ca-state').textContent = ca.installed ? '已信任' : '未信任';
    $('#ca-state').style.color = ca.installed ? 'var(--ok)' : 'var(--warn)';
    $('#ca-btn').textContent = ca.installed ? '移除' : '安装';
    state.caInstalled = ca.installed;
    $('#fp').textContent = '证书指纹 ' + (sec.certFp || '-');
  } catch (e) {
    $('#st-err').textContent = '刷新失败: ' + e.message;
  }
}

function el(tag, cls, html) { const n = document.createElement(tag); if (cls) n.className = cls; if (html != null) n.innerHTML = html; return n; }
function escapeHtml(s) { return String(s == null ? '' : s).replace(/[&<>"']/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c])); }

let currentLog = 'snowluma';
async function loadLog() {
  try {
    const r = await fetch('/api/console/log?which=' + currentLog + '&tail=300', { credentials: 'same-origin' });
    if (!r.ok) { $('#log').textContent = '（暂无日志）'; return; }
    const t = await r.text();
    const pre = $('#log');
    const atBottom = pre.scrollTop + pre.clientHeight >= pre.scrollHeight - 30;
    pre.textContent = t || '（空）';
    if (atBottom) pre.scrollTop = pre.scrollHeight;
  } catch {}
}

$('#rotate').onclick = async () => {
  try {
    const j = await post('/api/security/paircode', { ttl: parseInt($('#ttl').value, 10) });
    alert('新配对码：' + j.code + '（' + j.ttl + ' 秒有效）');
    refresh();
  } catch (e) { alert('失败：' + e.message); }
};
$('#logout-all').onclick = async () => {
  if (!confirm('登出除本机外的所有设备？')) return;
  try { await post('/api/security/logout-all', {}); refresh(); } catch (e) { alert('失败：' + e.message); }
};
$('#tok-reset').onclick = async () => {
  try { const j = await post('/api/security/token/reset', {}); $('#tok-show').textContent = j.token + '（只显示这一次）'; }
  catch (e) { $('#tok-show').textContent = '失败：' + e.message; }
};
$('#ca-btn').onclick = async () => {
  try {
    if (state.caInstalled) await post('/api/security/ca/remove', {});
    else await post('/api/security/ca/install', {});
    refresh();
  } catch (e) { alert('失败：' + e.message); }
};
$('#restart-bridge').onclick = async () => {
  if (!confirm('重启 SnowLuma 并重新注入 QQ？')) return;
  try { await post('/api/console/restart-bridge', {}); $('#managed-err').textContent = '已请求重启…'; setTimeout(refresh, 3000); }
  catch (e) { $('#managed-err').textContent = '失败：' + e.message; }
};
$('#open-sl').onclick = async () => {
  try { await post('/api/console/open-snowluma', {}); } catch (e) { alert('失败：' + e.message); }
};
$('#quit').onclick = async () => {
  if (!confirm('退出 QQWeb？托管的 SnowLuma 会一并结束，QQ 客户端不受影响。')) return;
  try { await post('/api/console/quit', {}); document.body.innerHTML = '<div style="padding:40px;color:#8b8d93">QQWeb 已退出，可关闭此页面。</div>'; } catch (e) { alert('失败：' + e.message); }
};
$('#open-main').onclick = () => location.href = '/';
const lp = document.getElementById('load-pick');
if (lp) lp.onclick = async () => {
  try {
    const j = await post('/api/console/qq/browse', {});
    if (j.status === 'ok' && j.path) { await post('/api/console/qq/path', { path: j.path }); refresh(); }
  } catch (e) { alert('失败：' + e.message); }
};
const ll = document.getElementById('load-launch');
if (ll) ll.onclick = async () => {
  try { await post('/api/console/qq/launch', {}); alert('已启动 QQ'); refresh(); } catch (e) { alert('失败：' + e.message); }
};
const ls = document.getElementById('load-skip');
if (ls) ls.onclick = () => { window.__skipLoading = true; const ld = document.getElementById('loading'); if (ld) ld.classList.add('hidden'); };
const tcs = document.getElementById('tok-custom-save');
if (tcs) tcs.onclick = async () => {
  const v = document.getElementById('tok-custom').value.trim();
  if (v.length < 8) { alert('访问令牌至少 8 位'); return; }
  try {
    const j = await post('/api/security/token/set', { token: v });
    if (j.status === 'ok') alert('已设置自定义访问令牌');
    else alert(j.message || '失败');
  } catch (e) { alert('失败：' + e.message); }
};
let tunnelBusy = false;
const tunnelToggle = document.getElementById('tunnel-toggle');
if (tunnelToggle) tunnelToggle.onclick = async () => {
  if (tunnelBusy) return; tunnelBusy = true;
  try {
    if (state.tunnel && state.tunnel.running) {
      await post('/api/console/tunnel/stop', {});
    } else {
      tunnelToggle.textContent = '启动中…';
      const j = await post('/api/console/tunnel/start', {});
      if (j.status === 'failed') alert('启动失败：' + (j.message || ''));
    }
    refresh();
  } catch (e) { alert('失败：' + e.message); }
  tunnelBusy = false;
};
const qqPick = document.getElementById('qq-pick');
if (qqPick) qqPick.onclick = async () => {
  try {
    const j = await post('/api/console/qq/browse', {});
    if (j.status === 'ok' && j.path) { await post('/api/console/qq/path', { path: j.path }); refresh(); }
  } catch (e) { alert('失败：' + e.message); }
};
const qqLaunch = document.getElementById('qq-launch');
if (qqLaunch) qqLaunch.onclick = async () => {
  try { await post('/api/console/qq/launch', {}); alert('已启动 QQ'); refresh(); } catch (e) { alert('失败：' + e.message); }
};
const portSave = document.getElementById('port-save');
if (portSave) portSave.onclick = async () => {
  try {
    const httpsPort = parseInt(document.getElementById('port-https').value, 10);
    const httpPort = parseInt(document.getElementById('port-http').value, 10);
    await post('/api/console/ports', { httpsPort, httpPort });
    alert('端口已保存，重启 QQWeb 后生效');
  } catch (e) { alert('失败：' + e.message); }
};

document.querySelectorAll('.tab[data-log]').forEach(b => b.addEventListener('click', () => {
  document.querySelectorAll('.tab[data-log]').forEach(x => x.classList.remove('on'));
  b.classList.add('on'); currentLog = b.dataset.log; loadLog();
}));
$('#log-refresh').onclick = loadLog;

/* 白天/夜间（只作用于本控制台页面，存本地） */
(function initTheme() {
  const saved = localStorage.getItem('qqweb_console_theme') || 'dark';
  document.documentElement.dataset.theme = saved;
  const btn = document.getElementById('theme-btn');
  function sync() {
    if (btn) btn.textContent = document.documentElement.dataset.theme === 'light' ? '🌙 夜间' : '☀ 白天';
  }
  sync();
  if (btn) btn.onclick = () => {
    const next = document.documentElement.dataset.theme === 'light' ? 'dark' : 'light';
    document.documentElement.dataset.theme = next;
    localStorage.setItem('qqweb_console_theme', next);
    sync();
  };
})();

refresh(); loadLog();
setInterval(() => { refresh(); loadLog(); }, 3000);