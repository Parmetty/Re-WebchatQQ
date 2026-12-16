/* 配对页逻辑（同源外链，满足 CSP script-src 'self'） */
const $ = (s) => document.querySelector(s);
let pollTimer = null;
let FP = '';

/* 稳定机器指纹：不含 UA / 设备名，同一台手机换浏览器或 WebView 也尽量一致 */
async function getFingerprint() {
  try {
    let saved = localStorage.getItem('qqweb_fp');
    if (saved) return saved;
    const parts = [];
    parts.push((screen.width || 0) + 'x' + (screen.height || 0) + 'x' + (window.devicePixelRatio || 1));
    parts.push(navigator.hardwareConcurrency || 0);
    parts.push(navigator.deviceMemory || 0);
    parts.push(navigator.platform || '');
    parts.push(navigator.language || '');
    try { parts.push(Intl.DateTimeFormat().resolvedOptions().timeZone || ''); } catch (e) {}
    try {
      const c = document.createElement('canvas'); c.width = 200; c.height = 40;
      const ctx = c.getContext('2d');
      ctx.textBaseline = 'top'; ctx.font = '14px Arial';
      ctx.fillStyle = '#f60'; ctx.fillRect(0, 0, 100, 20);
      ctx.fillStyle = '#069'; ctx.fillText('QQWeb-FP-2026', 2, 15);
      parts.push(c.toDataURL());
    } catch (e) {}
    const raw = parts.join('|');
    if (window.crypto && crypto.subtle) {
      const buf = await crypto.subtle.digest('SHA-256', new TextEncoder().encode(raw));
      saved = Array.from(new Uint8Array(buf)).map(function (b) { return b.toString(16).padStart(2, '0'); }).join('').slice(0, 32);
    } else {
      let h = 5381;
      for (const ch of raw) h = ((h << 5) + h + ch.codePointAt(0)) >>> 0;
      saved = h.toString(16).padStart(8, '0');
    }
    try { localStorage.setItem('qqweb_fp', saved); } catch (e) {}
    return saved;
  } catch (e) { return ''; }
}

function saveToken(j) {
  if (j && j.deviceToken) { try { localStorage.setItem('qqweb_devtok', j.deviceToken); } catch (e) {} }
}

(async function init() {
  FP = await getFingerprint();
  try {
    const n = localStorage.getItem('qqweb_devname');
    if (n && $('#name') && !$('#name').value) $('#name').value = n;
  } catch (e) {}
  // 自动恢复：先试 deviceToken，再试机器指纹（已批准过的设备直接放行，不再走主机批准）
  let dt = '';
  try { dt = localStorage.getItem('qqweb_devtok') || ''; } catch (e) {}
  if (dt || FP) {
    try {
      const r = await fetch('/api/auth/resume', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ deviceToken: dt, fp: FP }) });
      if (r.ok) { location.href = '/'; return; }
      if (r.status === 401 && dt) { try { localStorage.removeItem('qqweb_devtok'); } catch (e) {} }
    } catch (e) {}
  }
})();

$('#submit').addEventListener('click', async () => {
  const code = $('#code').value.trim();
  const token = $('#token').value.trim();
  const name = $('#name').value.trim() || (navigator.userAgent.includes('Android') ? 'Android 浏览器' : '浏览器');
  $('#err').textContent = '';
  if (!code && !token) { $('#err').textContent = '配对码和访问令牌任填一个'; return; }
  if (code && !/^\d{6}$/.test(code)) { $('#err').textContent = '配对码是 6 位数字'; return; }
  if (token && token.length < 8) { $('#err').textContent = '访问令牌不正确'; return; }
  try { localStorage.setItem('qqweb_devname', name); } catch (e) {}
  $('#submit').disabled = true;
  try {
    const r = await fetch('/pair', {
      method: 'POST', headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ code, token, name, fp: FP }),
    });
    const j = await r.json();
    if (!r.ok) { $('#err').textContent = j.message || '配对失败'; $('#submit').disabled = false; return; }
    if (j.status === 'approved') { saveToken(j); location.href = '/'; return; }
    $('#form').hidden = true; $('#waiting').hidden = false;
    poll(j.rid);
  } catch (e) { $('#err').textContent = '网络错误：' + e.message; $('#submit').disabled = false; }
});

function poll(rid) {
  clearInterval(pollTimer);
  pollTimer = setInterval(async () => {
    try {
      const r = await fetch('/pair/status?rid=' + encodeURIComponent(rid));
      const j = await r.json();
      if (j.status === 'approved') { clearInterval(pollTimer); saveToken(j); location.href = '/'; }
      if (j.status === 'rejected') { clearInterval(pollTimer); $('#waiting').hidden = true; $('#form').hidden = false; $('#submit').disabled = false; $('#err').textContent = '主机拒绝了这次配对'; }
    } catch (e) {}
  }, 1500);
}
