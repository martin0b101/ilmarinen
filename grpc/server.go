package grpc

import (
	"net"

	grpcPkg "google.golang.org/grpc"
)

type Server struct {
	server *grpcPkg.Server
	addr string
}

func NewServer(addr string, ) *Server {
	s := grpcPkg.NewServer()
	return &Server{
		server: s,
		addr: addr,
	}
}


func (s *Server) Server() *grpcPkg.Server {
	return s.server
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