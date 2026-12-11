// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package otelx

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/kevin/kk-aiops/kkcore/go/pkg/crypto"
)

// ooConfig is the live OpenObserve log target. pass is plaintext and never logged.
type ooConfig struct {
	on      bool
	url     string
	org     string
	stream  string
	user    string
	pass    string
	service string
}

type shipper struct {
	cfg    ooConfig
	mu     sync.Mutex
	batch  []map[string]any
	kick   chan struct{}
	client *http.Client
}

var (
	ooMu       sync.Mutex
	ooCancel   context.CancelFunc
	ooShip     *shipper
	ooOn       bool
	ooFromDB   bool
	lastShipAt time.Time
)

var ooHTTP = &http.Client{
	Timeout: 5 * time.Second,
	CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	},
}

// applyOO merges OpenObserve fields from a settings PUT.
// A body that omits oo_enabled leaves the stored log target alone.
func applyOO(base Settings, raw []byte) (Settings, error) {
	var probe struct {
		Enabled *bool `json:"oo_enabled"`
	}
	if err := json.Unmarshal(raw, &probe); err != nil {
		return base, err
	}
	if probe.Enabled == nil {
		return base, nil
	}
	var in struct {
		Enabled  bool   `json:"oo_enabled"`
		URL      string `json:"oo_url"`
		Org      string `json:"oo_org"`
		Stream   string `json:"oo_stream"`
		User     string `json:"oo_user"`
		Password string `json:"oo_password"`
	}
	if err := json.Unmarshal(raw, &in); err != nil {
		return base, err
	}
	next := base
	next.OOEnabled = in.Enabled
	next.OOURL = strings.TrimSpace(in.URL)
	next.OOOrg = strings.TrimSpace(in.Org)
	next.OOStream = strings.TrimSpace(in.Stream)
	next.OOUser = strings.TrimSpace(in.User)
	if p := strings.TrimSpace(in.Password); p != "" {
		blob, err := sealPass(p)
		if err != nil {
			return base, err
		}
		next.ooBlob = blob
		next.ooPass = p
	}
	next.OOPasswordSet = next.ooBlob != ""
	if next.OOEnabled && next.OOOrg == "" {
		next.OOOrg = "default"
	}
	if err := validateOO(next); err != nil {
		return base, err
	}
	return next, nil
}

func validateOO(s Settings) error {
	if !s.OOEnabled {
		return nil
	}
	u, err := url.ParseRequestURI(s.OOURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return errors.New("OpenObserve 地址须是 http 或 https")
	}
	if u.User != nil {
		return errors.New("OpenObserve 地址不要带账号密码，填在用户和密码里")
	}
	path := strings.TrimRight(u.Path, "/")
	if path != "" && !strings.HasSuffix(path, "/_json") {
		return errors.New("OpenObserve 地址填到主机端口即可，例如 http://openobserve:5080")
	}
	if _, err := ooName(s.OOOrg, "default"); err != nil {
		return err
	}
	if s.OOStream != "" {
		if _, err := ooName(s.OOStream, ""); err != nil {
			return err
		}
	}
	if s.OOUser == "" || s.ooPass == "" {
		return errors.New("收集日志需要填写地址、用户和密码")
	}
	if len(s.OOUser) > 128 || len(s.ooPass) > 256 {
		return errors.New("用户名最长 128 个字符，密码最长 256 个字符")
	}
	return nil
}

func ooName(s, fallback string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		s = fallback
	}
	if s == "" {
		return "", errors.New("OpenObserve 流名称无效")
	}
	if len(s) > 64 {
		return "", errors.New("组织或流名称最长 64 个字符")
	}
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' || r == '-' || r == '.' {
			continue
		}
		return "", errors.New("组织或流名称只允许字母、数字、点、下划线和中划线")
	}
	return s, nil
}

func sealPass(plain string) (string, error) {
	key, ok := encKey()
	if !ok {
		return "", errors.New("需要 ENCRYPTION_KEY 或 SESSION_SECRET 才能保存 OpenObserve 密码")
	}
	ct, err := crypto.Encrypt(key, []byte(plain))
	if err != nil {
		return "", err
	}
	return crypto.EncodeBlob(ct), nil
}

func openPass(blob string) string {
	if blob == "" {
		return ""
	}
	key, ok := encKey()
	if !ok {
		return ""
	}
	raw, err := crypto.DecodeBlob(blob)
	if err != nil {
		return ""
	}
	pt, err := crypto.Decrypt(key, raw)
	if err != nil {
		return ""
	}
	return string(pt)
}

