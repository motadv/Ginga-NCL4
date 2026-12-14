package server

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"io"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

type Publisher interface {
	Retain(topic, payload string) (time.Time, error)
	Publish(topic, payload string) (time.Time, error)
}

type Config struct {
	Roots      []string
	ServiceID  string
	EngineBase string
}

type Launcher struct {
	cfg     Config
	pub     Publisher
	handler http.Handler

	mu      sync.Mutex
	current string
}

func New(cfg Config, pub Publisher) *Launcher {
	l := &Launcher{cfg: cfg, pub: pub}
	l.handler = l.routes()
	return l
}

func (l *Launcher) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	l.handler.ServeHTTP(w, r)
}

//go:embed page.html
var pageHTML string

var page = template.Must(template.New("page").Parse(pageHTML))

func (l *Launcher) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /launch/{app}", func(w http.ResponseWriter, r *http.Request) {
		reply, err := l.launch(r.PathValue("app"), r.URL.Query().Get("restart") == "true")
		l.answer(w, r, reply, err)
	})
	mux.HandleFunc("POST /edit/{doc...}", l.edit)
	mux.HandleFunc("POST /clear", func(w http.ResponseWriter, r *http.Request) {
		l.answer(w, r, launchReply{}, l.Clear())
	})
	mux.HandleFunc("GET /apps.json", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(l.Apps())
	})
	mux.HandleFunc("GET /apps/{app}/{file...}", func(w http.ResponseWriter, r *http.Request) {
		root, ok := l.rootOf(r.PathValue("app"))
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Cache-Control", "no-cache")
		http.StripPrefix("/apps", http.FileServer(http.Dir(root))).ServeHTTP(w, r)
	})
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_ = page.Execute(w, struct {
			Current string
			Apps    []App
		}{l.Current(), l.Apps()})
	})
	return crossOrigin(mux)
}

func (l *Launcher) edit(w http.ResponseWriter, r *http.Request) {
	doc := r.PathValue("doc")
	topic := doc + "/edit"
	if doc == "" || len(topic) > math.MaxUint16 || !utf8.ValidString(topic) || strings.ContainsAny(topic, "+#\x00") {
		http.Error(w, "invalid document topic prefix", http.StatusBadRequest)
		return
	}
	payload, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "could not read the editing command", http.StatusBadRequest)
		return
	}
	at, err := l.pub.Publish(topic, string(payload))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(struct {
		PublishedAt float64 `json:"publishedAt"`
	}{PublishedAt: publishStamp(at)})
}

func publishStamp(at time.Time) float64 { return float64(at.UnixMicro()) / 1000 }

type launchReply struct {
	Current     string  `json:"current"`
	PublishedAt float64 `json:"publishedAt,omitempty"`
}

// Start clears before launching, as a retained currentApp from an earlier Launcher may already name app.
func (l *Launcher) Start(app string) error {
	if err := l.Clear(); err != nil {
		return err
	}
	return l.Launch(app)
}

func (l *Launcher) Launch(app string) error {
	_, err := l.launch(app, false)
	return err
}

func (l *Launcher) launch(app string, restart bool) (launchReply, error) {
	if !l.hasApp(app) {
		return launchReply{}, fmt.Errorf("%w: %q", errNoApp, app)
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if _, err := l.pub.Retain(pathTopic(l.cfg.ServiceID, app), l.bundleLocation(app)); err != nil {
		return launchReply{}, err
	}
	if restart && l.current == app {
		if err := l.clearLocked(); err != nil {
			return launchReply{}, err
		}
	}
	at, err := l.pub.Retain(currentAppTopic(l.cfg.ServiceID), app)
	if err != nil {
		return launchReply{}, err
	}
	l.current = app
	return launchReply{Current: app, PublishedAt: publishStamp(at)}, nil
}

func (l *Launcher) Clear() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.clearLocked()
}

func (l *Launcher) clearLocked() error {
	if _, err := l.pub.Retain(currentAppTopic(l.cfg.ServiceID), ""); err != nil {
		return err
	}
	l.current = ""
	return nil
}

func (l *Launcher) Current() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.current
}

func (l *Launcher) answer(w http.ResponseWriter, r *http.Request, reply launchReply, err error) {
	if err != nil {
		http.Error(w, err.Error(), statusOf(err))
		return
	}
	if r.Header.Get("Content-Type") == "application/x-www-form-urlencoded" {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(reply)
}

type App struct {
	ID   string `json:"id"`
	Path string `json:"path"`
}

func (l *Launcher) Apps() []App {
	apps := []App{}
	seen := map[string]bool{}
	for _, root := range l.cfg.Roots {
		entries, _ := os.ReadDir(root)
		for _, e := range entries {
			if !e.IsDir() || seen[e.Name()] || !l.hasApp(e.Name()) {
				continue
			}
			seen[e.Name()] = true
			apps = append(apps, App{ID: e.Name(), Path: l.bundleLocation(e.Name())})
		}
	}
	return apps
}

func (l *Launcher) bundleLocation(app string) string {
	return strings.TrimRight(l.cfg.EngineBase, "/") + "/" + app
}

func (l *Launcher) hasApp(app string) bool {
	_, ok := l.rootOf(app)
	return ok
}

func (l *Launcher) rootOf(app string) (string, bool) {
	if app == "" || app != filepath.Base(app) || strings.HasPrefix(app, ".") {
		return "", false
	}
	for _, root := range l.cfg.Roots {
		if _, err := os.Stat(filepath.Join(root, app, documentName)); err == nil {
			return root, true
		}
	}
	return "", false
}

// The Player's page is served from another origin, and reads bundle text, fonts and canvas pixels.
func crossOrigin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		next.ServeHTTP(w, r)
	})
}

const documentName = "main.ncl"

func currentAppTopic(serviceID string) string { return "aop/" + serviceID + "/currentApp" }

func pathTopic(serviceID, app string) string { return "aop/" + serviceID + "/" + app + "/path" }

var errNoApp = errors.New("no app bundle with a main.ncl")

func statusOf(err error) int {
	if errors.Is(err, errNoApp) {
		return http.StatusNotFound
	}
	return http.StatusBadGateway
}
