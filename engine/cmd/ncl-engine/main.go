package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"ncl4/engine/config"
	"ncl4/engine/shell"
	"ncl4/engine/shell/broker"
)

func main() {
	logLevel := flag.String("log-level", "", config.LogLevelUsage)
	flag.Parse()
	level, err := config.LogLevel(*logLevel, os.LookupEnv)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level})))

	cfg, err := config.Resolve("config.yaml")
	if err != nil {
		fatal("Failed to load config: %v", err)
	}

	if cfg.PublishMetrics {
		serveTrace()
	}

	mqttBroker, err := broker.NewMqttClient(cfg.Broker.URL, cfg.Broker.ClientID)
	if err != nil {
		fatal("Failed to start MQTT broker: %v", err)
	}

	switch {
	case cfg.TV30:
		runTV30(cfg, mqttBroker)
	case cfg.Dynamic:
		runDynamic(cfg, mqttBroker)
	default:
		runStatic(cfg, mqttBroker)
	}

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh
	slog.Info("Terminating NCL Engine.")
}

func fatal(format string, args ...any) {
	slog.Error(fmt.Sprintf(format, args...))
	os.Exit(1)
}

func runStatic(cfg *config.Config, mqttBroker *broker.MqttClient) {
	bundleDir, mainPath := filepath.Split(cfg.NCL.Filepath)
	app := appOf(cfg)
	app.Location, app.Main, app.ID = bundleDir, mainPath, cfg.App.AppId
	sh := shell.New(mqttBroker, cfg.PublishMetrics)
	diagnostics, err := sh.Load(app)
	shell.LogDiagnostics(diagnostics)
	if err != nil {
		fatal("%v", shell.LoadError(mainPath, err))
	}
	slog.Info(fmt.Sprintf("Document ready → %s", cfg.NCL.Filepath))

	topics := sh.Topics(app.Service, app.ID)
	mqttBroker.OnArrival(func(topic string, payload []byte) { sh.Arrive(topics.Decode(topic, payload)) })
	for _, t := range topics.InboundPatterns() {
		if err := mqttBroker.Subscribe(t); err != nil {
			fatal("Error subscribing to %s: %v", t, err)
		}
	}
	sh.Start()
}

func runDynamic(cfg *config.Config, mqttBroker *broker.MqttClient) {
	sh := shell.New(mqttBroker, cfg.PublishMetrics)
	sh.Start()
	if err := sh.Follow(mqttBroker, appOf(cfg)); err != nil {
		fatal("%v", err)
	}
}

func runTV30(cfg *config.Config, mqttBroker *broker.MqttClient) {
	store, err := newRedisStore(cfg.RedisURL)
	if err != nil {
		fatal("%v", err)
	}
	if err := store.ClearDocNodes(context.Background()); err != nil {
		fatal("Nodes of the documents not cleared: %v", err)
	}
	sh := shell.New(mqttBroker, cfg.PublishMetrics)
	follower := newFollower(sh, mqttBroker, store, appOf(cfg))
	sh.WithUnhandledBack(follower.backLeft)
	sh.Start()
	if err := sh.Supervise(mqttBroker, appOf(cfg)); err != nil {
		fatal("%v", err)
	}
	notices, err := broker.NewMqttClient(cfg.Broker.URL, cfg.Broker.ClientID+"-lifecycle")
	if err != nil {
		fatal("Failed to start MQTT broker: %v", err)
	}
	editor := newStoredEditor(mqttBroker)
	notices.OnArrival(func(topic string, payload []byte) {
		if !editor.arrive(topic, payload) {
			follower.arrive(topic, payload)
		}
	})
	go follower.run(context.Background())
	go editor.run(context.Background())
	for _, topic := range []string{tv30NoticeTopic, tv30DocNodesFilter, tv30StoredEditFilter} {
		if err := notices.Subscribe(topic); err != nil {
			fatal("Error subscribing to %s: %v", topic, err)
		}
	}
}

func appOf(cfg *config.Config) shell.App {
	return shell.App{Service: cfg.App.ServiceId, ExpectPlayer: cfg.ExpectPlayer, ScriptDeadline: cfg.ScriptDeadline}
}
