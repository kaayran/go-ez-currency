// Package cli wires the command-line interface together: it builds the
// dependency graph once in Execute and hands it to the Cobra commands through
// closures, avoiding global state.
package cli

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/spf13/cobra"

	"github.com/kaayran/go-ez-currency/internal/cache"
	"github.com/kaayran/go-ez-currency/internal/config"
	"github.com/kaayran/go-ez-currency/internal/currency"
	"github.com/kaayran/go-ez-currency/internal/output"
	"github.com/kaayran/go-ez-currency/internal/rates"
)

// httpTimeout bounds a single upstream API request.
const httpTimeout = 10 * time.Second

// deps holds everything the commands need. It is assembled once in Execute and
// captured by each command's RunE closure, so there are no package globals.
type deps struct {
	cfg      config.Config
	provider rates.RateProvider
	out      *output.Renderer
}

// Execute builds the dependency graph, runs the root command and returns a
// process exit code (0 on success, 1 on failure).
func Execute() int {
	cfg, err := config.Load(configPathFromArgs(os.Args[1:]))
	if err != nil {
		fmt.Fprintln(os.Stderr, "config:", err)

		return 1
	}

	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelWarn}))

	base := rates.NewFrankfurterClient(cfg.API.BaseURL, httpTimeout)
	store := cache.NewStore(cache.DefaultDir(config.AppName))
	provider := rates.NewCachingProvider(base, store, cfg.Cache).WithLogger(logger)

	d := &deps{
		cfg:      cfg,
		provider: provider,
		out:      output.New(os.Stdout),
	}

	root := newRootCmd(d)
	root.AddCommand(newListCmd(d))

	if err := root.Execute(); err != nil {
		// Cobra already printed the error to stderr.
		return 1
	}

	return 0
}

// newRootCmd builds the conversion command. Its flags are captured by the RunE
// closure together with d.
func newRootCmd(d *deps) *cobra.Command {
	var (
		amount float64
		from   string
		to     string
	)

	cmd := &cobra.Command{
		Use:   "go-ez-currency",
		Short: "Convert an amount between two currencies",
		Long: "go-ez-currency converts an amount from one currency to another using " +
			"live European Central Bank rates (via the Frankfurter API).",
		// SilenceUsage keeps the long help from being dumped on runtime errors;
		// the help is only useful for flag-parsing errors, which Cobra still shows.
		SilenceUsage:  true,
		SilenceErrors: false,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runConvert(cmd.Context(), d, amount, from, to)
		},
	}

	flags := cmd.Flags()
	flags.Float64Var(&amount, "amount", 0, "amount to convert")
	flags.StringVar(&from, "from", "", "source currency code, e.g. USD")
	flags.StringVar(&to, "to", "", "target currency code, e.g. EUR")

	// Declared so --config appears in help and is accepted; the value is read
	// directly from os.Args before Cobra runs (see configPathFromArgs).
	cmd.PersistentFlags().String("config", "", "path to config file")

	for _, name := range []string{"amount", "from", "to"} {
		if err := cmd.MarkFlagRequired(name); err != nil {
			panic(fmt.Sprintf("mark flag %q required: %v", name, err))
		}
	}

	return cmd
}

// runConvert validates the currencies, fetches the rate and renders the result.
func runConvert(ctx context.Context, d *deps, amount float64, fromRaw, toRaw string) error {
	from, err := currency.Normalize(fromRaw)
	if err != nil {
		return fmt.Errorf("--from %q: %w", fromRaw, err)
	}

	to, err := currency.Normalize(toRaw)
	if err != nil {
		return fmt.Errorf("--to %q: %w", toRaw, err)
	}

	if err := currency.IsAllowed(from, d.cfg.Currencies); err != nil {
		return fmt.Errorf("--from %s: %w", from, err)
	}

	if err := currency.IsAllowed(to, d.cfg.Currencies); err != nil {
		return fmt.Errorf("--to %s: %w", to, err)
	}

	rate, err := d.provider.GetRate(ctx, from, to)
	if err != nil {
		// The provider already annotates with the from->to pair; don't repeat it.
		return err
	}

	d.out.Result(amount, from, rate)

	return nil
}

// configPathFromArgs extracts the value of --config / --config=PATH from raw
// CLI args. We need the path before Cobra parses flags so config.Load can run
// while the dependency graph is being built. An empty result means "use the
// default location".
func configPathFromArgs(args []string) string {
	const flag = "--config"

	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == flag:
			if i+1 < len(args) {
				return args[i+1]
			}
		case len(arg) > len(flag)+1 && arg[:len(flag)+1] == flag+"=":
			return arg[len(flag)+1:]
		}
	}

	return ""
}
