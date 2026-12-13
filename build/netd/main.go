package main

import (
	"fmt"

	"github.com/stevezaluk-org/apathy-os/internal/cmd/netd/factory"
	"github.com/stevezaluk-org/apathy-os/internal/cmd/netd/rootcmd"
)

func main() {
	if err := rootcmd.NewRootCmd(factory.New()).Execute(); err != nil {
		panic(fmt.Errorf("error during cmd exec: %v", err))
	}
}
