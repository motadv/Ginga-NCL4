package main

import (
	"context"
	"reflect"
	"testing"

	"ncl4/engine/shell"
	"ncl4/engine/shell/broker"
)

type fakeShell struct {
	chosen []shell.App
}

type fakeReceipt struct{}

type published struct {
	topic   string
	payload string
}

type fakePublisher struct {
	log []published
}

type fakeStore struct {
	fields map[string]string
	nodes  map[string]string
}

func (s *fakeShell) Choose(app shell.App) bool {
	s.chosen = append(s.chosen, app)
	return true
}

func (fakeReceipt) Wait() bool   { return true }
func (fakeReceipt) Error() error { return nil }

func (p *fakePublisher) Publish(topic string, payload []byte, retain bool, qos byte) broker.Receipt {
	p.log = append(p.log, published{topic, string(payload)})
	return fakeReceipt{}
}

func (s *fakeStore) CurrentApp(ctx context.Context) (map[string]string, error) {
	return s.fields, nil
}

func (s *fakeStore) WriteDocNodes(ctx context.Context, service string, app string, nodes []byte) error {
	s.nodes[service+" "+app] = string(nodes)
	return nil
}

func (s *fakeStore) RemoveDocNodes(ctx context.Context, service string, app string) error {
	delete(s.nodes, service+" "+app)
	return nil
}

func (s *fakeStore) ClearDocNodes(ctx context.Context) error {
	s.nodes = map[string]string{}
	return nil
}

func nclApp(service, id, entryPoint string) map[string]string {
	return map[string]string{
		"serviceContextId": service,
		"appId":            id,
		"origin":           "http://ctx-0123456789abcdef.apps.localhost:8081",
		"appType":          "TV30-Ginga-NCL",
		"entryPointUrl":    entryPoint,
	}
}

func newTestFollower() (*follower, *fakeShell, *fakePublisher, *fakeStore) {
	sh, publisher, store := &fakeShell{}, &fakePublisher{}, &fakeStore{nodes: map[string]string{}}
	return newFollower(sh, publisher, store, shell.App{ExpectPlayer: true}), sh, publisher, store
}

func TestAnNclApplicationIsChosenAndPublishedForThePlayer(t *testing.T) {
	f, sh, publisher, store := newTestFollower()
	store.fields = nclApp("svc", "app", "http://ctx.apps.localhost:8081/app.pkg/entry.ncl")
	f.apply(context.Background())
	want := shell.App{Service: "svc", ID: "app", Location: "http://ctx.apps.localhost:8081/app.pkg/",
		Main: "entry.ncl", ExpectPlayer: true}
	if len(sh.chosen) != 1 || !reflect.DeepEqual(sh.chosen[0], want) {
		t.Fatalf("chosen %+v, want %+v", sh.chosen, want)
	}
	log := []published{
		{broker.AppPathTopic("svc", "app"), "http://ctx.apps.localhost:8081/app.pkg/"},
		{broker.CurrentAppTopic("svc"), "app"},
	}
	if !reflect.DeepEqual(publisher.log, log) {
		t.Fatalf("published %+v", publisher.log)
	}
}

func TestTheSameApplicationIsNotChosenAgain(t *testing.T) {
	f, sh, _, store := newTestFollower()
	store.fields = nclApp("svc", "app", "http://ctx.apps.localhost:8081/main.ncl")
	f.apply(context.Background())
	f.apply(context.Background())
	if len(sh.chosen) != 1 {
		t.Fatalf("chosen %d times", len(sh.chosen))
	}
}

func TestAnotherServiceClearsThePreviousOne(t *testing.T) {
	f, sh, publisher, store := newTestFollower()
	store.fields = nclApp("svc", "app", "http://ctx.apps.localhost:8081/main.ncl")
	f.apply(context.Background())
	publisher.log = nil
	store.fields = nclApp("other", "next", "http://ctx2.apps.localhost:8081/main.ncl")
	f.apply(context.Background())
	log := []published{
		{broker.AppPathTopic("svc", "app"), ""},
		{broker.CurrentAppTopic("svc"), ""},
		{broker.AppPathTopic("other", "next"), "http://ctx2.apps.localhost:8081/"},
		{broker.CurrentAppTopic("other"), "next"},
	}
	if !reflect.DeepEqual(publisher.log, log) {
		t.Fatalf("published %+v", publisher.log)
	}
	if last := sh.chosen[len(sh.chosen)-1]; last.Service != "other" || last.ID != "next" {
		t.Fatalf("chosen %+v", last)
	}
}

