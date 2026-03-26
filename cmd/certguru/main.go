package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/intruforce/certguru-cli/internal/api"
	"github.com/intruforce/certguru-cli/internal/config"
	"github.com/intruforce/certguru-cli/internal/output"
	"github.com/spf13/cobra"
)

var (
	flagAPIKey  string
	flagBaseURL string
	flagJSON    bool
	cfg         *config.Config
)

func main() {
	cfg = config.Load()

	root := &cobra.Command{
		Use:   "certguru",
		Short: "cert.guru CLI — TLS certificate scanner",
		Long:  "Monitor TLS certificates, scan domains, and manage assets from the command line.",
		PersistentPreRun: func(cmd *cobra.Command, args []string) {
			if flagAPIKey != "" {
				cfg.APIKey = flagAPIKey
			}
			if flagBaseURL != "" {
				cfg.BaseURL = flagBaseURL
			}
		},
		SilenceUsage: true,
	}

	root.PersistentFlags().StringVar(&flagAPIKey, "api-key", "", "API key (overrides config/env)")
	root.PersistentFlags().StringVar(&flagBaseURL, "api-url", "", "API base URL (overrides config/env)")
	root.PersistentFlags().BoolVar(&flagJSON, "json", false, "Output as JSON")

	root.AddCommand(authCmd(), assetsCmd(), scanCmd(), regionsCmd())

	if err := root.Execute(); err != nil {
		os.Exit(1)
	}
}

func client() *api.Client {
	if cfg.APIKey == "" {
		output.Errorf("no API key configured. Run: certguru auth login")
		os.Exit(3)
	}
	return api.NewClient(cfg.BaseURL, cfg.APIKey)
}

// ── Auth commands ──────────────────────────────────────────

func authCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "auth",
		Short: "Manage authentication",
	}
	cmd.AddCommand(authLoginCmd(), authLogoutCmd(), authWhoamiCmd())
	return cmd
}

func authLoginCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "login",
		Short: "Save API key to config",
		RunE: func(cmd *cobra.Command, args []string) error {
			if flagAPIKey != "" {
				cfg.APIKey = flagAPIKey
			} else {
				fmt.Print("Enter API key: ")
				scanner := bufio.NewScanner(os.Stdin)
				if scanner.Scan() {
					cfg.APIKey = strings.TrimSpace(scanner.Text())
				}
			}

			if cfg.APIKey == "" {
				return fmt.Errorf("API key cannot be empty")
			}

			// Verify key works
			c := api.NewClient(cfg.BaseURL, cfg.APIKey)
			info, err := c.WhoAmI()
			if err != nil {
				return fmt.Errorf("authentication failed: %w", err)
			}

			if err := cfg.Save(); err != nil {
				return fmt.Errorf("save config: %w", err)
			}

			output.Infof("Authenticated as %s (team: %s)", info.UserID, info.TeamName)
			output.Infof("Config saved to %s", config.Path())
			return nil
		},
	}
}

func authLogoutCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "logout",
		Short: "Remove saved API key",
		RunE: func(cmd *cobra.Command, args []string) error {
			_ = config.Clear()
			output.Infof("Logged out. Config removed.")
			return nil
		},
	}
}

func authWhoamiCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "whoami",
		Short: "Show current authentication info",
		RunE: func(cmd *cobra.Command, args []string) error {
			info, err := client().WhoAmI()
			if err != nil {
				return err
			}

			if flagJSON {
				output.PrintJSON(info)
				return nil
			}

			fmt.Printf("User:      %s\n", info.UserID)
			fmt.Printf("Team:      %s (%s)\n", info.TeamName, info.TeamID)
			fmt.Printf("Role:      %s\n", info.TeamRole)
			fmt.Printf("Key:       %s\n", info.KeyID)
			fmt.Printf("Scopes:    %s\n", strings.Join(info.Scopes, ", "))
			fmt.Printf("Assets:    %d max\n", info.Plan.AssetsLimit)
			fmt.Printf("Ad-hoc:    %d scans/hour\n", info.Plan.AdhocScansPerHour)
			return nil
		},
	}
}

// ── Assets commands ────────────────────────────────────────

func assetsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "assets",
		Short: "Manage monitored assets",
	}
	cmd.AddCommand(assetsListCmd(), assetsAddCmd(), assetsScanCmd(), assetsShowCmd())
	return cmd
}

func assetsListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List all assets",
		RunE: func(cmd *cobra.Command, args []string) error {
			resp, err := client().ListAssets()
			if err != nil {
				return err
			}

			if flagJSON {
				output.PrintJSON(resp)
				return nil
			}

			if len(resp.Assets) == 0 {
				fmt.Println("No assets found.")
				return nil
			}

			headers := []string{"ID", "HOSTNAME", "PORT", "GRADE", "LAST SCAN", "CERT EXPIRES"}
			var rows [][]string
			for _, a := range resp.Assets {
				rows = append(rows, []string{
					a.ID[:8],
					a.Hostname,
					fmt.Sprintf("%d", a.Port),
					output.ColorGrade(a.Grade),
					shortTime(a.LastScanAt),
					shortTime(a.CertNotAfter),
				})
			}
			output.PrintTable(headers, rows)
			fmt.Printf("\nTotal: %d assets\n", resp.Total)
			return nil
		},
	}
}

