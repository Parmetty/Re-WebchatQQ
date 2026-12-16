param(
  [string]$Version = "0.9.4",
  [string]$NodePath = "",
  [string]$SnowLumaDir = "",
  [string]$CloudflaredPath = ""
)
$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
$server = Join-Path $root 'server'
if (-not $SnowLumaDir) { $SnowLumaDir = Join-Path $root 'snowluma' }
if (-not $NodePath) {
  $c = Get-Command node.exe -ErrorAction SilentlyContinue
  if ($c) { $NodePath = $c.Source } else { throw '请用 -NodePath 指定标准 Node 24 的 node.exe' }
}
$snowSrc = $SnowLumaDir
$dist = Join-Path $server 'dist'
$zip = Join-Path $dist "QQWeb-OneBot-v$Version-win64.zip"
$stage = Join-Path $env:TEMP ("qqweb-pack-" + [guid]::NewGuid().ToString('N').Substring(0,6))
$app = Join-Path $stage 'QQWeb'

New-Item -ItemType Directory -Force -Path (Join-Path $app 'runtime\snowluma'), (Join-Path $app 'runtime\node') | Out-Null
$gui = Join-Path $server 'qqweb-gui.exe'
if (Test-Path $gui) { Copy-Item $gui (Join-Path $app 'QQWeb.exe') -Force } else { Copy-Item (Join-Path $server 'qqweb.exe') (Join-Path $app 'QQWeb.exe') -Force }
Copy-Item $NodePath (Join-Path $app 'runtime\node\node.exe') -Force
if ($CloudflaredPath -and (Test-Path $CloudflaredPath)) { Copy-Item $CloudflaredPath (Join-Path $app 'cloudflared.exe') -Force }

# SnowLuma：只按 release.json 的 entries 拷（不带 config/data/logs/node.exe）
$rel = Get-Content (Join-Path $snowSrc 'release.json') -Raw | ConvertFrom-Json
foreach ($e in $rel.entries) {
  if ($e -eq 'node.exe') { continue }
  $src = Join-Path $snowSrc $e
  if (-not (Test-Path $src)) { continue }
  $dst = Join-Path $app ("runtime\snowluma\" + $e)
  if (Test-Path $src -PathType Container) {
    New-Item -ItemType Directory -Force -Path $dst | Out-Null
    Copy-Item (Join-Path $src '*') $dst -Recurse -Force
  } else {
    Copy-Item $src $dst -Force
  }
}

$readme = @(
  'QQWeb ' + $Version + ' (OneBot 版, Windows x64)',
  '',
  '运行：',
  '  1. 先登录并保持 QQ 客户端在线（也可在控制台里选择 QQ.exe 路径并启动）。',
  '  2. 双击 QQWeb.exe，它会自动启动 SnowLuma 并注入你的 QQ。',
  '  3. 浏览器打开 https://127.0.0.1:8443 （首次会询问是否安装本地根证书，可点安装）。',
  '     本机控制台：https://127.0.0.1:8443/console （状态/配对码/待确认设备/设备/令牌/证书/日志/重启桥/退出）。',
  '  4. 其它设备打开 https://<本机IP>:8443/pair，输入配对码与访问令牌，然后在主机「设置 -> 安全 -> 待确认设备」点允许。',
  '  配对码与访问令牌在主机网页「设置 -> 安全」查看；访问令牌首次启动时也会在控制台打印一次。',
  '',
  '其它：',
  '  - 所有数据在 QQWeb 目录内（data/ certs/ cache/ logs/ qqweb.json），删除目录即卸载。',
  '  - 环境变量 QQWEB_MANAGED=0 关闭托管（手动起 SnowLuma）；QQWEB_NODE 指定 node 路径；QQWEB_HEADLESS=1 无窗口模式。'
) -join [Environment]::NewLine
Set-Content -Path (Join-Path $app 'README.txt') -Value $readme -Encoding UTF8

if (Test-Path $zip) { Remove-Item $zip -Force }
Compress-Archive -Path $app -DestinationPath $zip -Force
$size = [math]::Round((Get-Item $zip).Length/1MB,1)
$count = (Get-ChildItem $app -Recurse -File | Measure-Object).Count
Write-Output ("ZIP " + $zip + " " + $size + "MB files=" + $count)
Remove-Item $stage -Recurse -Force -ErrorAction SilentlyContinue