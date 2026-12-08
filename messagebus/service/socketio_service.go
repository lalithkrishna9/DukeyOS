package service

import (
	"context"
	"net/http"

	"dukeyos.local/common/utils/logger"
	"dukeyos.local/messagebus/model"
	socketio "github.com/CorrectRoadH/go-socket.io"
	"github.com/CorrectRoadH/go-socket.io/engineio"
	"github.com/CorrectRoadH/go-socket.io/engineio/transport"
	"github.com/CorrectRoadH/go-socket.io/engineio/transport/polling"
	"github.com/CorrectRoadH/go-socket.io/engineio/transport/websocket"
	"go.uber.org/zap"
)

type SocketIOService struct {
	server *socketio.Server
}

func (s *SocketIOService) Publish(message interface{}) {
	if event, ok := message.(model.Event); ok {
		s.server.BroadcastToRoom("/", "event", event.Name, event)
		return
	}

	if action, ok := message.(model.Action); ok {
		s.server.BroadcastToRoom("/", "action", action.Name, action)
		return
	}

	logger.Error("unknown message type", zap.Any("message", message))
}

func (s *SocketIOService) Start(ctx *context.Context) {
	if err := s.server.Serve(); err != nil {
		logger.Error("error when serving socketio for events", zap.Error(err))
	}
}

func (s *SocketIOService) Server() *socketio.Server {
	return s.server
}

func NewSocketIOService() *SocketIOService {
	return &SocketIOService{
		server: buildServer(),
	}
}

// rejectCrossOrigin lets the upgrade through only when the request carries no
// browser-style Origin header. messagebus binds loopback only, but loopback
// doesn't stop a browser: any website visited on this machine could
// otherwise open a cross-origin WebSocket straight to this port and
// eavesdrop on the internal event/action bus (this used to be a hardcoded
// "return true" debug leftover that never checked Origin at all). Nothing
// legitimate sends a browser Origin header to this internal service, so this
// never needs to allow one through.
func rejectCrossOrigin(r *http.Request) bool {
	return r.Header.Get("Origin") == ""
}

func buildServer() *socketio.Server {
	websocketTransport := websocket.Default
	websocketTransport.CheckOrigin = rejectCrossOrigin

	pollingTransport := polling.Default
	pollingTransport.CheckOrigin = rejectCrossOrigin

	server := socketio.NewServer(&engineio.Options{
		Transports: []transport.Transport{
			websocketTransport,
			pollingTransport,
		},
	})

	server.OnConnect("/", func(s socketio.Conn) error {
		// TODO add connector info. we need to know who is connecting
		s.SetContext("")
		logger.Info("a socketio connection has started", zap.Any("remote_addr", s.RemoteAddr()))

		s.Join("event")
		s.Join("action")

		return nil
	})

	server.OnError("/", func(s socketio.Conn, e error) {
		// TODO add connector info. we need to know who is disconnecting
		logger.Error("error in socketio connnection", zap.Any("error", e))
	})

	server.OnDisconnect("/", func(s socketio.Conn, reason string) {
		server.Remove(s.ID())
		// TODO add connector info. we need to know who is disconnecting
		logger.Info("a socketio connection is disconnected", zap.Any("reason", reason))
	})

	return server
}
