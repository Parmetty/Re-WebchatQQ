/* ---------------- 安全面板 ---------------- */
async function secFetch(url, opts) {
  opts = opts || {};
  const h = Object.assign({ 'X-QQWeb': '1' }, opts.body ? { 'Content-Type': 'application/json' } : {});
  const r = await fetch(url, Object.assign({ credentials: 'same-origin', headers: h }, opts));
  if (r.status === 401) { location.href = '/pair'; throw new Error('unauthorized'); }
  const j = await r.json().catch(() => ({}));
  if (!r.ok) throw new Error(j.message || ('HTTP ' + r.status));
  return j;
}

const __notifiedPending = new Set();
async function renderSecurity() {
  let j;
  try { j = await secFetch('/api/security'); } catch (e) { return; }
  const codeEl = document.getElementById('sec-code');
  if (codeEl) {
    if (j.pairCode) {
      const mm = Math.floor(j.pairTtl / 60), ss = j.pairTtl % 60;
      codeEl.textContent = j.pairCode + '（剩余 ' + (mm > 0 ? mm + ' 分 ' : '') + ss + ' 秒）';
    } else codeEl.textContent = '已过期';
  }
  const fpEl = document.getElementById('sec-fp');
  if (fpEl) fpEl.textContent = j.certFp || '-';

  try {
    const ca = await secFetch('/api/security/ca');
    const st = document.getElementById('sec-ca-state');
    const btn = document.getElementById('sec-ca-btn');
    if (st) st.textContent = ca.installed ? '已信任' : '未信任';
    if (btn) {
      btn.textContent = ca.installed ? '移除根证书' : '安装根证书';
      btn.onclick = async function () {
        try {
          if (ca.installed) { await secFetch('/api/security/ca/remove', { method: 'POST', body: '{}' }); toast('已移除根证书'); }
          else { await secFetch('/api/security/ca/install', { method: 'POST', body: '{}' }); toast('已安装根证书'); }
          renderSecurity();
        } catch (e) { toast('失败：' + e.message); }
      };
    }
  } catch (e) {}
  const mg = document.getElementById('sec-managed');
  if (mg) {
    mg.innerHTML = '';
    const m = j.managed;
    if (!m) { mg.appendChild(el('div', 'set-hint', '未启用托管模式（未发现 runtime/snowluma）')); }
    else {
      const row = (k, v) => { const n = el('div', 'conv-meta-row'); n.appendChild(el('span', null, k)); n.appendChild(el('b', null, v)); mg.appendChild(n); };
      row('QQ 客户端', m.qqFound ? ('已找到 pid ' + m.qqPid) : '未找到');
      row('注入状态', m.injected ? '已注入' : '未注入');
      row('登录状态', m.loggedIn ? '已登录' : (m.qqFound ? '等待登录' : '-'));
      row('账号', m.uin ? (m.nickname + ' (' + m.uin + ')') : '-');
      row('SnowLuma', m.adopted ? '复用已有进程' : ('由 QQWeb 拉起（重启 ' + m.restarts + ' 次）'));
      if (m.lastError) mg.appendChild(el('div', 'set-hint', '错误: ' + m.lastError));
    }
  }

  const pend = document.getElementById('sec-pending');
  if (pend) {
    pend.innerHTML = '';
    if (!j.pending || !j.pending.length) pend.appendChild(el('div', 'set-hint', '暂无待确认设备'));
    (j.pending || []).forEach(function (p) {
      if (p.id && !__notifiedPending.has(p.id)) {
        __notifiedPending.add(p.id);
        if (typeof toast === 'function') toast('新设备请求配对：' + p.name);
      }
      const row = el('div', 'set-row');
      row.appendChild(el('span', null, escapeHtml(p.name) + ' · ' + escapeHtml(p.ip)));
      const wrap = el('span');
      const ok = el('button', 'ghost-btn', '允许');
      ok.style.width = 'auto'; ok.style.padding = '4px 10px'; ok.style.marginRight = '6px';
      ok.onclick = function () { secFetch('/api/pair/approve', { method: 'POST', body: JSON.stringify({ id: p.id }) }).then(function () { toast('已允许'); renderSecurity(); }); };
      const no = el('button', 'ghost-btn', '拒绝');
      no.style.width = 'auto'; no.style.padding = '4px 10px';
      no.onclick = function () { secFetch('/api/pair/reject', { method: 'POST', body: JSON.stringify({ id: p.id }) }).then(renderSecurity); };
      wrap.appendChild(ok); wrap.appendChild(no); row.appendChild(wrap);
      pend.appendChild(row);
    });
  }

  const devs = document.getElementById('sec-devices');
  if (devs) {
    devs.innerHTML = '';
    (j.devices || []).forEach(function (d) {
      const row = el('div', 'set-row');
      const label = (d.name || '设备') + (d.local ? ' · 本机' : '') + ' · ' + (d.ip || '');
      row.appendChild(el('span', null, escapeHtml(label)));
      if (!d.local) {
        const b = el('button', 'ghost-btn', '吊销');
        b.style.width = 'auto'; b.style.padding = '4px 10px';
        b.onclick = function () { secFetch('/api/security/revoke-device', { method: 'POST', body: JSON.stringify({ id: d.id }) }).then(function () { toast('已吊销'); renderSecurity(); }); };
        row.appendChild(b);
      } else {
        row.appendChild(el('span', 'set-hint', '当前设备'));
      }
      devs.appendChild(row);
    });
  }

  const audit = document.getElementById('sec-audit');
  if (audit) {
    audit.innerHTML = '';
    (j.audit || []).slice(0, 12).forEach(function (a) {
      const t = new Date(a.t * 1000);
      const time = (t.getMonth() + 1) + '/' + t.getDate() + ' ' + String(t.getHours()).padStart(2, '0') + ':' + String(t.getMinutes()).padStart(2, '0');
      audit.appendChild(el('div', 'conv-meta-row', escapeHtml(time + ' · ' + a.e + (a.d ? ' · ' + a.d : ''))));
    });
  }
}

