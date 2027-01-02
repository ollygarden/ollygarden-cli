package cmd

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/ollygarden/ollygarden-cli/internal/auth"
	"github.com/ollygarden/ollygarden-cli/internal/client"
	"github.com/ollygarden/ollygarden-cli/internal/config"
	"github.com/ollygarden/ollygarden-cli/internal/exitcode"
	"github.com/ollygarden/ollygarden-cli/internal/output"
	"github.com/spf13/cobra"
)

var (
	apiURL      string
	contextName string // bound to --context persistent flag
	jsonMode    bool
	quiet       bool
	version     = "dev"
	commit      = "none"
	date        = "unknown"

	// resolvedCreds is populated by PersistentPreRunE for non-auth commands
	// so NewClient (and any future helper) can read it.
	resolvedCreds auth.Credentials
)

var rootCmd = &cobra.Command{
	Use:           "ollygarden",
	Short:         "CLI client for the OllyGarden API",
	Version:       "dev",
	SilenceUsage:  true,
	SilenceErrors: true,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		startVersionCheck(cmd)

		// URL scheme validation runs for every command, including the auth
		// subtree — it's a pure flag check that doesn't need creds. Without
		// this, `ollygarden auth login --api-url api.ollygarden.cloud` would
		// skip the validation and fail later at the HTTP layer with an
		// unhelpful "unsupported protocol scheme" error.
		if apiURL != "" && !strings.HasPrefix(apiURL, "http://") && !strings.HasPrefix(apiURL, "https://") {
			return usageErrorf("--api-url must include scheme (e.g., https://api.ollygarden.cloud)")
		}

		if skipAuthResolution(cmd) {
			return nil
		}

		cfg, err := config.Load()
		if err != nil {
			var ue *config.UnreadableError
			if errors.As(err, &ue) {
				return auth.ErrConfigUnreadable(ue.Path, ue.Err)
			}
			return auth.ErrConfigUnreadable("", err)
		}

		// apiURL has a non-empty default, so we can't pass it unconditionally —
		// that would force the default to win over a context's api-url. Only
		// forward it when the user explicitly set --api-url.
		flagAPIURL := ""
		if cmd.Flags().Changed("api-url") {
			flagAPIURL = apiURL
		}

		creds, err := auth.Resolve(auth.ResolveInputs{
			Config:      cfg,
			EnvAPIKey:   os.Getenv("OLLYGARDEN_API_KEY"),
			EnvAPIURL:   os.Getenv("OLLYGARDEN_API_URL"),
			EnvContext:  os.Getenv(config.ContextEnvVar),
			FlagAPIURL:  flagAPIURL,
			FlagContext: contextName,
		})
		if err != nil {
			return err
		}
		resolvedCreds = creds
		// Make the URL available to NewClient via the existing global.
		apiURL = creds.APIURL
		return nil
	},
	PersistentPostRun: func(cmd *cobra.Command, args []string) {
		showVersionNotice(cmd)
	},
}

// skipAuthResolution returns true for commands that should not have
// credentials resolved before running: help, update, version, the bare root,
// and any command in the `auth` subtree (auth login does the resolution
// itself, the others either don't need creds or compute them on demand).
func skipAuthResolution(cmd *cobra.Command) bool {
	name := cmd.Name()
	if name == "help" || cmd == updateCmd || name == "version" || name == "ollygarden" {
		return true
	}
	for c := cmd; c != nil; c = c.Parent() {
		if c.Name() == "auth" {
			return true
		}
	}
	return false
}

func init() {
	defaultURL := "https://api.ollygarden.cloud"
	if envURL := os.Getenv("OLLYGARDEN_API_URL"); envURL != "" {
		defaultURL = envURL
	}

	rootCmd.PersistentFlags().StringVar(&apiURL, "api-url", defaultURL, "Base URL for the API")
	rootCmd.PersistentFlags().StringVar(&contextName, "context", "", "Use a specific saved context for this invocation (overrides current-context, OLLYGARDEN_CONTEXT)")
	rootCmd.PersistentFlags().BoolVar(&jsonMode, "json", false, "Output raw JSON")
	rootCmd.PersistentFlags().BoolVarP(&quiet, "quiet", "q", false, "Suppress non-essential output")

	// Marked at run time, not here: cobra adds its completion commands only when the root command executes.
	cobra.OnInitialize(func() { markUsageErrors(rootCmd) })

	// Subcommands inherit this, so a flag the parser rejects exits 2 on every command.
	rootCmd.SetFlagErrorFunc(func(_ *cobra.Command, err error) error {
		return usageErrorf("%s", err)
	})
}

