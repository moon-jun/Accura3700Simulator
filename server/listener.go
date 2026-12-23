package server

import (
	"context"
	"fmt"
	"log"
	"net"
	"sync"
	"sync/atomic"

	"accura3700-simulator/device"
)

// DeviceFactory creates one independent virtual device per TCP connection.
type DeviceFactory func(context.Context, int) *device.Device

// Listener accepts multiple independent device sessions on one TCP port.
type Listener struct {
	port           int
	maxConnections int
	factory        DeviceFactory
	listener       net.Listener
	cancel         context.CancelFunc
	acceptWG       sync.WaitGroup
	connectionWG   sync.WaitGroup
	active         chan struct{}
	nextSessionID  atomic.Uint64
}

func NewListener(port, maxConnections int, factory DeviceFactory) *Listener {
	if maxConnections < 1 {
		maxConnections = 1
	}
	return &Listener{
		port:           port,
		maxConnections: maxConnections,
		factory:        factory,
		active:         make(chan struct{}, maxConnections),
	}
}

func (l *Listener) Start(ctx context.Context) error {
	ln, err := net.Listen("tcp", fmt.Sprintf(":%d", l.port))
	if err != nil {
		return fmt.Errorf("listen port %d: %w", l.port, err)
	}

	runCtx, cancel := context.WithCancel(ctx)
	l.listener = ln
	l.cancel = cancel
	l.acceptWG.Add(1)
	go l.serve(runCtx)

	log.Printf("[LISTENER] Listening on %s (max connections: %d)", ln.Addr(), l.maxConnections)
	return nil
}

func (l *Listener) Addr() net.Addr {
	if l.listener == nil {
		return nil
	}
	return l.listener.Addr()
}

func (l *Listener) serve(ctx context.Context) {
	defer l.acceptWG.Done()

	for {
		conn, err := l.listener.Accept()
		if err != nil {
			select {
			case <-ctx.Done():
				return
			default:
				log.Printf("[LISTENER] Accept error: %v", err)
				return
			}
		}

		select {
		case l.active <- struct{}{}:
		case <-ctx.Done():
			conn.Close()
			return
		default:
			log.Printf("[LISTENER] Rejected %s: maximum connections reached", conn.RemoteAddr())
			conn.Close()
			continue
		}

		sessionID := int(l.nextSessionID.Add(1) - 1)
		l.connectionWG.Add(1)
		go l.handleConnection(ctx, conn, sessionID)
	}
}

func (l *Listener) handleConnection(ctx context.Context, conn net.Conn, sessionID int) {
	defer l.connectionWG.Done()
	defer func() { <-l.active }()

	sessionCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	go func() {
		<-sessionCtx.Done()
		conn.Close()
	}()

	log.Printf("[SESSION %d] Connected: %s", sessionID, conn.RemoteAddr())
	dev := l.factory(sessionCtx, sessionID)
	HandleConnection(conn, dev)
	log.Printf("[SESSION %d] Disconnected", sessionID)
}

func (l *Listener) Shutdown() {
	if l.cancel != nil {
		l.cancel()
	}
	if l.listener != nil {
		l.listener.Close()
	}
	l.acceptWG.Wait()
	l.connectionWG.Wait()
}
