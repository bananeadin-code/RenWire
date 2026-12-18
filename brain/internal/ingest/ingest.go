package ingest

import (
	"bufio"
	"context"
	"fmt"
	"log/slog"
	"net"

	"github.com/bananeadin-code/RenWire/brain/internal/event"
	"github.com/bananeadin-code/RenWire/brain/internal/store"
)

const maxLineBytes = 1 << 20

type Server struct {
	store  *store.Store
	logger *slog.Logger
}

func New(st *store.Store, logger *slog.Logger) *Server {
	return &Server{store: st, logger: logger}
}

func (s *Server) Serve(ctx context.Context, ln net.Listener) error {
	stop := context.AfterFunc(ctx, func() { _ = ln.Close() })
	defer stop()

	for {
		conn, err := ln.Accept()
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return fmt.Errorf("accept: %w", err)
		}
		go s.handle(ctx, conn)
	}
}

func (s *Server) handle(ctx context.Context, conn net.Conn) {
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()
	defer conn.Close()

	remote := conn.RemoteAddr().String()
	s.logger.Info("sensor connected", "remote", remote)

	scanner := bufio.NewScanner(conn)
	scanner.Buffer(make([]byte, 0, 64*1024), maxLineBytes)

	for scanner.Scan() {
		s.process(scanner.Bytes())
	}

	if err := scanner.Err(); err != nil {
		s.logger.Warn("sensor connection closed with error", "remote", remote, "err", err)
		return
	}
	s.logger.Info("sensor disconnected", "remote", remote)
}

func (s *Server) process(line []byte) {
	if len(line) == 0 {
		return
	}

	env, err := event.Decode(line)
	if err != nil {
		s.store.RecordInvalid()
		s.logger.Debug("invalid event", "err", err)
		return
	}

	s.store.ObserveEvent(env.Sensor, env.Seq)

	switch env.Type {
	case event.TypePacket:
		p, err := env.Packet()
		if err != nil {
			s.store.RecordInvalid()
			s.logger.Debug("invalid packet data", "err", err)
			return
		}
		s.store.AddPacket(store.PacketRecord{
			TS:     env.TS,
			Sensor: env.Sensor,
			Seq:    env.Seq,
			Packet: p,
		})
	default:
		s.store.RecordUnknownType()
	}
}
