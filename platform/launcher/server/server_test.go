package server_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"ncl4/launcher/server"
)

type message struct{ Topic, Payload string }

type recorder struct {
	retained  []message
	published []message
}

func (r *recorder) Retain(topic, payload string) (time.Time, error) {
	r.retained = append(r.retained, message{topic, payload})
	return time.UnixMilli(int64(len(r.retained))), nil
}

func (r *recorder) Publish(topic, payload string) (time.Time, error) {
	r.published = append(r.published, message{topic, payload})
	return time.UnixMicro(1234567), nil
}

var example = func() (e struct{ Service, App, CurrentApp, Path, Doc, Edit string }) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "engine", "wire", "testdata", "launch-topics.json"))
	if err != nil {
		panic(err)
	}
	if err := json.Unmarshal(raw, &e); err != nil {
		panic(err)
	}
	return e
}()

func bundle(t *testing.T, root, app, file, content string) {
	t.Helper()
	p := filepath.Join(root, app, file)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func launcher(t *testing.T, roots ...string) (http.Handler, *recorder) {
	t.Helper()
	pub := &recorder{}
	return server.New(server.Config{
		Roots:      roots,
		ServiceID:  example.Service,
		EngineBase: "http://launcher:7858/apps",
	}, pub), pub
}

func do(h http.Handler, method, url string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, url, nil))
	return rec
}

func TestLaunchRetainsPathThenCurrentApp(t *testing.T) {
	root := t.TempDir()
	bundle(t, root, example.App, "main.ncl", "<ncl/>")
	h, pub := launcher(t, root)

	if rec := do(h, http.MethodPost, "/launch/"+example.App); rec.Code != http.StatusOK {
		t.Fatalf("POST /launch/%s = %d %s, want 200", example.App, rec.Code, rec.Body)
	}
	want := []message{
		{example.Path, "http://launcher:7858/apps/" + example.App},
		{example.CurrentApp, example.App},
	}
	if !slices.Equal(pub.retained, want) {
		t.Errorf("retained %v, want %v", pub.retained, want)
	}
}

func TestStartingRelaunchesTheAppFromTheBeginning(t *testing.T) {
	root := t.TempDir()
	bundle(t, root, example.App, "main.ncl", "<ncl/>")
	pub := &recorder{}
	l := server.New(server.Config{Roots: []string{root}, ServiceID: example.Service, EngineBase: "http://launcher:7858/apps"}, pub)

	if err := l.Start(example.App); err != nil {
		t.Fatal(err)
	}
	want := []message{
		{example.CurrentApp, ""},
		{example.Path, "http://launcher:7858/apps/" + example.App},
		{example.CurrentApp, example.App},
	}
	if !slices.Equal(pub.retained, want) {
		t.Errorf("retained %v, want %v", pub.retained, want)
	}
	if l.Current() != example.App {
		t.Errorf("current = %q, want %q", l.Current(), example.App)
	}
}

func TestScenarioLaunchRestartsTheCurrentAppAndReturnsTheSwitchStamp(t *testing.T) {
	root := t.TempDir()
	bundle(t, root, example.App, "main.ncl", "<ncl/>")
	h, pub := launcher(t, root)
	do(h, http.MethodPost, "/launch/"+example.App)

	rec := do(h, http.MethodPost, "/launch/"+example.App+"?restart=true")
	var reply struct {
		Current     string
		PublishedAt float64
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &reply); err != nil {
		t.Fatal(err)
	}
	if rec.Code != http.StatusOK || reply.Current != example.App || reply.PublishedAt != 5 {
		t.Fatalf("restart = %d %s, want the app and the stamp of the final publish", rec.Code, rec.Body)
	}
	if want := []message{
		{example.Path, "http://launcher:7858/apps/" + example.App},
		{example.CurrentApp, ""},
		{example.CurrentApp, example.App},
	}; !slices.Equal(pub.retained[2:], want) {
		t.Errorf("retained %v, want %v", pub.retained[2:], want)
	}
}

func TestPostEditPublishesTheCommandAndReturnsThePublishStamp(t *testing.T) {
	h, pub := launcher(t)
	payload := "{\n  \"command\": \"stopDocument\", \"id\": \"test-edit\"\n}\n"
	req := httptest.NewRequest(http.MethodPost, "/edit/"+example.Doc, strings.NewReader(payload))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var reply struct {
		PublishedAt float64
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /edit/%s = %d %s, want 200", example.Doc, rec.Code, rec.Body)
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &reply); err != nil {
		t.Fatal(err)
	}
	if reply.PublishedAt != 1234.567 {
		t.Errorf("publishedAt = %v, want 1234.567", reply.PublishedAt)
	}
	if want := []message{{example.Edit, payload}}; !slices.Equal(pub.published, want) || len(pub.retained) != 0 {
		t.Errorf("published %v and retained %v, want %v without retention", pub.published, pub.retained, want)
	}
}

func TestPostEditRejectsInvalidMQTTTopics(t *testing.T) {
	h, pub := launcher(t)
	for _, path := range []string{"/edit/", "/edit/aop/+/doc", "/edit/aop/%23/doc", "/edit/aop/%00/doc", "/edit/aop/%FF/doc", "/edit/" + strings.Repeat("a", 65535)} {
		if rec := do(h, http.MethodPost, path); rec.Code != http.StatusBadRequest {
			t.Errorf("POST invalid topic (path length %d) = %d, want 400", len(path), rec.Code)
		}
	}
	if len(pub.published) != 0 || len(pub.retained) != 0 {
		t.Error("published a command for an invalid MQTT topic")
	}
}

