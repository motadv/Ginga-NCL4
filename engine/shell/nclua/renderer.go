package nclua

import (
	"fmt"
	"log/slog"
	"strconv"
	"sync"

	"ncl4/engine/kernel/boundary"
)

type CanvasRelay struct {
	publish func(boundary.AppID, boundary.Message) error

	mu      sync.Mutex
	seq     uint64
	waiting map[string]canvasWait
}

type canvasEndpoint struct {
	host   *Host
	path   string
	closed bool
}

type canvasWait struct {
	endpoint *canvasEndpoint
	answers  chan CanvasReply
}

func NewCanvasRelay(publish func(boundary.AppID, boundary.Message) error) *CanvasRelay {
	return &CanvasRelay{publish: publish, waiting: make(map[string]canvasWait)}
}

func (c *CanvasRelay) setRenderer(host *Host, renderer string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if host.renderer == renderer {
		return
	}
	host.renderer = renderer
	for id, wait := range c.waiting {
		if wait.endpoint.host == host {
			c.reply(id, failedRead(id, "the Player left"))
		}
	}
}

func (c *CanvasRelay) Answer(app boundary.AppID, path string, answer boundary.CanvasAnswer) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if wait, ok := c.waiting[answer.ID]; ok && wait.endpoint.host.cfg.App == app && wait.endpoint.path == path {
		c.reply(answer.ID, CanvasReply{CanvasAnswer: answer, FromPlayer: true})
	}
}

func failedRead(id, reason string) CanvasReply {
	return CanvasReply{CanvasAnswer: boundary.CanvasAnswer{ID: id, Error: reason}}
}

func (e *canvasEndpoint) close() {
	c := e.host.cfg.Canvas
	c.mu.Lock()
	defer c.mu.Unlock()
	if e.closed {
		return
	}
	e.closed = true
	for id, wait := range c.waiting {
		if wait.endpoint == e {
			c.reply(id, failedRead(id, "the object is no longer presented"))
		}
	}
}

func (e *canvasEndpoint) draw(batch *boundary.CanvasBatch) {
	c := e.host.cfg.Canvas
	c.mu.Lock()
	closed := e.closed
	c.mu.Unlock()
	if closed {
		return
	}
	if err := c.publish(e.host.cfg.App, boundary.CanvasDrawing{Path: e.path, Batch: batch}); err != nil {
		slog.Error("Publish canvas batch", "path", e.path, "error", err)
	}
}

func (e *canvasEndpoint) read(read boundary.CanvasRead) (<-chan CanvasReply, func()) {
	c := e.host.cfg.Canvas
	answers := make(chan CanvasReply, 1)
	c.mu.Lock()
	switch {
	case e.closed:
		answers <- failedRead("", "the object is no longer presented")
	case e.host.renderer == "":
		answers <- failedRead("", "no Player to answer")
	default:
		c.seq++
		read.ID = strconv.FormatUint(c.seq, 10)
		c.waiting[read.ID] = canvasWait{endpoint: e, answers: answers}
	}
	c.mu.Unlock()
	if read.ID == "" {
		return answers, func() {}
	}
	done := func() {
		c.mu.Lock()
		delete(c.waiting, read.ID)
		c.mu.Unlock()
	}
	if err := c.publish(e.host.cfg.App, boundary.CanvasRequest{Path: e.path, Read: read}); err != nil {
		c.mu.Lock()
		c.reply(read.ID, failedRead(read.ID, fmt.Sprintf("the read was not sent: %v", err)))
		c.mu.Unlock()
	}
	return answers, done
}

func (c *CanvasRelay) reply(id string, reply CanvasReply) {
	if wait, ok := c.waiting[id]; ok {
		delete(c.waiting, id)
		wait.answers <- reply
	}
}