func encKey() ([]byte, bool) {
	if s := strings.TrimSpace(os.Getenv("ENCRYPTION_KEY")); s != "" {
		return crypto.DeriveKey(s), true
	}
	if s := strings.TrimSpace(os.Getenv("SESSION_SECRET")); len(s) >= 16 {
		return crypto.DeriveKey(s), true
	}
	return nil, false
}

func fillOO(s Settings) Settings {
	s.OOActive = logsActive()
	s.OOPasswordSet = s.ooBlob != "" || s.ooPass != ""
	if s.Configured {
		return s
	}
	env := ooFromEnv()
	s.OOEnabled = env.on
	s.OOURL = env.url
	s.OOOrg = env.org
	s.OOStream = env.stream
	s.OOUser = env.user
	s.OOPasswordSet = env.pass != ""
	return s
}

func ooFromSettings(s Settings) ooConfig {
	svc := strings.TrimSpace(s.ServiceName)
	if svc == "" {
		svc = serviceName(product)
	}
	return ooConfig{
		on:      s.OOEnabled,
		url:     s.OOURL,
		org:     s.OOOrg,
		stream:  s.OOStream,
		user:    s.OOUser,
		pass:    s.ooPass,
		service: svc,
	}
}

func ooFromEnv() ooConfig {
	on := false
	switch strings.ToLower(strings.TrimSpace(os.Getenv("OPENOBSERVE_LOGS"))) {
	case "1", "true", "yes", "on":
		on = true
	}
	return ooConfig{
		on:      on,
		url:     strings.TrimSpace(os.Getenv("OPENOBSERVE_URL")),
		org:     strings.TrimSpace(os.Getenv("OPENOBSERVE_ORG")),
		stream:  strings.TrimSpace(os.Getenv("OPENOBSERVE_STREAM")),
		user:    strings.TrimSpace(os.Getenv("OPENOBSERVE_USER")),
		pass:    os.Getenv("OPENOBSERVE_PASSWORD"),
		service: serviceName(product),
	}
}

func noteLogsOwner(fromDB bool) {
	ooMu.Lock()
	ooFromDB = fromDB
	ooMu.Unlock()
}

func ensureEnvLogs() {
	ooMu.Lock()
	fromDB := ooFromDB
	ooMu.Unlock()
	if fromDB {
		return
	}
	bindLogs(ooFromEnv())
}

func logsActive() bool {
	ooMu.Lock()
	defer ooMu.Unlock()
	return ooOn
}

