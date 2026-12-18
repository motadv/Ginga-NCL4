package main

// The tv30 lifecycle follows the running broadcaster application of the
// TV 3.0 testbed: each notice of its application lifecycle manager is the
// cue to read the running application from Redis. An NCL application runs
// in the engine, which publishes it as currentApp and path for the Player.

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/url"
	"path"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"

	"ncl4/engine/shell"
	"ncl4/engine/shell/broker"
)

// chooser is the part of the engine Shell the follower drives.
type chooser interface {
	Choose(app shell.App) bool
}

// publisher publishes on the broker.
type publisher interface {
	Publish(topic string, payload []byte, retain bool, qos byte) broker.Receipt
}

// store reads the fields of the running application; none when no
// broadcaster application runs.
type store interface {
	CurrentApp(ctx context.Context) (map[string]string, error)
}

// follower keeps the NCL application it gave to the Shell.
type follower struct {
	shell     chooser
	publisher publisher
	store     store
	template  shell.App
	running   application
	notices   chan struct{}
}

// redisStore is the store of the testbed.
type redisStore struct {
	client *redis.Client
}

// The request to end the running application.
type endRequest struct {
	ServiceContextID string `json:"serviceContextId"`
	AppID            string `json:"appId"`
}

// An NCL application: its service, its appId, the folder of its main
// document and the name of that document. The zero value is none.
type application struct {
	service  string
	id       string
	location string
	main     string
}

// tv30EndRequestTopic is where the platform hears a request to end the
// running application.
const tv30EndRequestTopic = "aop/application-lifecycle-manager/end-request"

// tv30NoticeTopic is where the application lifecycle manager of the testbed
// announces each change of the running application.
const tv30NoticeTopic = "aop/application-lifecycle-manager/graphics-application"

const (
	currentAppKey = "session:current-app"
	nclAppType    = "TV30-Ginga-NCL"
	retainedQoS   = 1
	eventQoS      = 1
	pingTimeout   = 5 * time.Second
)

// newFollower gives a follower that runs no application; template carries the
// settings of every App it gives to the Shell.
func newFollower(sh chooser, pub publisher, st store, template shell.App) *follower {
	return &follower{
		shell:     sh,
		publisher: pub,
		store:     st,
		template:  template,
		notices:   make(chan struct{}, 1),
	}
}

// newRedisStore gives the store of the Redis at rawURL, checked with a PING.
func newRedisStore(rawURL string) (*redisStore, error) {
	options, err := redis.ParseURL(rawURL)
	if err != nil {
		return nil, fmt.Errorf("REDIS_URL %q: %w", rawURL, err)
	}
	client := redis.NewClient(options)
	ctx, cancel := context.WithTimeout(context.Background(), pingTimeout)
	defer cancel()
	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("Redis at %q: %w", rawURL, err)
	}
	return &redisStore{client: client}, nil
}

// CurrentApp reads the hash of the running application.
func (r *redisStore) CurrentApp(ctx context.Context) (map[string]string, error) {
	return r.client.HGetAll(ctx, currentAppKey).Result()
}

// notice takes a message of tv30NoticeTopic: run reads the running application
// once for any number of notices waiting.
func (f *follower) notice(topic string, payload []byte) {
	select {
	case f.notices <- struct{}{}:
	default:
	}
}

// run applies each notice until ctx ends.
func (f *follower) run(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-f.notices:
			f.apply(ctx)
		}
	}
}

// The Shell runs the NCL application of the store, or none; the previous
// one is cleared from currentApp and path before the next is published.
func (f *follower) apply(ctx context.Context) {
	fields, err := f.store.CurrentApp(ctx)
	if err != nil {
		slog.Error("Running application not read", "key", currentAppKey, "error", err)
		return
	}
	next := applicationOf(fields)
	if next == f.running {
		return
	}
	previous := f.running
	f.running = next
	if previous.id != "" {
		f.publish(broker.AppPathTopic(previous.service, previous.id), "")
		if previous.service != next.service {
			f.publish(broker.CurrentAppTopic(previous.service), "")
		}
	}
	app := f.template
	app.Service, app.ID, app.Location, app.Main = next.service, next.id, next.location, next.main
	f.shell.Choose(app)
	if next.id != "" {
		slog.Info("NCL application chosen", "service", next.service, "app", next.id,
			"location", next.location, "main", next.main)
		f.publish(broker.AppPathTopic(next.service, next.id), next.location)
		f.publish(broker.CurrentAppTopic(next.service), next.id)
	}
}

// backLeft asks the platform to end the application that left a BACK to it,
// as the platform does with a Back an application does not cancel.
func (f *follower) backLeft(service string, app string) {
	request, err := json.Marshal(endRequest{ServiceContextID: service, AppID: app})
	if err != nil {
		slog.Error("End request not encoded", "error", err)
		return
	}
	receipt := f.publisher.Publish(tv30EndRequestTopic, request, false, eventQoS)
	if receipt.Wait() && receipt.Error() != nil {
		slog.Error("Publish", "topic", tv30EndRequestTopic, "error", receipt.Error())
	}
}

func (f *follower) publish(topic string, payload string) {
	receipt := f.publisher.Publish(topic, []byte(payload), true, retainedQoS)
	if receipt.Wait() && receipt.Error() != nil {
		slog.Error("Publish", "topic", topic, "error", receipt.Error())
	}
}

// The NCL application of the fields of the running application; none for
// no application, an application of another type or an entry point that is
// not an absolute URL.
func applicationOf(fields map[string]string) application {
	if fields["appType"] != nclAppType {
		return application{}
	}
	entryPoint, err := url.Parse(fields["entryPointUrl"])
	if err != nil || !entryPoint.IsAbs() || entryPoint.Path == "" {
		slog.Error("NCL application not run: its entry point is not an absolute URL",
			"app", fields["appId"], "entryPointUrl", fields["entryPointUrl"])
		return application{}
	}
	main := path.Base(entryPoint.Path)
	folder := path.Dir(entryPoint.Path)
	if !strings.HasSuffix(folder, "/") {
		folder += "/"
	}
	location := url.URL{Scheme: entryPoint.Scheme, Host: entryPoint.Host, Path: folder}
	return application{
		service:  fields["serviceContextId"],
		id:       fields["appId"],
		location: location.String(),
		main:     main,
	}
}
