package main

const pairHTML = `<!DOCTYPE html>
<html lang="zh-CN" data-theme="dark">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1, viewport-fit=cover">
<title>QQWeb</title>
<style>
  :root{--bg:#141517;--panel:#1e1f22;--line:#2c2d31;--text:#e8e8ea;--sub:#8b8d93;--accent:#0a84ff;--danger:#ff5f57}
  *{box-sizing:border-box}
  body{margin:0;min-height:100dvh;display:flex;align-items:center;justify-content:center;background:var(--bg);color:var(--text);
    font:14px/1.6 -apple-system,BlinkMacSystemFont,"Segoe UI","Microsoft YaHei",sans-serif;padding:20px}
  .card{width:min(400px,100%);background:var(--panel);border:1px solid var(--line);border-radius:14px;padding:22px}
  h1{font-size:17px;margin:0 0 18px}
  label{display:block;font-size:12.5px;color:var(--sub);margin:12px 0 6px}
  input{width:100%;background:#16171a;border:1px solid var(--line);border-radius:9px;padding:11px 12px;color:var(--text);font-size:16px;outline:none;letter-spacing:1px}
  input:focus{border-color:var(--accent)}
  button{width:100%;margin-top:16px;background:var(--accent);color:#fff;border:none;border-radius:9px;padding:12px;font-size:15px;font-weight:600}
  button:disabled{opacity:.5}
  .err{color:var(--danger);font-size:12.5px;margin-top:10px;min-height:18px}
  .wait{text-align:center;padding:18px 0}
  .dots{display:inline-flex;gap:5px;margin-bottom:10px}
  .dots i{width:8px;height:8px;border-radius:50%;background:var(--accent);opacity:.3;animation:b 1.2s infinite}
  .dots i:nth-child(2){animation-delay:.2s}.dots i:nth-child(3){animation-delay:.4s}
  @keyframes b{0%,80%,100%{opacity:.25;transform:scale(.8)}40%{opacity:1;transform:scale(1)}}
</style>
</head>
<body>
<div class="card">
  <h1>QQWeb</h1>

  <div id="form">
    <label>配对码</label>
    <input id="code" inputmode="numeric" maxlength="6" autocomplete="one-time-code" placeholder="任填一个">
    <label>访问令牌</label>
    <input id="token" type="password" autocomplete="off" placeholder="任填一个">
    <label>设备名称</label>
    <input id="name" placeholder="我的手机">
    <button id="submit">配对</button>
    <div class="err" id="err"></div>
  </div>

  <div id="waiting" hidden class="wait">
    <div class="dots"><i></i><i></i><i></i></div>
    <div>等待主机确认…</div>
  </div>
</div>
<script src="/pair.js"></script>
</body>
</html>`