# Re-WebchatQQ（QQWeb）

在浏览器里还原桌面版 QQ NT 体验的网页客户端：**手机 / 平板 / 电脑浏览器打开即用**，后端是单个绿色可执行文件 + 托管 SnowLuma 协议端（OneBot v11），自建网关负责 TLS、鉴权、配对、媒体代理与协议抽象。

> 说明：QQ 客户端（QQ NT）仍需登录运行；本项目的协议端通过 SnowLuma 注入 QQ 进程拿到 OneBot v11 接口（SnowLuma 不随本仓库分发，请自行从其发布页获取并遵守其许可）。

## 能力一览

- **聊天**：群聊/私聊列表、历史消息、文本/图片/动画表情/QQ 表情/收藏表情（最多 475）、回复引用、@（按群名片解析）、撤回、戳一戳、发送图片
- **外观**：日间/夜间主题（控制台独立开关）、三档响应式（宽屏四栏 / 中间三栏 / 手机单栏）、会话列表与气泡样式参照 QQ NT
- **管理**：置顶、免打扰、群名片、成员/管理员右键菜单（禁言/设管理/移出/资料）、本地缓存 + 断线补拉
- **本机控制台**：/console 状态面板、配对码与有效期、待确认/已配对设备、根证书信任、访问令牌重置、网关地址与端口修改、QQ 客户端路径、日志（SnowLuma/网关/审计）、重启桥、退出
- **桌面 GUI（Windows）**：WebView2 窗口内嵌聊天界面 + 托盘图标（打开控制台/聊天界面/退出）；关闭窗口默认隐藏到托盘并继续运行，真正退出走托盘菜单
- **安全**：强制 HTTPS 8443（本地根 CA 签发叶子证书，首次启动询问是否信任）、6 位一次性配对码 + 访问令牌 + 主机确认、稳定设备指纹自动恢复（兼容旧指纹迁移）、可吊销会话、Host/Origin 校验、安全响应头、SSRF 媒体白名单、审计日志、限速
- **协议抽象**：Backend 接口（onebot11 已实现 / milky 占位），替换底层不影响上层功能

## 目录

    server/                 Go 网关与内嵌前端（go:embed）
      main.go               路由/配置/启动看守
      managed.go            托管 SnowLuma：拉起→登录→改密→注入 QQ→同步 OneBot→重启
      backend.go            Backend 接口 + onebot11 实现 + milky 占位
      auth.go              配对码/访问令牌/会话/设备
      netsec.go             Host/限速/安全响应头/审计
      tls.go               本地 CA + 叶子证书
      catrust.go           根证书信任（仅当前用户）
      console.go           本机控制台 API/页面
      qqclient*.go         QQ 路径识别、拉起、文件选择
      gui_windows.go       WebView2 窗口 + 托盘
      close_to_tray_windows.go  关闭窗口隐藏到托盘（Win32 子类化）
      procs_*.go           隐藏子进程窗口 / 注册表读取
      web/                 前端（index.html/app.js/app.css/console.*/pair.js）
      assets/icon.ico      应用图标
    scripts/make-dist.ps1  打包脚本（生成绿色目录 zip）
    README.md

## 绿色目录形态（发布包）

    QQWeb/
      QQWeb.exe              唯一入口（GUI 子系统；QQWEB_HEADLESS=1 走无窗口模式）
      runtime/node/node.exe  标准 Node 24（不要用 SnowLuma 自带的低完整性 node）
      runtime/snowluma/      SnowLuma 发行包（去掉自带 node.exe）
      README.txt
    运行时生成：data/ certs/ cache/ logs/ qqweb.json

首次启动：生成证书 → 起 SnowLuma → 自动 WebUI 登录/同意协议/改密 → 找 QQ 主进程注入 → 同步 OneBot 配置 → 起 HTTPS。

## 从源码构建（Windows）

需要 Go ≥ 1.24 与 Windows；GUI 需要 WebView2 运行时（Win10/11 一般自带 Edge 即可）。在仓库根目录执行：

    go build -trimpath -ldflags "-s -w" -o qqweb.exe .
    go build -trimpath -ldflags "-H=windowsgui -s -w" -o qqweb-gui.exe .

打包（需准备标准 Node 24 的 node.exe，并将 SnowLuma 发行包解压到源码根目录的 step0/snowluma）：

    powershell -ExecutionPolicy Bypass -File scripts/make-dist.ps1 -Version 1.0.0 -NodePath <path\to\node.exe>

## 使用

1. 登录 QQ 客户端并保持在线。
2. 双击 QQWeb.exe（或运行带无窗口参数的服务模式），首次会出现「安装本地根证书？」对话框，按需同意。
3. 本机浏览器打开 https://127.0.0.1:8443 进入聊天界面；本机控制台在 https://127.0.0.1:8443/console。
4. 其它设备：安装根证书（控制台可下载 /ca.crt）后打开 https://<主机地址>:8443/pair，填 6 位配对码 + 访问令牌，在主机「待确认设备」点允许。
5. 访问令牌在首次启动时于控制台打印一次，之后可在 设置→安全 或 控制台 重置并显示（仅本机）。

### 远程访问提示

默认只监听本机局域网地址。控制台「远程访问」可开启免账号临时公网 HTTPS（优先 Cloudflare Quick Tunnel，失败回退 localhost.run）；手机请用系统浏览器或系统相机扫码，微信内置浏览器可能打不开或提示 No tunnel here，每次重启地址会变化，以页面当前地址为准。也可使用 Tailscale/ZeroTier、frp/rathole 或端口转发+DDNS。
注意：证书 SAN 目前只包含 localhost/主机名/本机网卡 IP 与配置的 domain，使用 Tailscale IP 或域名访问时需把相应名称加入 SAN（配置 domain）后重启重签。

## 环境变量

- QQWEB_MANAGED=0      关闭托管（自行启动 SnowLuma）
- QQWEB_NODE=<node.exe> 指定 node 路径
- QQWEB_NO_BROWSER=1   不自动打开浏览器
- QQWEB_HEADLESS=1     无窗口模式（服务器/脚本）
- QQWEB_NO_GUI=1       同 headless 的界面关闭开关

## 安全说明

- 回环（127.0.0.1）视为本机信任设备，免配对；其它来源均需会话。
- 首次启动会询问是否把本地根 CA 装入「当前用户 → 受信任的根证书颁发机构」，仅当前用户，可在控制台随时移除；也可手动安装 ca.crt 或坚持自签（浏览器会提示）。
- 所有数据在 QQWeb 目录内，删除目录即卸载。
- 根 CA 私钥（certs/ca.key）只在本机，切勿提交到版本库或分享。

## 第三方

- SnowLuma（OneBot v11 协议端，单独获取，遵循其许可）
- go-webview2、getlantern/systray、gorilla/websocket、skip2/go-qrcode、x/sys
- Re-WebchatQQ 前身为 Parmetty/Re-WebchatQQ（go-cqhttp 时代）
