package env

import (
	"os"
	"path/filepath"
	"strconv"
	"time"
)

const (
	VarApp            = "APP"
	VarServiceID      = "SERVICE_ID"
	VarAppID          = "APP_ID"
	VarBrokerURL      = "BROKER_URL"
	VarClientID       = "BROKER_CLIENT_ID"
	VarAppsDir        = "APPS_DIR"
	VarLifecycle      = "NCL_LIFECYCLE"
	VarMetrics        = "NCL_METRICS"
	VarPlayer         = "NCL_PLAYER"
	VarScriptDeadline = "NCL_SCRIPT_DEADLINE_MS"
	VarRedisURL       = "REDIS_URL"
)

const LifecycleDynamic = "dynamic"

// LifecycleTV30 follows the running application of the TV 3.0 testbed.
const LifecycleTV30 = "tv30"

const MetricsOn = "1"

const PlayerExpected = "expected"

const DocumentName = "main.ncl"

type LookupFunc func(key string) (string, bool)

type Defaults struct {
	App       string
	ServiceID string
	AppID     string
	BrokerURL string
	ClientID  string
	AppsDir   string
}

var Standard = Defaults{
	App:       "demo",
	ServiceID: "tv-service-01",
	AppID:     "app-video-01",
	BrokerURL: "tcp://localhost:7856",
	ClientID:  "ncl_engine",
	AppsDir:   "../ncl-applications",
}

type Engine struct {
	DocumentPath   string
	BrokerURL      string
	ClientID       string
	ServiceID      string
	AppID          string
	Dynamic        bool
	TV30           bool
	RedisURL       string
	PublishMetrics bool
	ExpectPlayer   bool
	ScriptDeadline time.Duration
}

type Resolved struct {
	App    string
	Engine Engine
}

func Resolve(lookup LookupFunc, d Defaults) Resolved {
	value := func(key, fallback string) string {
		if v, ok := lookup(key); ok && v != "" {
			return v
		}
		return fallback
	}

	app := value(VarApp, d.App)

	return Resolved{
		App: app,
		Engine: Engine{
			DocumentPath:   filepath.Join(value(VarAppsDir, d.AppsDir), app, DocumentName),
			BrokerURL:      value(VarBrokerURL, d.BrokerURL),
			ClientID:       value(VarClientID, d.ClientID),
			ServiceID:      value(VarServiceID, d.ServiceID),
			AppID:          value(VarAppID, d.AppID),
			Dynamic:        value(VarLifecycle, "") == LifecycleDynamic,
			TV30:           value(VarLifecycle, "") == LifecycleTV30,
			RedisURL:       value(VarRedisURL, ""),
			PublishMetrics: value(VarMetrics, "") == MetricsOn,
			ExpectPlayer:   value(VarPlayer, "") == PlayerExpected,
			ScriptDeadline: milliseconds(value(VarScriptDeadline, "")),
		},
	}
}

func milliseconds(v string) time.Duration {
	ms, err := strconv.Atoi(v)
	if err != nil || ms <= 0 {
		return 0
	}
	return time.Duration(ms) * time.Millisecond
}

func ResolveOS(d Defaults) Resolved {
	return Resolve(os.LookupEnv, d)
}
