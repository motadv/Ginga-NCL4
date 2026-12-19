package env

import (
	"testing"
	"time"
)

func fixedEnv(vars map[string]string) LookupFunc {
	return func(key string) (string, bool) {
		v, ok := vars[key]
		return v, ok
	}
}

var testDefaults = Defaults{
	App:       "fallback-app",
	ServiceID: "fallback-service",
	AppID:     "fallback-appid",
	BrokerURL: "tcp://fallback:1883",
	ClientID:  "fallback-client",
	AppsDir:   "/fallback/apps",
}

func TestResolve(t *testing.T) {
	tests := []struct {
		name string
		vars map[string]string
		want Resolved
	}{
		{
			name: "empty env falls back to the supplied defaults",
			vars: map[string]string{},
			want: Resolved{
				App: "fallback-app",
				Engine: Engine{
					DocumentPath: "/fallback/apps/fallback-app/main.ncl",
					BrokerURL:    "tcp://fallback:1883",
					ClientID:     "fallback-client",
					ServiceID:    "fallback-service",
					AppID:        "fallback-appid",
				},
			},
		},
		{
			name: "APP alone moves the engine document",
			vars: map[string]string{"APP": "quiz"},
			want: Resolved{
				App: "quiz",
				Engine: Engine{
					DocumentPath: "/fallback/apps/quiz/main.ncl",
					BrokerURL:    "tcp://fallback:1883",
					ClientID:     "fallback-client",
					ServiceID:    "fallback-service",
					AppID:        "fallback-appid",
				},
			},
		},
		{
			name: "the wire-contract identifiers reach the engine",
			vars: map[string]string{
				"SERVICE_ID": "tv-service-42",
				"APP_ID":     "app-quiz-42",
			},
			want: Resolved{
				App: "fallback-app",
				Engine: Engine{
					DocumentPath: "/fallback/apps/fallback-app/main.ncl",
					BrokerURL:    "tcp://fallback:1883",
					ClientID:     "fallback-client",
					ServiceID:    "tv-service-42",
					AppID:        "app-quiz-42",
				},
			},
		},
		{
			name: "a compose .env overrides every field",
			vars: map[string]string{
				"APP":              "demo",
				"SERVICE_ID":       "tv-service-01",
				"APP_ID":           "app-video-01",
				"BROKER_URL":       "tcp://broker:7856",
				"BROKER_CLIENT_ID": "ncl_engine",
				"APPS_DIR":         "/srv/ncl-applications",
			},
			want: Resolved{
				App: "demo",
				Engine: Engine{
					DocumentPath: "/srv/ncl-applications/demo/main.ncl",
					BrokerURL:    "tcp://broker:7856",
					ClientID:     "ncl_engine",
					ServiceID:    "tv-service-01",
					AppID:        "app-video-01",
				},
			},
		},
		{
			name: "a variable present but blank is treated as unset",
			vars: map[string]string{"APP": "", "SERVICE_ID": ""},
			want: Resolved{
				App: "fallback-app",
				Engine: Engine{
					DocumentPath: "/fallback/apps/fallback-app/main.ncl",
					BrokerURL:    "tcp://fallback:1883",
					ClientID:     "fallback-client",
					ServiceID:    "fallback-service",
					AppID:        "fallback-appid",
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Resolve(fixedEnv(tt.vars), testDefaults)
			if got != tt.want {
				t.Errorf("Resolve() =\n\t%+v\nwant\n\t%+v", got, tt.want)
			}
		})
	}
}

func TestStandard(t *testing.T) {
	r := Resolve(fixedEnv(nil), Standard)

	if r.App != "demo" {
		t.Errorf("Standard app = %q, want %q", r.App, "demo")
	}
	if r.Engine.ServiceID != "tv-service-01" || r.Engine.AppID != "app-video-01" {
		t.Errorf("Standard identifiers = %q/%q, want tv-service-01/app-video-01", r.Engine.ServiceID, r.Engine.AppID)
	}
}

func TestResolve_MetricsOnlyWithMetricsOne(t *testing.T) {
	for value, want := range map[string]bool{"1": true, "": false, "0": false, "true": false} {
		r := Resolve(fixedEnv(map[string]string{VarMetrics: value}), testDefaults)
		if r.Engine.PublishMetrics != want {
			t.Errorf("NCL_METRICS=%q: PublishMetrics = %v, want %v", value, r.Engine.PublishMetrics, want)
		}
	}
}

func TestResolve_PlayerExpectedOnlyWhenSet(t *testing.T) {
	for value, want := range map[string]bool{"expected": true, "none": false, "": false, "1": false} {
		r := Resolve(fixedEnv(map[string]string{VarPlayer: value}), testDefaults)
		if r.Engine.ExpectPlayer != want {
			t.Errorf("NCL_PLAYER=%q: ExpectPlayer = %v, want %v", value, r.Engine.ExpectPlayer, want)
		}
	}
}

func TestResolve_ScriptDeadlineInMilliseconds(t *testing.T) {
	for value, want := range map[string]time.Duration{"250": 250 * time.Millisecond, "": 0, "0": 0, "-5": 0, "fast": 0} {
		r := Resolve(fixedEnv(map[string]string{VarScriptDeadline: value}), testDefaults)
		if r.Engine.ScriptDeadline != want {
			t.Errorf("NCL_SCRIPT_DEADLINE_MS=%q: ScriptDeadline = %v, want %v", value, r.Engine.ScriptDeadline, want)
		}
	}
}

func TestResolve_TV30LifecycleWithItsRedis(t *testing.T) {
	vars := map[string]string{VarLifecycle: "tv30", VarRedisURL: "redis://redis:6379"}
	r := Resolve(fixedEnv(vars), testDefaults)
	if !r.Engine.TV30 || r.Engine.Dynamic || r.Engine.RedisURL != "redis://redis:6379" {
		t.Errorf("NCL_LIFECYCLE=tv30: TV30 = %v, Dynamic = %v, RedisURL = %q", r.Engine.TV30, r.Engine.Dynamic, r.Engine.RedisURL)
	}
	if Resolve(fixedEnv(map[string]string{VarLifecycle: "dynamic"}), testDefaults).Engine.TV30 {
		t.Error("NCL_LIFECYCLE=dynamic gave TV30")
	}
}
