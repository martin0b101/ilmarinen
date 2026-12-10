package grpc

import (
	"net"

	"google.golang.org/grpc"
)

type Server struct {
	server *grpc.Server
	addr string
}

func NewServer(addr string) *Server {
	s := grpc.NewServer()
	return &Server{
		server: s,
		addr: addr,
	}
}


func (s *Server) Start() error {
	listener, err := net.Listen("tcp", s.addr)
	if err != nil{
		return err
	}

	return s.server.Serve(listener)
}

func (s *Server) Stop() {
    s.server.GracefulStop()
}