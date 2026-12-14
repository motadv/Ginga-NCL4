package broker

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log/slog"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

func uniqueClientID(base string) string {
	var nonce [4]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return base
	}
	return base + "-" + hex.EncodeToString(nonce[:])
}

type MqttClient struct {
	client mqtt.Client
	arrive func(topic string, payload []byte)
}

func NewMqttClient(brokerURL, clientID string) (*MqttClient, error) {
	clientID = uniqueClientID(clientID)

	opts := mqtt.NewClientOptions()
	opts.AddBroker(brokerURL)
	opts.SetClientID(clientID)

	m := &MqttClient{}
	opts.SetDefaultPublishHandler(func(client mqtt.Client, msg mqtt.Message) {
		if m.arrive == nil {
			slog.Warn(fmt.Sprintf("[BROKER] Message received but no handler configured. Topic: %s | Msg: %s", msg.Topic(), msg.Payload()))
			return
		}
		m.arrive(msg.Topic(), msg.Payload())
	})

	client := mqtt.NewClient(opts)
	if token := client.Connect(); token.Wait() && token.Error() != nil {
		return nil, token.Error()
	}

	slog.Info(fmt.Sprintf("Connected to MQTT broker at %s as %q", brokerURL, clientID))

	m.client = client
	return m, nil
}

func (m *MqttClient) Subscribe(topic string) error {
	token := m.client.Subscribe(topic, 1, nil)
	token.Wait()
	if token.Error() != nil {
		return fmt.Errorf("error while subscribing to topic %s: %v", topic, token.Error())
	}
	slog.Info(fmt.Sprintf("[BROKER] Subscribed to topic: %s", topic))
	return nil
}

func (m *MqttClient) Unsubscribe(topic string) error {
	token := m.client.Unsubscribe(topic)
	token.Wait()
	return token.Error()
}

func (m *MqttClient) Publish(topic string, payload []byte, retain bool, qos byte) Receipt {
	return m.client.Publish(topic, qos, retain, payload)
}

// OnArrival leaves stamping to the caller, so the Shell's inbox stamps every input in one place.
func (m *MqttClient) OnArrival(arrive func(topic string, payload []byte)) {
	m.arrive = arrive
}
