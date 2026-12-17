package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gorilla/websocket"
)

// Backend 是「协议端」抽象：网关只依赖这几个方法，上层（前端 + /onebot/api 合同）
// 永远说 OneBot v11；底层是 SnowLuma 还是别的实现，由 initBackend 决定。
// 将来接 Lagrange(Milky) 只需新增一个实现并在 initBackend 里注册。
type Backend interface {
	Name() string
	// Call 执行一个 OneBot v11 action，返回 HTTP 状态码与响应体（已是 OneBot JSON）
	Call(ctx context.Context, action string, body []byte) (int, []byte, error)
	// Events 把协议端的事件流中继给浏览器（内部处理 WS 升级）
	Events(w http.ResponseWriter, r *http.Request)
	// Probe 探活：返回 get_login_info 的 data 字段
	Probe(ctx context.Context) (map[string]any, error)
}

var backend Backend

func initBackend() {
	switch strings.ToLower(strings.TrimSpace(cfg.Backend)) {
	case "", "onebot11", "onebot", "snowluma":
		backend = &onebotBackend{
			httpBase:  strings.TrimRight(cfg.OneBotHTTP, "/"),
			httpToken: cfg.OneBotHTTPToken,
			wsURL:     cfg.OneBotWS,
			wsToken:   cfg.OneBotWSToken,
		}
	case "milky":
		backend = &milkyBackend{} // 占位：协议翻译层还没实现
	default:
		log.Fatalf("[backend] 未知协议端 %q（支持: onebot11）", cfg.Backend)
	}
	log.Printf("[backend] 使用协议端: %s", backend.Name())
}

/* ---------------- OneBot v11（SnowLuma 等） ---------------- */
type onebotBackend struct {
	httpBase  string
	httpToken string
	wsURL     string
	wsToken   string
}

func (b *onebotBackend) Name() string { return "onebot11" }

func (b *onebotBackend) Call(ctx context.Context, action string, body []byte) (int, []byte, error) {
	if action == "" {
		return 0, nil, errors.New("missing action")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, b.httpBase+"/"+action, bytes.NewReader(body))
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if b.httpToken != "" {
		req.Header.Set("Authorization", "Bearer "+b.httpToken)
	}
	resp, err := (&http.Client{Timeout: 30 * time.Second}).Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	out, err := io.ReadAll(io.LimitReader(resp.Body, 64<<20))
	if err != nil {
		return resp.StatusCode, nil, err
	}
	return resp.StatusCode, out, nil
}

func (b *onebotBackend) Probe(ctx context.Context) (map[string]any, error) {
	pctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	st, body, err := b.Call(pctx, "get_login_info", []byte("{}"))
	if err != nil {
		return nil, err
	}
	if st != http.StatusOK {
		return nil, fmt.Errorf("upstream %d", st)
	}
	var env struct {
		Status string         `json:"status"`
		Data   map[string]any `json:"data"`
	}
	if err := json.Unmarshal(body, &env); err != nil {
		return nil, err
	}
	if env.Status != "ok" {
		return nil, errors.New("upstream not ok")
	}
	return env.Data, nil
}

var upgrader = websocket.Upgrader{
	ReadBufferSize: 32768, WriteBufferSize: 32768,
	CheckOrigin: func(r *http.Request) bool { return sameOriginOK(r) },
}

func (b *onebotBackend) Events(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer conn.Close()
	hdr := http.Header{}
	if b.wsToken != "" {
		hdr.Set("Authorization", "Bearer "+b.wsToken)
	}
	dialer := websocket.Dialer{HandshakeTimeout: 10 * time.Second}
	up, _, err := dialer.Dial(b.wsURL, hdr)
	if err != nil {
		_ = conn.WriteMessage(websocket.TextMessage, []byte(`{"post_type":"qqweb","type":"bridge_down"}`))
		return
	}
	defer up.Close()
	done := make(chan struct{}, 2)
	go func() {
		defer func() { done <- struct{}{} }()
		for {
			mt, msg, err := up.ReadMessage()
			if err != nil {
				return
			}
			if conn.WriteMessage(mt, msg) != nil {
				return
			}
		}
	}()
	go func() {
		defer func() { done <- struct{}{} }()
		for {
			mt, msg, err := conn.ReadMessage()
			if err != nil {
				return
			}
			if up.WriteMessage(mt, msg) != nil {
				return
			}
		}
	}()
	<-done
}

/* ---------------- Milky（Lagrange 等）占位 ---------------- */
type milkyBackend struct{}

func (b *milkyBackend) Name() string { return "milky" }

func (b *milkyBackend) Call(ctx context.Context, action string, body []byte) (int, []byte, error) {
	return http.StatusNotImplemented, []byte(`{"status":"failed","retcode":501,"message":"milky backend not implemented"}`), nil
}

func (b *milkyBackend) Events(w http.ResponseWriter, r *http.Request) {
	http.Error(w, "milky backend not implemented", http.StatusNotImplemented)
}

func (b *milkyBackend) Probe(ctx context.Context) (map[string]any, error) {
	return nil, errors.New("milky backend not implemented")
}
