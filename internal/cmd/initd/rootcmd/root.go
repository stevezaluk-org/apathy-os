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

package rootcmd

import (
	"log"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"github.com/stevezaluk-org/apathy-os/internal/initd"
	"github.com/stevezaluk-org/apathy-os/internal/machinery/cmdutil/versioncmd"
	"github.com/stevezaluk-org/apathy-os/internal/manifest"
	"github.com/stevezaluk-org/apathy-os/internal/manifest/runner"
	"github.com/stevezaluk-org/apathy-os/internal/version"
	"golang.org/x/sys/unix"
)

var cfgFile string

// NewRootCmd Initializes a new root command and returns a pointer to it
func NewRootCmd() *cobra.Command {
	rootCmd := &cobra.Command{
		Use:   "init",
		Short: "go-initd is an init system and declarative system configuration tool for Unix like systems",
		Long:  `go-initd is an init system and declarative system configuration tool for Unix like systems.`,
		PersistentPreRun: func(cmd *cobra.Command, args []string) {
			if os.Getpid() != 1 {
				log.Fatal("go-initd must be launched as PID 1")
			}
		},
		Run: func(cmd *cobra.Command, args []string) {
			log.Println("Version: ", version.String())

			// TODO: Nothing here is actually printing errors and it is leading to confusion on failures
			earlyConfig, err := manifest.Read(viper.GetString("manifest"))
			if err != nil {
				log.Fatalf("got fatal error triyng to read early boot config: %v", err)
			}

			if err := runner.New(earlyConfig).Go(); err != nil {
				log.Fatalf("got fatal error trying to process early boot manfiest: %v", err)
			}

			if !viper.GetBool("system") {
				if err := unix.Exec(
					viper.GetString("switch-root"),
					[]string{viper.GetString("switch-root"), viper.GetString("rootfs"), "/init", "--manifest=/usr/share/manifest.d/system.yaml", "--system"},
					os.Environ(),
				); err != nil {
					log.Fatalf("got fatal error when trying to switch_root: %v", err)
				}
			} else {
				if err := initd.New().Start(); err != nil {
					log.Fatalf("got fatal error when trying to start initd: %v", err)
				}
			}
		},
	}

	versioncmd.NewVersionCmd(rootCmd)
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "set the config file for go-initd")
	rootCmd.Flags().StringP("manifest", "m", "/usr/share/manifest.d/init.yaml", "The manifest file to run for system initialization")
	rootCmd.Flags().Bool("system", false, "If set to true, put go-initd in system mode. Used during late boot and assumes a mounted rootfs")

	/*
		The flags below are a result of the current state of go-initd execution and are subject to deprecation soon. init
		should not be dependent on externalized tools initializing the system.
	*/
	rootCmd.Flags().String("rootfs", "/newroot", "The directory to switch root to after system initialization")
	rootCmd.Flags().String("busybox", "/usr/sbin/busybox", "The location of busybox to use for filesystem discovery")
	rootCmd.Flags().String("switch-root", "/usr/sbin/switch_root", "The location of the switch_root binary to execute during switch_root")

	if err := viper.BindPFlags(rootCmd.Flags()); err != nil {
		log.Fatalf("got fatal error trying to bind viper flags: %v", err)
	}

	return rootCmd
}
