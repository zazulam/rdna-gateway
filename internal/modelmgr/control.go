package modelmgr

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os/exec"
	"strings"
	"time"
)

// Control is a host's model control API, under /control/:
//
//	GET  /control/info                  folder, free space, what this host can do
//	GET  /control/downloads             the downloads, newest first
//	POST /control/downloads             start one: {"repo","revision","files":[...]}
//	POST /control/downloads/<id>/cancel
//	GET  /control/presets               the router's presets
//	POST /control/presets               add one (Preset)
//	POST /control/presets/<id>/remove   remove one the page added
//	POST /control/restart               restart the router, so it reads its presets
//
// Every call needs "Authorization: Bearer <token>". Hosts other than the
// gateway's serve it from hwmetrics, on the tailnet address only.
type Control struct {
	Token   string
	Manager *Manager
	// PresetsFile is the router's --models-preset file; "" if none here.
	PresetsFile string
	// Restart restarts the router (argv, no shell); nil if it can't here.
	Restart []string
}

// Info is what GET /control/info answers.
type Info struct {
	Dir        string `json:"dir"`
	FreeBytes  int64  `json:"free_bytes"`
	CanPresets bool   `json:"can_presets"`
	CanRestart bool   `json:"can_restart"`
}

const maxBody = 64 << 10

func (c *Control) ServeHTTP(rw http.ResponseWriter, req *http.Request) {
	rw.Header().Set("Cache-Control", "no-store")
	got, ok := strings.CutPrefix(req.Header.Get("Authorization"), "Bearer ")
	if c.Token == "" || !ok || subtle.ConstantTimeCompare([]byte(got), []byte(c.Token)) != 1 {
		jsonErr(rw, http.StatusUnauthorized, "invalid or missing control token")
		return
	}
	rest, ok := strings.CutPrefix(req.URL.Path, "/control/")
	if !ok {
		jsonErr(rw, http.StatusNotFound, "not found")
		return
	}
	get, post := req.Method == http.MethodGet, req.Method == http.MethodPost
	switch {
	case rest == "info" && get:
		free, err := c.Manager.Free()
		if err != nil {
			jsonErr(rw, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSONResp(rw, http.StatusOK, Info{Dir: c.Manager.Dir, FreeBytes: free, CanPresets: c.PresetsFile != "", CanRestart: len(c.Restart) > 0})
	case rest == "downloads" && get:
		writeJSONResp(rw, http.StatusOK, map[string]any{"downloads": c.Manager.Jobs()})
	case rest == "downloads" && post:
		var r Request
		if !decode(rw, req, &r) {
			return
		}
		j, err := c.Manager.Start(req.Context(), r)
		if err != nil {
			jsonErr(rw, http.StatusConflict, err.Error())
			return
		}
		writeJSONResp(rw, http.StatusAccepted, j)
	case strings.HasPrefix(rest, "downloads/") && strings.HasSuffix(rest, "/cancel") && post:
		id := strings.TrimSuffix(strings.TrimPrefix(rest, "downloads/"), "/cancel")
		if err := c.Manager.Cancel(id); err != nil {
			jsonErr(rw, http.StatusConflict, err.Error())
			return
		}
		writeJSONResp(rw, http.StatusAccepted, map[string]string{"id": id})
	case rest == "presets" && get:
		if c.PresetsFile == "" {
			writeJSONResp(rw, http.StatusOK, map[string]any{"presets": []PresetInfo{}})
			return
		}
		ps, err := ListPresets(c.PresetsFile)
		if err != nil {
			jsonErr(rw, http.StatusInternalServerError, "presets: "+err.Error())
			return
		}
		writeJSONResp(rw, http.StatusOK, map[string]any{"presets": ps})
	case rest == "presets" && post:
		if c.PresetsFile == "" {
			jsonErr(rw, http.StatusConflict, "this host has no router presets file")
			return
		}
		var p Preset
		if !decode(rw, req, &p) {
			return
		}
		if err := AddPreset(c.PresetsFile, c.Manager.Dir, p); err != nil {
			jsonErr(rw, http.StatusConflict, err.Error())
			return
		}
		writeJSONResp(rw, http.StatusCreated, map[string]string{"id": p.ID})
	case strings.HasPrefix(rest, "presets/") && strings.HasSuffix(rest, "/remove") && post:
		if c.PresetsFile == "" {
			jsonErr(rw, http.StatusConflict, "this host has no router presets file")
			return
		}
		id := strings.TrimSuffix(strings.TrimPrefix(rest, "presets/"), "/remove")
		if err := RemovePreset(c.PresetsFile, id); err != nil {
			jsonErr(rw, http.StatusConflict, err.Error())
			return
		}
		writeJSONResp(rw, http.StatusOK, map[string]string{"removed": id})
	case rest == "restart" && post:
		if len(c.Restart) == 0 {
			jsonErr(rw, http.StatusConflict, "this host has no router restart command")
			return
		}
		ctx, cancel := context.WithTimeout(req.Context(), 90*time.Second)
		defer cancel()
		out, err := exec.CommandContext(ctx, c.Restart[0], c.Restart[1:]...).CombinedOutput()
		if err != nil {
			msg := strings.TrimSpace(string(out))
			if len(msg) > 300 {
				msg = msg[len(msg)-300:]
			}
			jsonErr(rw, http.StatusBadGateway, "restart command failed: "+err.Error()+" "+msg)
			return
		}
		writeJSONResp(rw, http.StatusOK, map[string]string{"restarted": "ok"})
	default:
		jsonErr(rw, http.StatusNotFound, "unsupported control call")
	}
}

func decode(rw http.ResponseWriter, req *http.Request, into any) bool {
	dec := json.NewDecoder(io.LimitReader(req.Body, maxBody))
	dec.DisallowUnknownFields()
	if err := dec.Decode(into); err != nil {
		jsonErr(rw, http.StatusBadRequest, "bad request body: "+err.Error())
		return false
	}
	return true
}

func writeJSONResp(rw http.ResponseWriter, status int, v any) {
	rw.Header().Set("Content-Type", "application/json")
	rw.WriteHeader(status)
	json.NewEncoder(rw).Encode(v)
}

func jsonErr(rw http.ResponseWriter, status int, msg string) {
	writeJSONResp(rw, status, map[string]any{"error": map[string]any{"code": status, "message": msg}})
}

// ErrNoControl is returned for a device without a control API.
var ErrNoControl = errors.New("this device has no control API configured")
