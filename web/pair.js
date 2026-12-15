/* 配对页逻辑（同源外链，满足 CSP script-src 'self'） */
const $ = (s) => document.querySelector(s);
let pollTimer = null;

/* 设备已批准过：localStorage 里存了 deviceToken，会话过期/换网络也能自动恢复，无需主机再次确认 */
(async function tryResume() {
  let t = '';
  try { t = localStorage.getItem('qqweb_devtok') || ''; } catch {}
  if (!t) return;
  try {
    const r = await fetch('/api/auth/resume', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ deviceToken: t }) });
    if (r.ok) { location.href = '/'; return; }
    if (r.status === 401) { try { localStorage.removeItem('qqweb_devtok'); } catch {} }
  } catch {}
})();
try {
  const n = localStorage.getItem('qqweb_devname');
  if (n && $('#name') && !$('#name').value) $('#name').value = n;
} catch {}

$('#submit').addEventListener('click', async () => {
  const code = $('#code').value.trim();
  const token = $('#token').value.trim();
  const name = $('#name').value.trim() || (navigator.userAgent.includes('Android') ? 'Android 浏览器' : '浏览器');
  $('#err').textContent = '';
  try { localStorage.setItem('qqweb_devname', name); } catch {}
  if (!code && !token) { $('#err').textContent = '配对码和访问令牌任填一个'; return; }
  if (code && !/^\d{6}$/.test(code)) { $('#err').textContent = '配对码是 6 位数字'; return; }
  if (token && token.length < 8) { $('#err').textContent = '访问令牌不正确'; return; }
  $('#submit').disabled = true;
  try {
    const r = await fetch('/pair', {
      method: 'POST', headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ code, token, name }),
    });
    const j = await r.json();
    if (!r.ok) { $('#err').textContent = j.message || '配对失败'; $('#submit').disabled = false; return; }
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
      if (j.status === 'approved') {
        clearInterval(pollTimer);
        if (j.deviceToken) { try { localStorage.setItem('qqweb_devtok', j.deviceToken); } catch {} }
        location.href = '/';
      }
      if (j.status === 'rejected') { clearInterval(pollTimer); $('#waiting').hidden = true; $('#form').hidden = false; $('#submit').disabled = false; $('#err').textContent = '主机拒绝了这次配对'; }
    } catch {}
  }, 1500);
}