function bindSecurity() {
  const rot = document.getElementById('sec-rotate');
  if (rot) rot.addEventListener('click', async function () {
    const sel = document.getElementById('sec-ttl');
    const ttl = sel ? parseInt(sel.value, 10) : 600;
    const j = await secFetch('/api/security/paircode', { method: 'POST', body: JSON.stringify({ ttl: ttl }) });
    toast('新配对码：' + j.code + '，' + j.ttl + ' 秒有效');
    renderSecurity();
  });
  const lo = document.getElementById('sec-logout-all');
  if (lo) lo.addEventListener('click', async function () {
    if (!confirm('吊销除本机外的所有设备会话？')) return;
    await secFetch('/api/security/logout-all', { method: 'POST', body: '{}' });
    toast('已登出其他设备');
    renderSecurity();
  });
  const resetBtn = document.getElementById('sec-tok-reset');
  if (resetBtn) resetBtn.addEventListener('click', async function () {
    try {
      const j = await secFetch('/api/security/token/reset', { method: 'POST', body: '{}' });
      const show = document.getElementById('sec-tok-show');
      if (show) show.textContent = j.token + '（只显示这一次，请保存）';
      toast('已重置访问令牌');
    } catch (e) { toast('失败：' + e.message); }
  });
  const save = document.getElementById('sec-tok-save');
  if (save) save.addEventListener('click', async function () {
    const cur = document.getElementById('sec-tok-cur').value.trim();
    const next = document.getElementById('sec-tok-new').value.trim();
    if (next.length < 12) { toast('新令牌至少 12 位'); return; }
    try {
      await secFetch('/api/security/token', { method: 'POST', body: JSON.stringify({ current: cur, next: next }) });
      document.getElementById('sec-tok-cur').value = '';
      document.getElementById('sec-tok-new').value = '';
      toast('令牌已更新');
    } catch (e) { toast('失败：' + e.message); }
  });
}
/* 设置面板打开时自动刷新安全信息（待确认设备实时出现） */
setInterval(function () {
  try {
    const d = document.getElementById('settings-drawer');
    if (d && !d.hidden && typeof renderSecurity === 'function') renderSecurity();
  } catch (e) {}
}, 3000);
