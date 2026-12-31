package mdns

import "context"

// AfterInitialize starts answering and announcing, implements the lifecycle of the application
func (s *Server) AfterInitialize(context.Context) error {
	s.Listen() //nolint:contextcheck // runs on the context of the server, not the 30s one of startup

	return nil
}

// BeforeShutdown stops the server, implements the lifecycle of the application
func (s *Server) BeforeShutdown(ctx context.Context) error {
	s.Shutdown(ctx)

	return nil
}