func TestLaunchRefusesAFolderWithoutMainNCL(t *testing.T) {
	root := t.TempDir()
	bundle(t, root, "notabundle", "readme.txt", "x")
	h, pub := launcher(t, root)

	for _, app := range []string{"notabundle", "missing"} {
		if rec := do(h, http.MethodPost, "/launch/"+app); rec.Code != http.StatusNotFound {
			t.Errorf("POST /launch/%s = %d, want 404", app, rec.Code)
		}
	}
	if len(pub.retained) != 0 {
		t.Errorf("retained %v, want nothing", pub.retained)
	}
}

func TestClearRetainsAnEmptyCurrentApp(t *testing.T) {
	root := t.TempDir()
	bundle(t, root, example.App, "main.ncl", "<ncl/>")
	h, pub := launcher(t, root)
	do(h, http.MethodPost, "/launch/"+example.App)
	pub.retained = nil

	if rec := do(h, http.MethodPost, "/clear"); rec.Code != http.StatusOK {
		t.Fatalf("POST /clear = %d, want 200", rec.Code)
	}
	if want := []message{{example.CurrentApp, ""}}; !slices.Equal(pub.retained, want) {
		t.Errorf("retained %v, want %v", pub.retained, want)
	}
}

func TestAppsListsEveryBundleOnceFirstRootFirst(t *testing.T) {
	apps, e2e := t.TempDir(), t.TempDir()
	bundle(t, apps, "demo", "main.ncl", "<ncl/>")
	bundle(t, apps, "notabundle", "readme.txt", "x")
	bundle(t, e2e, "focus", "main.ncl", "<ncl/>")
	bundle(t, e2e, "demo", "main.ncl", "<ncl/>")
	h, _ := launcher(t, apps, e2e)

	rec := do(h, http.MethodGet, "/apps.json")
	var got []struct{ ID, Path string }
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode %q: %v", rec.Body, err)
	}
	want := []struct{ ID, Path string }{
		{"demo", "http://launcher:7858/apps/demo"},
		{"focus", "http://launcher:7858/apps/focus"},
	}
	if !slices.Equal(got, want) {
		t.Errorf("/apps.json = %v, want %v", got, want)
	}
}

func TestBundlesComeFromTheFirstRootHoldingTheApp(t *testing.T) {
	apps, e2e := t.TempDir(), t.TempDir()
	bundle(t, apps, "demo", "main.ncl", `<ncl id="demo"/>`)
	bundle(t, e2e, "demo", "main.ncl", `<ncl id="shadowed"/>`)
	bundle(t, e2e, "demo", "media/only-shadowed.txt", "x")
	bundle(t, e2e, "focus", "media/caption.txt", "hi")
	bundle(t, e2e, "focus", "main.ncl", `<ncl id="focus"/>`)
	h, _ := launcher(t, apps, e2e)

	cases := []struct {
		url  string
		code int
		body string
	}{
		{"/apps/demo/main.ncl", http.StatusOK, `<ncl id="demo"/>`},
		{"/apps/focus/media/caption.txt", http.StatusOK, "hi"},
		{"/apps/demo/media/only-shadowed.txt", http.StatusNotFound, ""},
	}
	for _, c := range cases {
		rec := do(h, http.MethodGet, c.url)
		if rec.Code != c.code || (c.body != "" && rec.Body.String() != c.body) {
			t.Errorf("GET %s = %d %q, want %d %q", c.url, rec.Code, rec.Body, c.code, c.body)
		}
	}
}

func TestBundlesAreNeverCachedAndReadableFromThePlayersOrigin(t *testing.T) {
	root := t.TempDir()
	bundle(t, root, "demo", "main.ncl", "<ncl/>")
	h, _ := launcher(t, root)

	for _, url := range []string{"/apps/demo/main.ncl", "/apps.json"} {
		rec := do(h, http.MethodGet, url)
		if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "*" {
			t.Errorf("GET %s: Access-Control-Allow-Origin = %q, want *", url, got)
		}
	}
	if got := do(h, http.MethodGet, "/apps/demo/main.ncl").Header().Get("Cache-Control"); got != "no-cache" {
		t.Errorf("Cache-Control = %q, want no-cache", got)
	}
}

func TestThePageListsTheAppsAndTheCurrentOne(t *testing.T) {
	root := t.TempDir()
	bundle(t, root, "demo", "main.ncl", "<ncl/>")
	bundle(t, root, "quiz", "main.ncl", "<ncl/>")
	h, _ := launcher(t, root)

	req := httptest.NewRequest(http.MethodPost, "/launch/quiz", strings.NewReader(""))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/" {
		t.Fatalf("a Launch from the page = %d to %q, want 303 to /", rec.Code, rec.Header().Get("Location"))
	}

	page := do(h, http.MethodGet, "/").Body.String()
	for _, want := range []string{`action="/launch/demo"`, `action="/launch/quiz"`, `action="/clear"`, `<output id="current">quiz</output>`} {
		if !strings.Contains(page, want) {
			t.Errorf("the page lacks %s:\n%s", want, page)
		}
	}
}
