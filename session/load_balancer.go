package session

import (
	"github.com/paroxity/portal/server"
)

// LoadBalancer represents a load balancer which helps balance the load of players on the proxy.
type LoadBalancer interface {
	// FindServer finds a server for the session to connect to when they first join. If nil is returned, the
	// player is kicked from the proxy.
	FindServer(session *Session) *server.Server
}

// SplitLoadBalancer attempts to split players evenly across all the servers.
type SplitLoadBalancer struct {
	registry *server.Registry
}

// NewSplitLoadBalancer creates a "split" load balancer with the provided server registry.
func NewSplitLoadBalancer(registry *server.Registry) *SplitLoadBalancer {
	return &SplitLoadBalancer{registry: registry}
}

// FindServer ...
func (b *SplitLoadBalancer) FindServer(*Session) (srv *server.Server) {
	for _, s := range b.registry.Servers() {
		if srv == nil || srv.PlayerCount() > s.PlayerCount() {
			srv = s
		}
	}
	return srv
}

// DefaultLoadBalancer is a simple load balancer that always returns a specific server by name,
// or the first registered server if the name is empty. It is used when the load balancer is disabled.
type DefaultLoadBalancer struct {
	registry *server.Registry
	name     string
}

// NewDefaultLoadBalancer creates a default load balancer with the provided server registry and
// optional server name. If name is empty, the first registered server is used.
func NewDefaultLoadBalancer(registry *server.Registry, name string) *DefaultLoadBalancer {
	return &DefaultLoadBalancer{registry: registry, name: name}
}

// FindServer returns the server with the configured name, or the first registered server if the
// name is empty. Returns nil if no servers are registered.
func (b *DefaultLoadBalancer) FindServer(*Session) *server.Server {
	if b.name != "" {
		for _, s := range b.registry.Servers() {
			if s.Name() == b.name {
				return s
			}
		}
		return nil
	}
	for _, s := range b.registry.Servers() {
		return s
	}
	return nil
}
