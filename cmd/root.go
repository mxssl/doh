package cmd

import (
	"errors"
	"fmt"
	"os"

	"github.com/mxssl/doh/query"
	"github.com/spf13/cobra"
)

var (
	whoisFlag    bool
	jsonFlag     bool
	providerFlag string
	appVersion   string
	appCommit    string
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "doh",
	Short: "Simple DNS over HTTPS cli client",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		// Arguments are valid at this point; don't print usage for runtime errors.
		cmd.SilenceUsage = true
		err := query.Do(cmd.Context(), args[0], args[1], whoisFlag, jsonFlag, providerFlag)
		if err != nil && jsonFlag {
			query.OutputJSONError(err)
			return nil // Prevent Cobra from printing error again
		}
		if rcodeErr, ok := errors.AsType[query.RcodeError](err); ok {
			if outputErr := query.OutputTextResponse(rcodeErr.Response); outputErr != nil {
				return outputErr
			}
			if _, printErr := fmt.Fprintf(cmd.ErrOrStderr(), "Error: %s\n", rcodeErr.Error()); printErr != nil {
				return printErr
			}
			return nil // Prevent Cobra from printing usage for valid API DNS errors
		}
		return err
	},
}

func init() {
	rootCmd.Flags().BoolVar(&whoisFlag, "whois", false, "perform WHOIS lookup for IP addresses")
	rootCmd.Flags().BoolVar(&jsonFlag, "json", false, "output results in JSON format")
	rootCmd.Flags().StringVar(&providerFlag, "provider", query.DefaultProvider, "DNS-over-HTTPS provider (cloudflare, google)")
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute(version, commit string) {
	appVersion = version
	appCommit = commit
	rootCmd.SetUsageTemplate("Usage:\n  doh [flags] [query type] [domain name]\n\nFlags:\n{{.LocalFlags.FlagUsages}}")
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}