// SetBuildInfo sets the CLI build metadata. Values come from ldflags at release time.
func SetBuildInfo(v, c, d string) {
	version = v
	commit = c
	date = d
	rootCmd.Version = v
	client.SetVersion(v)
}

// NewClient creates an API client from the resolved credentials. For
// non-auth commands, PersistentPreRunE will have populated resolvedCreds.
// For auth subcommands that call NewClient (auth status --probe), they
// must populate resolvedCreds themselves before calling.
func NewClient() *client.Client {
	return NewVersionedClient(client.V1)
}

func NewVersionedClient(apiVersion client.APIVersion) *client.Client {
	if resolvedCreds.APIKey != "" {
		return client.NewVersioned(resolvedCreds.APIURL, resolvedCreds.APIKey, apiVersion)
	}
	// Fallback for the rare path where resolution was skipped: use env directly.
	return client.NewVersioned(apiURL, os.Getenv("OLLYGARDEN_API_KEY"), apiVersion)
}

// Execute runs the root command and exits with the appropriate code.
func Execute() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	os.Exit(handleRootErr(rootCmd.ExecuteContext(ctx), os.Stderr))
}

// usageMarked keeps markUsageErrors from wrapping a command twice, since it runs on every execution.
var usageMarked = map[*cobra.Command]bool{}

// markUsageErrors gives cobra's own checks on arguments and required flags the usage exit code, on c and every command under it.
func markUsageErrors(c *cobra.Command) {
	if validate := c.Args; !usageMarked[c] && (validate != nil || c.RunE != nil) {
		usageMarked[c] = true
		// Required flags are checked here, in the argument stage, so a mistyped command fails before credentials are resolved.
		c.Args = func(cmd *cobra.Command, args []string) error {
			if validate != nil {
				if err := validate(cmd, args); err != nil {
					return asUsageError(err)
				}
			}
			return asUsageError(cmd.ValidateRequiredFlags())
		}
	}
	for _, child := range c.Commands() {
		markUsageErrors(child)
	}
}

func asUsageError(err error) error {
	var usageErr *usageError
	if err == nil || errors.As(err, &usageErr) {
		return err
	}
	return usageErrorf("%s", err)
}

// usageError marks input rejected before any request, by the flag parser or by the command, so the process exits 2.
type usageError struct {
	msg string
}

func (e *usageError) Error() string { return e.msg }

func usageErrorf(format string, args ...any) error {
	return &usageError{msg: fmt.Sprintf(format, args...)}
}

// handleRootErr maps a command error to an exit code and writes any
// message that hasn't already been emitted by the command itself.
//
// APIError and reportedError messages are intentionally NOT printed here: the
// originating command already wrote the mode-appropriate error. Printing
// again here would duplicate the message on stderr.
func handleRootErr(err error, stderr io.Writer) int {
	if err == nil {
		return exitcode.Success
	}

	var authErr *auth.Error
	var apiErr *client.APIError
	var reportedErr *reportedError
	var usageErr *usageError
	switch {
	case errors.As(err, &reportedErr):
		return exitcode.General
	case errors.As(err, &usageErr):
		fmt.Fprintln(stderr, err)
		return exitcode.Usage
	case errors.As(err, &authErr):
		raw, _ := json.Marshal(client.ErrorResponse{
			Error: client.ErrorDetail{Code: authErr.Code, Message: authErr.Error()},
		})
		output.New(nil, stderr, jsonMode, quiet).PrintError("Error: "+authErr.Error(), raw)
		return authErr.ExitCode
	case errors.As(err, &apiErr):
		return apiErr.ExitCode()
	default:
		fmt.Fprintln(stderr, err)
		return exitcode.General
	}
}
