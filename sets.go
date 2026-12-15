package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sync"
)

// 置顶 / 免打扰等会话集合的跨设备同步存储（data/sets.json）
var setsMu sync.Mutex

func setsFile() string { return filepath.Join(dataDir, "sets.json") }

func setsGetHTTP(w http.ResponseWriter, r *http.Request) {
	setsMu.Lock()
	defer setsMu.Unlock()
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	b, err := os.ReadFile(setsFile())
	if err != nil {
		fmt.Fprint(w, "{\"pins\":[],\"muted\":[]}")
		return
	}
	_, _ = w.Write(b)
}

func setsSetHTTP(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Pins  []string `json:"pins"`
		Muted []string `json:"muted"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&in); err != nil {
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}
	if in.Pins == nil {
		in.Pins = []string{}
	}
	if in.Muted == nil {
		in.Muted = []string{}
	}
	b, _ := json.Marshal(map[string]any{"pins": in.Pins, "muted": in.Muted})
	setsMu.Lock()
	err := os.WriteFile(setsFile(), b, 0o600)
	setsMu.Unlock()
	if err != nil {
		http.Error(w, "write failed", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	fmt.Fprint(w, `{"status":"ok"}`)
}

func setsHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		requireMutate(setsSetHTTP)(w, r)
		return
	}
	setsGetHTTP(w, r)
}
