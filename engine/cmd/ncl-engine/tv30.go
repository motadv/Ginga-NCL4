package main

// The tv30 lifecycle follows the running broadcaster application of the
// TV 3.0 testbed: each notice of its application lifecycle manager is the
// cue to read the running application from Redis. An NCL application runs
// in the engine, which publishes it as currentApp and path for the Player,
// and keeps its node inventory in Redis for the other parts of the
// testbed.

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

// store reads the fields of the running application, none when no
// broadcaster application runs, and keeps the node inventory of each NCL
// application.
type store interface {
	CurrentApp(ctx context.Context) (map[string]string, error)
	WriteDocNodes(ctx context.Context, service string, app string, nodes []byte) error
	RemoveDocNodes(ctx context.Context, service string, app string) error
	ClearDocNodes(ctx context.Context) error
}

// follower keeps the NCL application it gave to the Shell.
type follower struct {
	shell     chooser
	publisher publisher
	store     store
	template  shell.App
	running   application
	notices   chan struct{}
	inventory chan publication
}

// A message of the broker.
type publication struct {
	topic   string
	payload []byte
}

// An entry of the node inventory the engine publishes.
type inventoryEntry struct {
	ID       string `json:"id"`
	Type     string `json:"type"`
	MIME     string `json:"mime"`
	Src      string `json:"src"`
	Device   string `json:"device"`
	DeviceID string `json:"deviceId"`
}

// A node of the document as the testbed keeps it.
type docNode struct {
	ID       string `json:"id"`
	Type     string `json:"type"`
	MIMEType string `json:"mimeType,omitempty"`
	Src      string `json:"src,omitempty"`
	Device   string `json:"device,omitempty"`
	DeviceID string `json:"deviceId,omitempty"`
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

// tv30DocNodesFilter is every node inventory the engine publishes.
var tv30DocNodesFilter = broker.ForApp("+", "+").NodesTopic()

const (
	currentAppKey = "session:current-app"
	bodyType      = "body"
	contextType   = "context"
	inventorySize = 16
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
		inventory: make(chan publication, inventorySize),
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

// WriteDocNodes keeps the nodes of an application.
func (r *redisStore) WriteDocNodes(ctx context.Context, service string, app string, nodes []byte) error {
	return r.client.FCall(ctx, "tv30_doc_nodes_write", nil, service, app, nodes).Err()
}

// RemoveDocNodes removes the nodes of an application.
func (r *redisStore) RemoveDocNodes(ctx context.Context, service string, app string) error {
	return r.client.FCall(ctx, "tv30_doc_nodes_remove", nil, service, app).Err()
}

// ClearDocNodes removes the nodes of every application.
func (r *redisStore) ClearDocNodes(ctx context.Context) error {
	return r.client.FCall(ctx, "tv30_doc_nodes_clear", nil).Err()
}

// arrive takes a message of tv30NoticeTopic or of tv30DocNodesFilter, in the
// order of the broker.
func (f *follower) arrive(topic string, payload []byte) {
	if topic == tv30NoticeTopic {
		f.notice()
		return
	}
	f.inventory <- publication{topic: topic, payload: payload}
}

// notice makes run read the running application once for any number of
// notices waiting.
func (f *follower) notice() {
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
		case inventory := <-f.inventory:
			f.keep(ctx, inventory)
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
		f.removeNodes(ctx, previous)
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

// keep writes to the store the node inventory of the running application;
// an empty one removes its nodes, and that of another application is left
// out.
func (f *follower) keep(ctx context.Context, inventory publication) {
	running := f.running
	if running.id == "" || inventory.topic != broker.ForApp(running.service, running.id).NodesTopic() {
		return
	}
	if len(inventory.payload) == 0 {
		f.removeNodes(ctx, running)
		return
	}
	nodes, err := docNodesOf(inventory.payload)
	if err != nil {
		slog.Error("Node inventory not read", "topic", inventory.topic, "error", err)
		return
	}
	if err := f.store.WriteDocNodes(ctx, running.service, running.id, nodes); err != nil {
		slog.Error("Nodes of the document not written", "service", running.service, "app", running.id,
			"error", err)
	}
}

func (f *follower) removeNodes(ctx context.Context, app application) {
	if err := f.store.RemoveDocNodes(ctx, app.service, app.id); err != nil {
		slog.Error("Nodes of the document not removed", "service", app.service, "app", app.id, "error", err)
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
	location, main := splitEntryPoint(entryPoint)
	return application{
		service:  fields["serviceContextId"],
		id:       fields["appId"],
		location: location,
		main:     main,
	}
}

// The folder of the document at an entry point and the name of the document.
func splitEntryPoint(entryPoint *url.URL) (string, string) {
	folder := path.Dir(entryPoint.Path)
	if !strings.HasSuffix(folder, "/") {
		folder += "/"
	}
	location := url.URL{Scheme: entryPoint.Scheme, Host: entryPoint.Host, Path: folder}
	return location.String(), path.Base(entryPoint.Path)
}

// The nodes of the store from a node inventory of the engine: the body is a
// context node, and the media type is that of the media node (ABNT NBR
// 25608, C.6.4.8.3).
func docNodesOf(payload []byte) ([]byte, error) {
	var inventory []inventoryEntry
	if err := json.Unmarshal(payload, &inventory); err != nil {
		return nil, err
	}
	nodes := make([]docNode, len(inventory))
	for i, entry := range inventory {
		nodeType := entry.Type
		if nodeType == bodyType {
			nodeType = contextType
		}
		nodes[i] = docNode{ID: entry.ID, Type: nodeType, MIMEType: entry.MIME, Src: entry.Src, Device: entry.Device,
			DeviceID: entry.DeviceID}
	}
	return json.Marshal(nodes)
}
