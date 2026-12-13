package rootcmd

import (
	"github.com/spf13/cobra"
	"github.com/stevezaluk-org/apathy-os/internal/cmd/netd/factory"
	"github.com/stevezaluk-org/apathy-os/internal/cmd/netd/initcmd"
	"github.com/stevezaluk-org/apathy-os/internal/machinery/cmdutil/versioncmd"
)

// NewRootCmd Initializes a new root command and returns a pointer to it
func NewRootCmd(factory *factory.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:          "netd",
		Short:        "The network manager for apathy-os",
		Long:         "The network manager for apathy-os",
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			return nil
		},
	}

	versioncmd.NewVersionCmd(cmd)
	cmd.AddCommand(initcmd.NewInitCmd(factory))

	return cmd
}
