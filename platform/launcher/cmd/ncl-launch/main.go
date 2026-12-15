package main

import (
	"crypto/rand"
	"encoding/hex"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"

	"ncl4/launcher/server"
)

const usage = `usage:
  ncl-launch serve               host the App bundles and publish which app is current
  ncl-launch <app>               launch an app through the running server
  ncl-launch --clear             clear the current app through the running server
  ncl-launch edit <doc> <file>   publish an editing command through the running server`

func main() {
	if len(os.Args) > 1 && os.Args[1] == "serve" {
		serve(os.Args[2:])
		return
	}
	fs := flag.NewFlagSet("ncl-launch", flag.ExitOnError)
	fs.Usage = func() { fmt.Fprintln(os.Stderr, usage) }
	clearApp := fs.Bool("clear", false, "clear the current app")
	launcherURL := fs.String("launcher", setting("LAUNCHER_URL", "http://localhost:7858"), "the running server's URL")
	_ = fs.Parse(os.Args[1:])
	switch {
	case *clearApp && fs.NArg() == 0:
		request(*launcherURL+"/clear", "", nil)
	case !*clearApp && fs.NArg() == 1:
		request(*launcherURL+"/launch/"+fs.Arg(0), "", nil)
	case !*clearApp && fs.NArg() == 3 && fs.Arg(0) == "edit":
		file, err := os.Open(fs.Arg(2))
		if err != nil {
			log.Fatalf("ncl-launch: %v", err)
		}
		defer file.Close()
		request(*launcherURL+"/edit/"+url.PathEscape(fs.Arg(1)), "application/json", file)
	default:
		fs.Usage()
		os.Exit(2)
	}
}

func serve(args []string) {
	fs := flag.NewFlagSet("ncl-launch serve", flag.ExitOnError)
	addr := fs.String("addr", setting("LAUNCHER_ADDR", ":7858"), "address to listen on")
	roots := fs.String("roots", setting("BUNDLE_ROOTS", "../../ncl-applications,../../e2e/bundles"), "comma-separated bundle roots; the first holding an app wins")
	brokerURL := fs.String("broker-url", setting("BROKER_URL", "tcp://localhost:7856"), "MQTT broker URL")
	serviceID := fs.String("service-id", setting("SERVICE_ID", "tv-service-01"), "wire-contract service identifier")
	engineBase := fs.String("engine-base-url", setting("ENGINE_BASE_URL", "http://localhost:7858/apps"), "the bundles' base URL as the Engine reaches it, written into path")
	app := fs.String("app", setting("APP", ""), "app to launch at start")
	_ = fs.Parse(args)

	l := server.New(server.Config{
		Roots:      strings.Split(*roots, ","),
		ServiceID:  *serviceID,
		EngineBase: *engineBase,
	}, connect(*brokerURL))
	if *app != "" {
		if err := l.Start(*app); err != nil {
			log.Printf("[ncl-launch] launching %q at start: %v", *app, err)
		}
	}
	log.Printf("[ncl-launch] serving %s on %s", *roots, *addr)
	log.Fatal(http.ListenAndServe(*addr, l))
}

type broker struct{ client mqtt.Client }

func connect(url string) broker {
	var nonce [4]byte
	_, _ = rand.Read(nonce[:])
	// Containers share PID 1, so use a random nonce so multiple Launchers never collide on the broker.
	clientID := fmt.Sprintf("ncl_launcher_%s", hex.EncodeToString(nonce[:]))
	opts := mqtt.NewClientOptions().AddBroker(url).SetClientID(clientID).
		SetConnectRetry(true).SetConnectRetryInterval(time.Second).SetAutoReconnect(true)
	client := mqtt.NewClient(opts)
	if tok := client.Connect(); tok.Wait() && tok.Error() != nil {
		log.Fatalf("[ncl-launch] broker %s: %v", url, tok.Error())
	}
	return broker{client}
}

func (b broker) Retain(topic, payload string) (time.Time, error) {
	return b.publish(topic, payload, true)
}

func (b broker) Publish(topic, payload string) (time.Time, error) {
	return b.publish(topic, payload, false)
}

func (b broker) publish(topic, payload string, retain bool) (time.Time, error) {
	at := time.Now()
	tok := b.client.Publish(topic, 1, retain, payload)
	if !tok.WaitTimeout(5 * time.Second) {
		return at, fmt.Errorf("broker did not acknowledge %s within 5 s", topic)
	}
	return at, tok.Error()
}

func request(url, contentType string, payload io.Reader) {
	res, err := http.Post(url, contentType, payload)
	if err != nil {
		log.Fatalf("ncl-launch: %v (is 'ncl-launch serve' running?)", err)
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(res.Body)
	if res.StatusCode != http.StatusOK {
		log.Fatalf("ncl-launch: %s: %s", res.Status, strings.TrimSpace(string(body)))
	}
	fmt.Print(string(body))
}

func setting(name, fallback string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return fallback
}