func TestTheEndOrAnotherTypeClearsTheApplication(t *testing.T) {
	for name, fields := range map[string]map[string]string{
		"no application": {},
		"HTML5":          {"serviceContextId": "svc", "appId": "web", "appType": "TV30-Ginga-HTML5", "entryPointUrl": "http://ctx/index.html"},
		"relative URL":   nclApp("svc", "app", "main.ncl"),
	} {
		t.Run(name, func(t *testing.T) {
			f, sh, publisher, store := newTestFollower()
			store.fields = nclApp("svc", "app", "http://ctx.apps.localhost:8081/main.ncl")
			f.apply(context.Background())
			publisher.log = nil
			store.fields = fields
			f.apply(context.Background())
			log := []published{
				{broker.AppPathTopic("svc", "app"), ""},
				{broker.CurrentAppTopic("svc"), ""},
			}
			if !reflect.DeepEqual(publisher.log, log) {
				t.Fatalf("published %+v", publisher.log)
			}
			if last := sh.chosen[len(sh.chosen)-1]; last.ID != "" {
				t.Fatalf("chosen %+v", last)
			}
		})
	}
}

func TestABackLeftToThePlatformAsksTheEndOfTheApplication(t *testing.T) {
	f, _, publisher, _ := newTestFollower()
	f.backLeft("svc", "app")
	want := []published{{tv30EndRequestTopic, `{"serviceContextId":"svc","appId":"app"}`}}
	if !reflect.DeepEqual(publisher.log, want) {
		t.Fatalf("published %+v", publisher.log)
	}
}

const inventory = `[{"id":"nclExample","type":"body"},` +
	`{"id":"panel","type":"media","mime":"image/svg+xml","src":"http://ctx.example/media/panel.svg"},` +
	`{"id":"tablet","type":"media","mime":"video/mp4","src":"http://ctx.example/media/v.mp4","device":"phones(1)","deviceId":"d1"},` +
	`{"id":"menu","type":"switch"}]`

func TestTheInventoryOfTheRunningApplicationIsKeptAsItsNodes(t *testing.T) {
	f, _, _, store := newTestFollower()
	store.fields = nclApp("svc-a", "app-1", "http://ctx.example/app.pkg/main.ncl")
	f.apply(context.Background())
	f.keep(context.Background(), publication{broker.ForApp("svc-a", "app-1").NodesTopic(), []byte(inventory)})

	want := `[{"id":"nclExample","type":"context"},` +
		`{"id":"panel","type":"media","mimeType":"image/svg+xml","src":"http://ctx.example/media/panel.svg"},` +
		`{"id":"tablet","type":"media","mimeType":"video/mp4","src":"http://ctx.example/media/v.mp4","device":"phones(1)","deviceId":"d1"},` +
		`{"id":"menu","type":"switch"}]`
	if got := store.nodes["svc-a app-1"]; got != want {
		t.Fatalf("nodes = %s, want %s", got, want)
	}
}

func TestTheInventoryOfAnotherApplicationIsLeftOut(t *testing.T) {
	f, _, _, store := newTestFollower()
	f.keep(context.Background(), publication{broker.ForApp("svc-a", "app-1").NodesTopic(), []byte(inventory)})
	store.fields = nclApp("svc-a", "app-1", "http://ctx.example/app.pkg/main.ncl")
	f.apply(context.Background())
	f.keep(context.Background(), publication{broker.ForApp("svc-a", "app-2").NodesTopic(), []byte(inventory)})

	if len(store.nodes) != 0 {
		t.Fatalf("nodes = %v, want none", store.nodes)
	}
}

func TestAnEmptyInventoryOrTheEndRemovesTheNodes(t *testing.T) {
	topic := broker.ForApp("svc-a", "app-1").NodesTopic()
	for name, end := range map[string]func(*follower, *fakeStore){
		"empty inventory": func(f *follower, _ *fakeStore) {
			f.keep(context.Background(), publication{topic, nil})
		},
		"end of the application": func(f *follower, store *fakeStore) {
			store.fields = map[string]string{}
			f.apply(context.Background())
		},
		"another application": func(f *follower, store *fakeStore) {
			store.fields = nclApp("svc-a", "app-2", "http://ctx.example/app.pkg/main.ncl")
			f.apply(context.Background())
		},
	} {
		t.Run(name, func(t *testing.T) {
			f, _, _, store := newTestFollower()
			store.fields = nclApp("svc-a", "app-1", "http://ctx.example/app.pkg/main.ncl")
			f.apply(context.Background())
			f.keep(context.Background(), publication{topic, []byte(inventory)})
			end(f, store)
			if _, ok := store.nodes["svc-a app-1"]; ok {
				t.Fatalf("nodes of app-1 kept: %v", store.nodes)
			}
		})
	}
}
