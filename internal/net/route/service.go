package route

import (
	"fmt"

	"github.com/stevezaluk-org/apathy-os/internal/net/rtnl"
	"golang.org/x/sys/unix"
)

type Service struct {
	conn *rtnl.Client[Route]
}

func (service *Service) List() ([]*Route, error) {
	routes, err := service.conn.Dump(unix.RTM_GETROUTE)
	if err != nil {
		return nil, fmt.Errorf("route: Failed to list routes: %v", err)
	}

	return routes, nil
}

func NewRouteService() (*Service, error) {
	conn, err := rtnl.NewClient[Route]()
	if err != nil {
		return nil, err
	}

	return &Service{
		conn: conn,
	}, nil
}