func bindLogs(cfg ooConfig) {
	ooMu.Lock()
	defer ooMu.Unlock()
	if ooCancel != nil {
		ooCancel()
		ooCancel = nil
	}
	ooShip = nil
	base := stdoutOrCurrent()
	if !cfg.on || cfg.url == "" || cfg.user == "" || cfg.pass == "" {
		if ooOn {
			slog.SetDefault(slog.New(base))
		}
		ooOn = false
		if cfg.on {
			fmt.Fprintf(os.Stderr, "openobserve: logs enabled but url, user, or password is missing\n")
		}
		return
	}
	if _, err := cfg.ingestURL(); err != nil {
		if ooOn {
			slog.SetDefault(slog.New(base))
		}
		ooOn = false
		fmt.Fprintf(os.Stderr, "openobserve: %v\n", err)
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	sh := &shipper{
		cfg:    cfg,
		kick:   make(chan struct{}, 1),
		client: ooHTTP,
	}
	ooCancel = cancel
	ooShip = sh
	ooOn = true
	slog.SetDefault(slog.New(&fan{next: base, ship: sh}))
	go sh.loop(ctx)
}

// stdoutOrCurrent is the handler that should keep writing locally.
// slog's default handler prints through the log package, and SetDefault
// points that package back at slog, so wrapping it deadlocks.
func stdoutOrCurrent() slog.Handler {
	h := slog.Default().Handler()
	for {
		f, ok := h.(*fan)
		if !ok {
			break
		}
		h = f.next
	}
	if strings.HasSuffix(fmt.Sprintf("%T", h), "defaultHandler") {
		h = stdoutHandler()
	}
	return h
}

func stdoutHandler() slog.Handler {
	level := slog.LevelInfo
	switch strings.ToLower(strings.TrimSpace(os.Getenv("LOG_LEVEL"))) {
	case "debug":
		level = slog.LevelDebug
	case "warn", "warning":
		level = slog.LevelWarn
	case "error":
		level = slog.LevelError
	}
	opts := &slog.HandlerOptions{Level: level}
	if strings.EqualFold(strings.TrimSpace(os.Getenv("LOG_FORMAT")), "json") {
		return slog.NewJSONHandler(os.Stdout, opts)
	}
	return slog.NewTextHandler(os.Stdout, opts)
}

func flushLogs() {
	ooMu.Lock()
	sh := ooShip
	ooMu.Unlock()
	if sh != nil {
		sh.flush()
	}
}

func stopLogShipper() {
	bindLogs(ooConfig{})
	ooMu.Lock()
	ooFromDB = false
	ooMu.Unlock()
}

type fan struct {
	next slog.Handler
	ship *shipper
}

func (f *fan) Enabled(ctx context.Context, level slog.Level) bool {
	return f.next.Enabled(ctx, level)
}

func (f *fan) Handle(ctx context.Context, r slog.Record) error {
	err := f.next.Handle(ctx, r)
	f.ship.push(recordMap(r, f.ship.cfg.service))
	return err
}

func (f *fan) WithAttrs(attrs []slog.Attr) slog.Handler {
	return &fan{next: f.next.WithAttrs(attrs), ship: f.ship}
}

func (f *fan) WithGroup(name string) slog.Handler {
	return &fan{next: f.next.WithGroup(name), ship: f.ship}
}

func recordMap(r slog.Record, service string) map[string]any {
	ts := r.Time
	if ts.IsZero() {
		ts = time.Now()
	}
	msg := r.Message
	if len(msg) > 8192 {
		msg = msg[:8192]
	}
	m := map[string]any{
		"_timestamp": ts.UTC().UnixMicro(),
		"level":      r.Level.String(),
		"log":        msg,
		"service":    service,
	}
	r.Attrs(func(a slog.Attr) bool {
		if a.Key == "" || a.Key == "log" || a.Key == "_timestamp" || a.Key == "level" || a.Key == "service" {
			return true
		}
		m[a.Key] = attrValue(a.Value)
		return true
	})
	return m
}

func attrValue(v slog.Value) any {
	switch v.Kind() {
	case slog.KindString:
		return v.String()
	case slog.KindInt64:
		return v.Int64()
	case slog.KindUint64:
		return v.Uint64()
	case slog.KindFloat64:
		return v.Float64()
	case slog.KindBool:
		return v.Bool()
	case slog.KindDuration:
		return v.Duration().String()
	case slog.KindTime:
		return v.Time().UTC().Format(time.RFC3339Nano)
	default:
		return v.String()
	}
}

func (s *shipper) push(m map[string]any) {
	s.mu.Lock()
	s.batch = append(s.batch, m)
	full := len(s.batch) >= 50
	s.mu.Unlock()
	if full {
		select {
		case s.kick <- struct{}{}:
		default:
		}
	}
}

func (s *shipper) loop(ctx context.Context) {
	tick := time.NewTicker(2 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			s.flush()
			return
		case <-tick.C:
			s.flush()
		case <-s.kick:
			s.flush()
		}
	}
}

func (s *shipper) flush() {
	s.mu.Lock()
	batch := s.batch
	s.batch = nil
	s.mu.Unlock()
	if len(batch) == 0 {
		return
	}
	s.post(batch)
}

func (c ooConfig) ingestURL() (string, error) {
	base := strings.TrimRight(strings.TrimSpace(c.url), "/")
	u, err := url.ParseRequestURI(base)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "", errors.New("OpenObserve 地址无效")
	}
	if strings.HasSuffix(strings.TrimRight(u.Path, "/"), "/_json") {
		return base, nil
	}
	org, err := ooName(c.org, "default")
	if err != nil {
		return "", err
	}
	stream, err := ooName(c.stream, c.service)
	if err != nil {
		return "", err
	}
	if stream == "" {
		stream = "default"
	}
	u.Path = strings.TrimRight(u.Path, "/") + "/api/" + org + "/" + stream + "/_json"
	u.RawQuery = ""
	u.Fragment = ""
	return u.String(), nil
}

func (s *shipper) post(batch []map[string]any) {
	endpoint, err := s.cfg.ingestURL()
	if err != nil {
		noteShipErr(err)
		return
	}
	body, err := json.Marshal(batch)
	if err != nil {
		noteShipErr(err)
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		noteShipErr(err)
		return
	}
	req.Header.Set("Content-Type", "application/json")
	req.SetBasicAuth(s.cfg.user, s.cfg.pass)
	resp, err := s.client.Do(req)
	if err != nil {
		noteShipErr(err)
		return
	}
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		noteShipErr(fmt.Errorf("ingest %s", resp.Status))
	}
}

func noteShipErr(err error) {
	ooMu.Lock()
	defer ooMu.Unlock()
	if time.Since(lastShipAt) < time.Minute {
		return
	}
	lastShipAt = time.Now()
	fmt.Fprintf(os.Stderr, "openobserve: %v\n", err)
}
