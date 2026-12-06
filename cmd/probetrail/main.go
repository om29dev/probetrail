package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"text/tabwriter"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/om29dev/probetrail/internal/collector/netlink"
	"github.com/om29dev/probetrail/internal/collector/sysfs"
	"github.com/om29dev/probetrail/internal/diagnosis"
	"github.com/om29dev/probetrail/internal/events"
	"github.com/om29dev/probetrail/internal/lifecycle"
	"github.com/om29dev/probetrail/internal/reporting"
	"github.com/om29dev/probetrail/internal/storage"
	"github.com/om29dev/probetrail/internal/tui"
	"github.com/om29dev/probetrail/pkg/api"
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
	rootCmd.AddCommand(newTraceCmd())
	rootCmd.AddCommand(newExplainCmd())
	rootCmd.AddCommand(newHistoryCmd())
	rootCmd.AddCommand(newCompareCmd())
	rootCmd.AddCommand(newReportCmd())
	rootCmd.AddCommand(newTUICmd())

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

func newTraceCmd() *cobra.Command {
	var follow bool
	cmd := &cobra.Command{
		Use:   "trace [device]",
		Short: "Reconstruct device lifecycle or monitor live events",
		RunE: func(cmd *cobra.Command, args []string) error {
			if follow {
				ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
				defer stop()

				ch := make(chan api.DeviceEvent, 64)
				eng := events.NewEngine(250 * time.Millisecond)

				go func() {
					if err := netlink.Listen(ctx, ch); err != nil {
						fmt.Fprintf(os.Stderr, "netlink error: %v\n", err)
					}
					close(ch)
				}()

				fmt.Println("Monitoring hardware events (Ctrl+C to stop)...")
				for ev := range ch {
					if eng.Process(&ev) {
						fmt.Printf("[%s] %-10s %-24s %s\n", ev.Timestamp.Format("15:04:05"), ev.Source, ev.Stage, ev.Message)
					}
				}
				return nil
			}
			if len(args) == 0 {
				return fmt.Errorf("device argument required when --follow is not set")
			}
			disc := sysfs.NewDiscoverer()
			dev, err := disc.Inspect(args[0])
			if err != nil {
				return err
			}
			trace := lifecycle.Reconstruct(*dev, nil)
			fmt.Printf("Lifecycle Trace for %s (%s)\n", trace.Device.ID, trace.Device.SysfsPath)
			for _, n := range trace.Nodes {
				fmt.Printf("  %-26s [%s]\n", n.Stage, n.Status)
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&follow, "follow", false, "Monitor hardware events in real time")
	return cmd
}

func newExplainCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "explain <device>",
		Short: "Generate an evidence-based failure explanation",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			disc := sysfs.NewDiscoverer()
			dev, err := disc.Inspect(args[0])
			if err != nil {
				return err
			}
			trace := lifecycle.Reconstruct(*dev, nil)
			rep := diagnosis.Analyze(trace)
			fmt.Printf("Device: %s\nObserved problem: %s\n", rep.Device.ID, rep.ObservedProblem)
			for _, ev := range rep.Evidence {
				fmt.Printf("  [%s] (%s) %s\n", ev.Confidence, ev.Stage, ev.Description)
			}
			return nil
		},
	}
}

func newHistoryCmd() *cobra.Command {
	var dbPath string
	cmd := &cobra.Command{
		Use:   "history <device>",
		Short: "Show previous device events",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			st, err := storage.Open(dbPath)
			if err != nil {
				return err
			}
			defer st.Close()
			evs, err := st.ListEvents(args[0], 50)
			if err != nil {
				return err
			}
			if len(evs) == 0 {
				fmt.Printf("No historical events recorded for %s.\n", args[0])
				return nil
			}
			for _, ev := range evs {
				fmt.Printf("[%s] %-10s %-24s %s\n", ev.Timestamp.Format(time.RFC3339), ev.Source, ev.Stage, ev.Message)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&dbPath, "db", "probetrail.db", "Path to SQLite history database")
	return cmd
}

func newCompareCmd() *cobra.Command {
	var dbPath string
	cmd := &cobra.Command{
		Use:   "compare <device>",
		Short: "Compare current device state with the latest saved snapshot",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			disc := sysfs.NewDiscoverer()
			cur, err := disc.Inspect(args[0])
			if err != nil {
				return err
			}
			st, err := storage.Open(dbPath)
			if err != nil {
				return err
			}
			defer st.Close()
			prev, err := st.LatestSnapshot(cur.ID)
			if err != nil {
				fmt.Printf("No previous snapshot for %s; saving current state.\n", cur.ID)
				return st.SaveSnapshot(*cur)
			}
			fmt.Printf("Comparing %s:\n", cur.ID)
			fmt.Printf("  Driver:  %s -> %s\n", prev.Driver, cur.Driver)
			fmt.Printf("  DevNode: %s -> %s\n", prev.DevNode, cur.DevNode)
			return st.SaveSnapshot(*cur)
		},
	}
	cmd.Flags().StringVar(&dbPath, "db", "probetrail.db", "Path to SQLite history database")
	return cmd
}

func newReportCmd() *cobra.Command {
	var format string
	cmd := &cobra.Command{
		Use:   "report <device>",
		Short: "Generate a diagnostic report (json, md, html, dot)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			disc := sysfs.NewDiscoverer()
			dev, err := disc.Inspect(args[0])
			if err != nil {
				return err
			}
			trace := lifecycle.Reconstruct(*dev, nil)
			rep := diagnosis.Analyze(trace)
			out, err := reporting.Format(trace, rep, format)
			if err != nil {
				return err
			}
			fmt.Println(out)
			return nil
		},
	}
	cmd.Flags().StringVar(&format, "format", "md", "Output format: json, md, html, dot")
	return cmd
}

func newTUICmd() *cobra.Command {
	return &cobra.Command{
		Use:   "tui",
		Short: "Launch interactive terminal UI",
		RunE: func(cmd *cobra.Command, args []string) error {
			disc := sysfs.NewDiscoverer()
			devices, err := disc.DiscoverAll()
			if err != nil {
				return err
			}
			p := tea.NewProgram(tui.NewModel(devices))
			_, err = p.Run()
			return err
		},
	}
}
