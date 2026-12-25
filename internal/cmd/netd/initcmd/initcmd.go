// MIT License
//
// Copyright (c) 2026 Steven A. Zaluk
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in all
// copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

package initcmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"github.com/stevezaluk-org/apathy-os/internal/cmd/netd/factory"
	"github.com/stevezaluk-org/apathy-os/internal/net"
	"github.com/stevezaluk-org/apathy-os/internal/net/dns"
)

// NewInitCmd Initializes a new init command and returns a pointer to it
func NewInitCmd(factory *factory.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "init",
		Short: "Initializes a network card for use",
		Long: `The init command initializes a network card. More specifically, it does three things:
1. Sets the operating state of the specified interface to "UP"
2. Assigns the interface an IP address (only IPv4 supported for now)
3. Creates the default routes for the interface so that it can reach LAN and the internet.

Additionally, the init command creates /etc/resolv.conf if it does not exist to facilitate nameserver resolution. apathy-os does
not feature a DNS resolver, so no DNS caching is provided, nor is complex NSS switching. DHCP is also not supported and this
command can only assign static IP addresses.`,
		PreRunE: func(cmd *cobra.Command, args []string) error {
			return viper.BindPFlags(cmd.Flags())
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := factory.Client()
			if err != nil {
				return err
			}

			if len(args) != 1 {
				return fmt.Errorf("netd: Must provide a single interface name to configure")
			}

			// happens before initializing the NIC since this is far more unlikely to fail
			if !viper.GetBool("no-resolv-conf") {
				if err := dns.WriteResolvConf(viper.GetStringSlice("nameservers")); err != nil {
					return err
				}
			}

			nic := &net.NetworkInterface{
				Name:      args[0],
				Address:   viper.GetString("ip-address"),
				Gateway:   viper.GetString("gateway"),
				Broadcast: viper.GetString("broadcast"),
			}

			if err := client.InitializeNIC(nic); err != nil {
				return err
			}

			return nil
		},
	}

	cmd.Flags().StringP("ip-address", "i", "", "Set the IP address")
	cmd.Flags().StringP("gateway", "g", "", "Set the gateway address")
	cmd.Flags().StringP("broadcast", "b", "", "Set the broadcast address")
	cmd.Flags().StringSliceP("nameservers", "n", []string{}, "Nameservers to write to /etc/resolv.conf. When empty, default to the gateway")
	cmd.Flags().Bool("no-resolv-conf", false, "Don't write /etc/resolv.conf")

	return cmd
}