func assetsAddCmd() *cobra.Command {
	var port int
	var label string

	cmd := &cobra.Command{
		Use:   "add <hostname>",
		Short: "Add a new asset",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			resp, err := client().CreateAsset(api.CreateAssetRequest{
				Hostname: args[0],
				Port:     port,
				Label:    label,
			})
			if err != nil {
				return err
			}

			if flagJSON {
				output.PrintJSON(resp)
				return nil
			}

			fmt.Printf("Asset created: %s (%s:%d)\n", resp.ID, resp.Hostname, resp.Port)
			return nil
		},
	}

	cmd.Flags().IntVar(&port, "port", 443, "Port number")
	cmd.Flags().StringVar(&label, "label", "", "Asset label")
	return cmd
}

func assetsScanCmd() *cobra.Command {
	var region string
	var noWait bool

	cmd := &cobra.Command{
		Use:   "scan <asset-id-or-prefix>",
		Short: "Trigger scan of an existing asset (accepts short ID prefix or hostname)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c := client()
			assetID, err := resolveAssetID(c, args[0])
			if err != nil {
				return err
			}
			resp, err := c.ScanAsset(assetID, api.ScanAssetRequest{Region: region})
			if err != nil {
				return err
			}

			if noWait {
				if flagJSON {
					output.PrintJSON(resp)
				} else {
					fmt.Printf("Scan started: %s\n", resp.ScanJobID)
					fmt.Printf("Check results: certguru scan status %s\n", resp.ScanJobID)
				}
				return nil
			}

			return waitAndPrint(c, resp.ScanJobID)
		},
	}

	cmd.Flags().StringVar(&region, "region", "", "Scan region")
	cmd.Flags().BoolVar(&noWait, "no-wait", false, "Don't wait for scan to complete")
	return cmd
}

func assetsShowCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "show <asset-id-or-prefix>",
		Short: "Show asset details and latest scan result",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c := client()
			assetID, err := resolveAssetID(c, args[0])
			if err != nil {
				return err
			}

			// Find asset in list
			resp, err := c.ListAssets()
			if err != nil {
				return err
			}
			var asset *api.Asset
			for i, a := range resp.Assets {
				if a.ID == assetID {
					asset = &resp.Assets[i]
					break
				}
			}
			if asset == nil {
				return fmt.Errorf("asset not found")
			}

			if flagJSON {
				output.PrintJSON(asset)
				return nil
			}

			fmt.Printf("ID:        %s\n", asset.ID)
			fmt.Printf("Hostname:  %s\n", asset.Hostname)
			fmt.Printf("Port:      %d\n", asset.Port)
			fmt.Printf("Protocol:  %s\n", asset.Protocol)
			if asset.Label != "" {
				fmt.Printf("Label:     %s\n", asset.Label)
			}
			fmt.Printf("Grade:     %s\n", output.ColorGrade(asset.Grade))
			fmt.Printf("Last scan: %s\n", shortTime(asset.LastScanAt))
			if asset.CertNotAfter != "" {
				fmt.Printf("Cert exp:  %s\n", shortTime(asset.CertNotAfter))
			}
			fmt.Printf("Created:   %s\n", shortTime(asset.CreatedAt))
			return nil
		},
	}
}

// ── Scan commands ──────────────────────────────────────────

func scanCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "scan",
		Short: "Scan domains or check scan status",
	}

	cmd.AddCommand(scanDomainCmd(), scanStatusCmd())
	return cmd
}

func scanDomainCmd() *cobra.Command {
	var port int
	var region string
	var noWait bool

	cmd := &cobra.Command{
		Use:   "domain <hostname>",
		Short: "Ad-hoc scan of a domain",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c := client()
			resp, err := c.AdHocScan(api.AdHocScanRequest{
				Domain: args[0],
				Port:   port,
				Region: region,
			})
			if err != nil {
				return err
			}

			if noWait {
				if flagJSON {
					output.PrintJSON(resp)
				} else {
					fmt.Printf("Scan started: %s\n", resp.ScanJobID)
					fmt.Printf("Check results: certguru scan status %s\n", resp.ScanJobID)
				}
				return nil
			}

			return waitAndPrint(c, resp.ScanJobID)
		},
	}

	cmd.Flags().IntVar(&port, "port", 443, "Port number")
	cmd.Flags().StringVar(&region, "region", "", "Scan region")
	cmd.Flags().BoolVar(&noWait, "no-wait", false, "Don't wait for scan to complete")
	return cmd
}

func scanStatusCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "status <job-id>",
		Short: "Check scan job status",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			status, err := client().GetScanStatus(args[0])
			if err != nil {
				return err
			}
			printScanStatus(status)
			return nil
		},
	}
}

// ── Regions commands ───────────────────────────────────────

func regionsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "regions",
		Short: "Manage scan regions",
	}
	cmd.AddCommand(regionsListCmd())
	return cmd
}

func regionsListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List available scan regions",
		RunE: func(cmd *cobra.Command, args []string) error {
			resp, err := client().ListRegions()
			if err != nil {
				return err
			}

			if flagJSON {
				output.PrintJSON(resp)
				return nil
			}

			headers := []string{"ID", "CODE", "LABEL", "STATUS", "DEFAULT"}
			var rows [][]string
			for _, r := range resp.Regions {
				def := ""
				if r.IsDefault {
					def = "yes"
				}
				rows = append(rows, []string{r.ID, r.RegionCode, r.Label, r.Status, def})
			}
			output.PrintTable(headers, rows)
			return nil
		},
	}
}

// ── Helpers ────────────────────────────────────────────────

func waitAndPrint(c *api.Client, jobID string) error {
	deadline := time.Now().Add(120 * time.Second)
	dots := []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}
	i := 0
	for {
		status, err := c.GetScanStatus(jobID)
		if err != nil {
			fmt.Fprint(os.Stderr, "\r\033[K")
			return err
		}
		if status.Status == "completed" || status.Status == "failed" {
			fmt.Fprint(os.Stderr, "\r\033[K")
			printScanStatus(status)
			return nil
		}
		if time.Now().After(deadline) {
			fmt.Fprint(os.Stderr, "\r\033[K")
			return fmt.Errorf("scan timed out (status: %s)", status.Status)
		}
		fmt.Fprintf(os.Stderr, "\r%s Scanning... (%s)", dots[i%len(dots)], status.Status)
		i++
		time.Sleep(1 * time.Second)
	}
}

func printScanStatus(s *api.ScanStatus) {
	if flagJSON {
		output.PrintJSON(s)
		return
	}

	if s.Status == "completed" && s.Result != nil {
		r := s.Result
		fmt.Println()
		fmt.Printf("  Grade:      %s\n", output.ColorGrade(r.Grade))
		if r.TLSVersions != "" {
			fmt.Printf("  TLS:        %s\n", r.TLSVersions)
		}
		if r.Issuer != "" {
			fmt.Printf("  Issuer:     %s\n", r.Issuer)
		}
		if r.CertNotAfter != "" {
			fmt.Printf("  Expires:    %s\n", shortTime(r.CertNotAfter))
		}
		issues := fmt.Sprintf("%d critical, %d high", r.IssuesCritical, r.IssuesHigh)
		if r.IssuesCritical > 0 {
			issues = output.BoldRed + issues + output.Reset
		} else if r.IssuesHigh > 0 {
			issues = output.Yellow + issues + output.Reset
		}
		fmt.Printf("  Issues:     %s\n", issues)
		// Compliance can be JSONB object or boolean
		switch v := r.Compliance.(type) {
		case bool:
			if v {
				fmt.Printf("  Compliance: %sPASSED%s\n", output.Green, output.Reset)
			} else {
				fmt.Printf("  Compliance: %sFAILED%s\n", output.Red, output.Reset)
			}
		}
		if s.URL != "" {
			fmt.Printf("\n  Full results: %s\n", s.URL)
		}
		fmt.Println()
		return
	}

	fmt.Printf("Job:    %s\n", s.ScanJobID)
	fmt.Printf("Status: %s\n", s.Status)
	if s.ErrorMessage != "" {
		fmt.Printf("Error:  %s\n", s.ErrorMessage)
	}
}

// resolveAssetID resolves a short ID prefix or hostname to a full asset UUID.
func resolveAssetID(c *api.Client, input string) (string, error) {
	// If it looks like a full UUID, use as-is
	if len(input) == 36 && strings.Count(input, "-") == 4 {
		return input, nil
	}

	// Fetch assets and match by ID prefix or hostname
	resp, err := c.ListAssets()
	if err != nil {
		return "", fmt.Errorf("failed to list assets for lookup: %w", err)
	}

	var matches []api.Asset
	for _, a := range resp.Assets {
		if strings.HasPrefix(a.ID, input) || a.Hostname == input {
			matches = append(matches, a)
		}
	}

	switch len(matches) {
	case 0:
		return "", fmt.Errorf("no asset matching '%s' found", input)
	case 1:
		return matches[0].ID, nil
	default:
		output.Errorf("'%s' is ambiguous, matches %d assets:", input, len(matches))
		for _, m := range matches {
			fmt.Fprintf(os.Stderr, "  %s  %s:%d\n", m.ID[:8], m.Hostname, m.Port)
		}
		return "", fmt.Errorf("use a longer ID prefix or full UUID")
	}
}

func shortTime(t string) string {
	if t == "" {
		return "—"
	}
	parsed, err := time.Parse(time.RFC3339, t)
	if err != nil {
		// Try other formats
		parsed, err = time.Parse("2006-01-02T15:04:05Z", t)
		if err != nil {
			return t[:min(16, len(t))]
		}
	}
	return parsed.Format("Jan 02 15:04")
}
