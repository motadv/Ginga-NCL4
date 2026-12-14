package broker_test

import (
	"net"
	"strings"
	"testing"
	"time"

	"github.com/eclipse/paho.mqtt.golang/packets"
	"ncl4/engine/shell/broker"
)

func TestEngineConnectionsUseDistinctClientIDs(t *testing.T) {
	connectID := func() string {
		t.Helper()
		listener, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		defer listener.Close()
		done := make(chan error, 1)
		go func() {
			_, err := broker.NewMqttClient("tcp://"+listener.Addr().String(), "ncl_engine")
			done <- err
		}()
		conn, err := listener.Accept()
		if err != nil {
			t.Fatal(err)
		}
		defer conn.Close()
		listener.Close()
		conn.SetDeadline(time.Now().Add(5 * time.Second))
		packet, err := packets.ReadPacket(conn)
		if err != nil {
			t.Fatal(err)
		}
		ack := packets.NewControlPacket(packets.Connack).(*packets.ConnackPacket)
		ack.ReturnCode = packets.ErrRefusedNotAuthorised
		if err := ack.Write(conn); err != nil {
			t.Fatal(err)
		}
		if err := <-done; err == nil {
			t.Fatal("connection unexpectedly accepted")
		}
		return packet.(*packets.ConnectPacket).ClientIdentifier
	}
	first, second := connectID(), connectID()
	if !strings.HasPrefix(first, "ncl_engine-") || !strings.HasPrefix(second, "ncl_engine-") || first == second {
		t.Errorf("expected distinct IDs with the configured prefix, got %q and %q", first, second)
	}
}
