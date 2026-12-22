package shell_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"ncl4/engine/shell"
	mqttbroker "ncl4/engine/shell/broker"
)

type subscriptions struct {
	arrive     func(string, []byte)
	subscribed chan string
}

func (s *subscriptions) OnArrival(f func(string, []byte)) { s.arrive = f }
func (s *subscriptions) Subscribe(topic string) error     { s.subscribed <- topic; return nil }
func (*subscriptions) Unsubscribe(string) error           { return nil }

func (s *subscriptions) await(t *testing.T, topic string) {
	t.Helper()
	deadline := time.After(2 * time.Second)
	for {
		select {
		case got := <-s.subscribed:
			if got == topic {
				return
			}
		case <-deadline:
			t.Fatalf("did not subscribe to %s", topic)
		}
	}
}

func TestCurrentAppSwitchesWhileThePreviousBundleIsStillLoading(t *testing.T) {
	var start sync.Once
	fetching, release := make(chan struct{}), make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start.Do(func() { close(fetching) })
		<-release
		io.WriteString(w, focusDocument)
	}))
	defer server.Close()
	defer close(release)
	b := &broker{}
	sh := shell.New(b, false)
	sh.Start()
	defer sh.Stop()
	subs := &subscriptions{subscribed: make(chan string, 32)}
	if err := sh.Follow(subs, shell.App{Service: "svc"}); err != nil {
		t.Fatal(err)
	}
	current := mqttbroker.CurrentAppTopic("svc")
	previousPath := mqttbroker.AppPathTopic("svc", "previous")
	subs.arrive(current, []byte("previous"))
	subs.await(t, previousPath)
	subs.arrive(previousPath, []byte(server.URL))
	select {
	case <-fetching:
	case <-time.After(2 * time.Second):
		t.Fatal("previous bundle did not start loading")
	}
	subs.arrive(current, []byte("next"))
	subs.await(t, mqttbroker.AppPathTopic("svc", "next"))
}

func TestAnAppClearedAndSelectedAgainHearsTheConnectedPlayersDisplayRecordAgain(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, focusDocument)
	}))
	defer server.Close()
	sh := shell.New(&broker{}, false)
	sh.Start()
	defer sh.Stop()
	subs := &subscriptions{subscribed: make(chan string, 64)}
	if err := sh.Follow(subs, shell.App{Service: "svc"}); err != nil {
		t.Fatal(err)
	}
	current, path := mqttbroker.CurrentAppTopic("svc"), mqttbroker.AppPathTopic("svc", "app")
	displays := mqttbroker.ForApp("svc", "app").DisplayPattern()
	for range 2 {
		subs.arrive(current, []byte("app"))
		subs.await(t, path)
		subs.arrive(path, []byte(server.URL))
		subs.await(t, displays)
		subs.arrive(current, []byte(""))
	}
}

func TestChooseLoadsTheMainDocumentOfItsServiceAndReplacesIt(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/pkg/entry.ncl" {
			http.NotFound(w, r)
			return
		}
		io.WriteString(w, focusDocument)
	}))
	defer server.Close()
	sh := shell.New(&broker{}, false)
	sh.Start()
	defer sh.Stop()
	subs := &subscriptions{subscribed: make(chan string, 64)}
	if err := sh.Supervise(subs, shell.App{}); err != nil {
		t.Fatal(err)
	}
	for _, service := range []string{"svc", "other"} {
		sh.Choose(shell.App{Service: service, ID: "app", Location: server.URL + "/pkg/", Main: "entry.ncl"})
		subs.await(t, mqttbroker.ForApp(service, "app").DisplayPattern())
	}
}

const remoteDocument = `<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <body id="b">
    <port id="p" component="m"/>
    <media id="m" src="m.png"><property name="device" value="vr"/></media>
  </body>
</ncl>`

// A.3.20.4: the device list heard while the App is read reaches the Kernel before Run, so a node its port starts goes to the device.
func TestTheDeviceListHeardWhileLoadingIsThereWhenTheDocumentStarts(t *testing.T) {
	fetching, release := make(chan struct{}), make(chan struct{})
	var start sync.Once
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start.Do(func() { close(fetching) })
		<-release
		io.WriteString(w, remoteDocument)
	}))
	defer server.Close()
	released := sync.OnceFunc(func() { close(release) })
	defer released()
	b := &broker{}
	sh := shell.New(b, false)
	sh.Start()
	defer sh.Stop()
	subs := &subscriptions{subscribed: make(chan string, 64)}
	if err := sh.Follow(subs, shell.App{Service: "svc"}); err != nil {
		t.Fatal(err)
	}
	current, path := mqttbroker.CurrentAppTopic("svc"), mqttbroker.AppPathTopic("svc", "app")
	topics := mqttbroker.ForApp("svc", "app")
	subs.arrive(current, []byte("app"))
	subs.await(t, path)
	subs.arrive(path, []byte(server.URL))
	subs.await(t, topics.DevicesPattern())
	<-fetching
	subs.arrive(topics.DevicesTopic("vr"), []byte(`[{"id":"d1","supportedTypes":["image/png"]}]`))
	released()
	started := "aop/svc/app/doc/b/mRD00/preparationEvent/actionNotification"
	b.await(t, "the start of the copy", func(log []sent) bool {
		for _, s := range log {
			if s.topic == started {
				return true
			}
		}
		return false
	})
}

func TestTheEditTopicIsSubscribedBeforeTheOtherTopicsOfTheApp(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, focusDocument)
	}))
	defer server.Close()
	sh := shell.New(&broker{}, false)
	sh.Start()
	defer sh.Stop()
	subs := &subscriptions{subscribed: make(chan string, 64)}
	if err := sh.Supervise(subs, shell.App{}); err != nil {
		t.Fatal(err)
	}
	sh.Choose(shell.App{Service: "svc", ID: "app", Location: server.URL + "/", Main: "entry.ncl"})
	topics := mqttbroker.ForApp("svc", "app")
	subs.await(t, topics.DevicesPattern())
	select {
	case got := <-subs.subscribed:
		if got != topics.EditTopic() {
			t.Fatalf("subscribed to %s first, want %s", got, topics.EditTopic())
		}
	case <-time.After(2 * time.Second):
		t.Fatal("subscribed to nothing once the app was read")
	}
}
