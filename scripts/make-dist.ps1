param(
  [string]$Version = "0.9.20",
  [string]$NodePath = "E:\node\node.exe"
)
$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
$server = Join-Path $root 'server'
$snowSrc = Join-Path $root 'step0\snowluma'
$dist = Join-Path $server 'dist'
$zip = Join-Path $dist "QQWeb-OneBot-v$Version-win64.zip"
$stage = Join-Path $env:TEMP ("qqweb-pack-" + [guid]::NewGuid().ToString('N').Substring(0,6))
$app = Join-Path $stage 'QQWeb'

New-Item -ItemType Directory -Force -Path (Join-Path $app 'runtime\snowluma'), (Join-Path $app 'runtime\node') | Out-Null
$gui = Join-Path $server 'qqweb-gui.exe'
if (Test-Path $gui) { Copy-Item $gui (Join-Path $app 'QQWeb.exe') -Force } else { Copy-Item (Join-Path $server 'qqweb.exe') (Join-Path $app 'QQWeb.exe') -Force }
Copy-Item $NodePath (Join-Path $app 'runtime\node\node.exe') -Force
$cf = Join-Path $server 'cloudflared.exe'
if (Test-Path $cf) { Copy-Item $cf (Join-Path $app 'cloudflared.exe') -Force }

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
  '  1. 先登录并保持 QQ 客户端在线。',
  '  2. 双击 QQWeb.exe，它会自动启动 SnowLuma 并注入你的 QQ。',
  '  3. 浏览器打开 https://127.0.0.1:8443 （首次会询问是否安装本地根证书，可点安装）。',
  '     本机控制台：https://127.0.0.1:8443/console （状态/配对码/待确认设备/设备/令牌/证书/日志/重启桥/退出）。',
  '  4. 其它设备打开 https://<本机IP>:8443/pair，输入配对码与访问令牌，然后在主机「设置 -> 安全 -> 待确认设备」点允许。',
  '     内网打不开时，在控制台「远程访问」开启临时公网地址：手机用系统浏览器/系统相机扫码（微信内置浏览器可能提示 No tunnel here）；每次重启地址会变，以页面当前地址为准。',
  '  配对码与访问令牌在主机网页「设置 -> 安全」查看；访问令牌首次启动时也会在控制台打印一次。',
  '  已批准设备下次打开配对页会按稳定指纹自动恢复，无需再次确认；旧记录可在「设置 -> 安全」里吊销。',
  '  关闭窗口只会隐藏到系统托盘并继续运行；真正退出请右键托盘图标选「退出 QQWeb」。',
  '',
  '其它：',
  '  - 所有数据在 QQWeb 目录内（data/ certs/ cache/ logs/ qqweb.json），删除目录即卸载。',
  '  - 端口冲突时自动改用下一个端口并在控制台打印实际地址。',
  '  - 环境变量 QQWEB_MANAGED=0 关闭托管（手动起 SnowLuma）；QQWEB_NODE 指定 node 路径。'
) -join [Environment]::NewLine
Set-Content -Path (Join-Path $app 'README.txt') -Value $readme -Encoding UTF8

if (Test-Path $zip) { Remove-Item $zip -Force }
Compress-Archive -Path $app -DestinationPath $zip -Force
$size = [math]::Round((Get-Item $zip).Length/1MB,1)
$count = (Get-ChildItem $app -Recurse -File | Measure-Object).Count
Write-Output ("ZIP " + $zip + " " + $size + "MB files=" + $count)
Remove-Item $stage -Recurse -Force -ErrorAction SilentlyContinue