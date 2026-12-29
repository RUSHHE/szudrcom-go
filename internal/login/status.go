package login

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/RUSHHE/szudrcom-go/internal/config"
)

type RuntimeStatus struct {
	Online    bool   `json:"online"`
	IP        string `json:"ip"`
	IPSource  string `json:"ip_source,omitempty"`
	UID       string `json:"uid,omitempty"`
	NID       string `json:"nid,omitempty"`
	Interface string `json:"interface,omitempty"`
	LastCheck string `json:"last_check"`
	LastLogin string `json:"last_login,omitempty"`
	LastError string `json:"last_error,omitempty"`
	Message   string `json:"message,omitempty"`
}

var (
	statusMu        sync.Mutex
	lastLoginAt     string
	lastOnlineState *bool
)

func saveRuntimeStatus(st RuntimeStatus, loggedInNow bool) {
	if config.Settings == nil || config.Settings.Log.StatusFile == "" {
		return
	}
	statusMu.Lock()
	defer statusMu.Unlock()

	now := time.Now().Format("2006-01-02 15:04:05")
	st.LastCheck = now
	if loggedInNow {
		lastLoginAt = now
	}
	st.LastLogin = lastLoginAt

	data, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return
	}

	target := config.Settings.Log.StatusFile
	if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
		return
	}
	tmp := target + ".tmp"
	if err := os.WriteFile(tmp, data, 0644); err != nil {
		return
	}
	_ = os.Rename(tmp, target)
}
