package session

import (
	"context"
	"sync"

	"github.com/minus5/svckit/amp"
)

type requester interface {
	Send(amp.Subscriber, *amp.Msg) // send request
	Unsubscribe(amp.Subscriber)    // stop waiting for responses
	Wait()                         // wait for clean exit
}

type broker interface {
	Created(sender amp.Sender)
	Subscribe(amp.Sender, map[string]int64) // subscribe to the topics
	Unsubscribe(amp.Sender)                 // unsubscribe from all topics
	Wait()                                  // wait for clean exit
}

type connection interface {
	Read() ([]byte, error)                       // get client message
	Write(payload []byte, deflated bool) error   // send message to the client
	DeflateSupported() bool                      // does websocket connection support per message deflate
	Headers() map[string]string                  // http headers we got on connection open
	SetBackendHeaders(headers map[string]string) // set BackendHeaders
	GetBackendHeaders() map[string]string        // get BackendHeaders
	No() uint64                                  // connection identifier (for grouping logs)
	Close() error                                // close connection
	Meta() map[string]string                     // session metadata, set by the client
	SetMeta(map[string]string)                   // set session metadata
	GetRemoteIp() string
	GetCookie() string
}

type counter struct {
	value int
	max   int
	sync.Mutex
}

func (c *counter) Up() {
	c.Lock()
	defer c.Unlock()
	c.value++
	if c.value > c.max {
		c.max = c.value
	}
}

func (c *counter) Down() {
	c.Lock()
	defer c.Unlock()
	c.value--
}

func (c *counter) Count() int {
	c.Lock()
	defer c.Unlock()
	v := c.value
	if c.max > c.value {
		v = c.max
	}
	c.max = 0
	return v
}

// Sessions is a session factory
type Sessions struct {
	broker        broker
	requester     requester
	cancelSig     context.Context
	closed        chan struct{}
	wg            sync.WaitGroup
	wsConnections counter
	// topicWhitelist is a list of topics that clients can send requests to.
	// Empty value means block all.
	topicWhitelist []string
}

// Factory creates new Sessions factory.
func Factory(ctx context.Context, broker broker, requester requester, topicWhitelist []string) *Sessions {
	cancelSig, cancelSessions := context.WithCancel(context.Background())
	s := &Sessions{
		broker:         broker,
		requester:      requester,
		cancelSig:      cancelSig,
		closed:         make(chan struct{}),
		topicWhitelist: topicWhitelist,
	}

	go s.waitDone(ctx, cancelSessions)
	return s
}

// Serve creates new session for connection.
// Blocks until connection is closed
func (s *Sessions) Serve(conn connection) {
	s.wg.Add(1)
	s.wsConnections.Up()
	serve(s.cancelSig, conn, s.requester, s.broker, s.topicWhitelist, amp.CompatibilityVersionDefault)
	s.wg.Done()
	s.wsConnections.Down()
}

// Serve creates new session for connection.
// Blocks until connection is closed
func (s *Sessions) ServeV1(conn connection) {
	s.wg.Add(1)
	s.wsConnections.Up()
	serve(s.cancelSig, conn, s.requester, s.broker, s.topicWhitelist, amp.CompatibilityVersion1)
	s.wg.Done()
	s.wsConnections.Down()
}

func (s *Sessions) waitDone(ctx context.Context, cancelSessions func()) {
	<-ctx.Done()       // wait for application interupt signal
	s.requester.Wait() // wait for clean exit of requester
	s.broker.Wait()    //   and broker
	cancelSessions()   // request cancel of all session
	s.wg.Wait()        // wait for all sessions to exit
	close(s.closed)    // signal that I'am closed
}

// Wait blocks until all sessions are closed.
func (s *Sessions) Wait() {
	<-s.closed
}

func (s *Sessions) ConnectionsCount() int {
	return s.wsConnections.Count()
}
