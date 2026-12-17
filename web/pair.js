/* 配对页逻辑（同源外链，满足 CSP script-src 'self'） */
const $ = (s) => document.querySelector(s);
let pollTimer = null;
let FP = '';
let FP_LEGACY = '';

function lsGet(k) { try { return localStorage.getItem(k) || ''; } catch (e) { return ''; } }
function lsSet(k, v) { try { localStorage.setItem(k, v); } catch (e) {} }

/* 老版本指纹（含屏幕方向/Canvas，换浏览器、横竖屏或新隧道域名后容易变化）。
   保留它只用于把老设备平滑迁移到新指纹，避免升级后强制重新配对。 */
async function getLegacyFingerprint() {
  const saved = lsGet('qqweb_fp');
  if (saved) return saved;
  try {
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
      return Array.from(new Uint8Array(buf)).map(function (b) { return b.toString(16).padStart(2, '0'); }).join('').slice(0, 32);
    }
    let h = 5381;
    for (const ch of raw) h = ((h << 5) + h + ch.codePointAt(0)) >>> 0;
    return h.toString(16).padStart(8, '0');
  } catch (e) { return ''; }
}

function weakHash(raw) {
  let out = '';
  const seeds = [0x811c9dc5, 0x9e3779b9, 0x85ebca6b, 0xc2b2ae35];
  for (const seed of seeds) {
    let h = seed >>> 0;
    for (let i = 0; i < raw.length; i++) {
      h ^= raw.charCodeAt(i);
      h = Math.imul(h, 0x01000193) >>> 0;
    }
    out += h.toString(16).padStart(8, '0');
  }
  return out;
}

async function hashRaw(raw) {
  try {
    if (window.crypto && crypto.subtle) {
      const buf = await crypto.subtle.digest('SHA-256', new TextEncoder().encode(raw));
      return Array.from(new Uint8Array(buf)).map(function (b) { return b.toString(16).padStart(2, '0'); }).join('').slice(0, 32);
    }
  } catch (e) {}
  return weakHash(raw);
}

function stablePlatform() {
  let p = String(navigator.platform || '');
  if (/^Win/i.test(p)) return 'Windows';
  if (/^Mac/i.test(p)) return 'Mac';
  p = p.replace(/^Linux armv\d+.*$/i, 'Linux arm');
  p = p.replace(/^Linux x86_64.*$/i, 'Linux x86_64');
  return p;
}

function uaDeviceModel(ua) {
  let m = /Android\s+[0-9.]+;\s*([^;)]+?)(?:\s+Build\/|\))/i.exec(ua);
  if (m) {
    const v = m[1].trim();
    if (v && v !== 'wv' && v !== 'K') return v;
  }
  if (/iPhone/i.test(ua)) return 'iPhone';
  if (/iPad/i.test(ua)) return 'iPad';
  if (/Windows/i.test(ua)) return 'Windows';
  if (/Macintosh/i.test(ua)) return 'Mac';
  if (/Linux/i.test(ua)) return 'Linux';
  return '';
}

/* 稳定机器指纹 v2：只用同一台设备在不同浏览器/WebView、不同屏幕方向下都一致的值。
   不再使用 Canvas、DPR、屏幕方向、浏览器 UA 版本或 deviceMemory（WebView 与 Chrome 的支持不一致）。 */
async function getFingerprint() {
  const saved = lsGet('qqweb_fp2');
  if (saved && saved.length >= 16) return saved;
  try {
    const w = Math.round(screen.width || 0), h = Math.round(screen.height || 0);
    const sw = Math.min(w, h), sh = Math.max(w, h);
    const tz = (function () { try { return Intl.DateTimeFormat().resolvedOptions().timeZone || ''; } catch (e) { return ''; } })();
    const parts = [
      'qqweb-fp2',
      'model:' + uaDeviceModel(String(navigator.userAgent || '')),
      'screen:' + sw + 'x' + sh,
      'cores:' + (navigator.hardwareConcurrency || 0),
      'touch:' + (navigator.maxTouchPoints || 0),
      'platform:' + stablePlatform(),
      'lang:' + String(navigator.language || '').toLowerCase(),
      'tz:' + tz,
    ];
    const out = await hashRaw(parts.join('|'));
    lsSet('qqweb_fp2', out);
    return out;
  } catch (e) { return ''; }
}

function saveToken(j) {
  if (j && j.deviceToken) lsSet('qqweb_devtok', j.deviceToken);
}

const submitBtn = $('#submit');
if (submitBtn) submitBtn.disabled = true;

(async function init() {
  FP = await getFingerprint();
  FP_LEGACY = await getLegacyFingerprint();
  if (submitBtn) submitBtn.disabled = false;
  try {
    const n = lsGet('qqweb_devname');
    if (n && $('#name') && !$('#name').value) $('#name').value = n;
  } catch (e) {}
  // 自动恢复：先试 deviceToken，再试机器指纹（已批准过的设备直接放行，不再走主机批准）
  const dt = lsGet('qqweb_devtok');
  if (dt || FP) {
    for (let attempt = 0; attempt < 2; attempt++) {
      try {
        const r = await fetch('/api/auth/resume', {
          method: 'POST', headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ deviceToken: dt, fp: FP, fpLegacy: FP_LEGACY })
        });
        if (r.ok) { location.href = '/'; return; }
        if (r.status === 401 && dt) lsSet('qqweb_devtok', '');
        break;
      } catch (e) {
        if (attempt === 0) await new Promise(function (res) { setTimeout(res, 800); });
      }
    }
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
  try { lsSet('qqweb_devname', name); } catch (e) {}
  $('#submit').disabled = true;
  try {
    const r = await fetch('/pair', {
      method: 'POST', headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ code, token, name, fp: FP, fpLegacy: FP_LEGACY }),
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
