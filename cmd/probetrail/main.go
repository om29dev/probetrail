package main

import (
	"encoding/json"
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/om29dev/probetrail/internal/collector/sysfs"
	"github.com/spf13/cobra"
)

func main() {
	rootCmd := &cobra.Command{
		Use:     "probetrail",
		Short:   "ProbeTrail - Linux Hardware Lifecycle & Diagnostics Platform",
		Long:    "Trace every device. Find every failure.",
		Version: "0.1.0-dev",
	}

	rootCmd.AddCommand(newDevicesCmd())
	rootCmd.AddCommand(newInspectCmd())

	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func newDevicesCmd() *cobra.Command {
	var jsonOut bool
	cmd := &cobra.Command{
		Use:   "devices",
		Short: "List detected hardware devices",
		RunE: func(cmd *cobra.Command, args []string) error {
			disc := sysfs.NewDiscoverer()
			devices, err := disc.DiscoverAll()
			if err != nil {
				return err
			}

			if jsonOut {
				enc := json.NewEncoder(os.Stdout)
				enc.SetIndent("", "  ")
				return enc.Encode(devices)
			}

			w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
			fmt.Fprintln(w, "ID\tSUBSYSTEM\tVENDOR:PRODUCT\tDRIVER\tDEVNODE")
			for _, d := range devices {
				vp := "-"
				if d.VendorID != "" || d.ProductID != "" {
					vp = d.VendorID + ":" + d.ProductID
				}
				drv := d.Driver
				if drv == "" {
					drv = "-"
				}
				node := d.DevNode
				if node == "" {
					node = "-"
				}
				fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\n", d.ID, d.Subsystem, vp, drv, node)
			}
			return w.Flush()
		},
	}
	cmd.Flags().BoolVar(&jsonOut, "json", false, "Output in JSON format")
	return cmd
}

func newInspectCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "inspect <device>",
		Short: "Display detailed device information",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			disc := sysfs.NewDiscoverer()
			dev, err := disc.Inspect(args[0])
			if err != nil {
				return err
			}
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			return enc.Encode(dev)
		},
	}
}
