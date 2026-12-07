package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/axonops/cqlai/internal/batch"
	"github.com/axonops/cqlai/internal/logger"
	"github.com/axonops/cqlai/internal/mcp"
	"github.com/axonops/cqlai/internal/telemetry"
	"github.com/axonops/cqlai/internal/ui"
	"github.com/axonops/cqlai/internal/vault"
	"github.com/spf13/pflag"
	"golang.org/x/term"
)

// Version is set via ldflags at build time
var Version = "dev"

func main() {
	// Dependencies that write to the standard logger would draw over the TUI.
	log.SetOutput(io.Discard)
	telemetry.SetServiceVersion(Version)

	// `cqlai mcp` is a server on stdin and stdout, with flags of its own. It
	// goes first: stdin is not a terminal there, which below means batch mode,
	// and nothing may prompt on it.
	if len(os.Args) > 1 && os.Args[1] == "mcp" {
		options, carryOn, code := mcp.ParseOptions(os.Args[2:], os.Stderr)
		if !carryOn {
			exit(code)
		}
		startTelemetry(envTrue("CQLAI_OTEL"))
		if options.Headless {
			code := mcp.RunHeadless(options, Version)
			vault.RevokeAll()
			exit(code)
		}

		// The terminal app, serving MCP for whichever connection is picked
		// in it.
		m, err := ui.NewMainModelWithConnectionOptions(ui.ConnectionOptions{
			ConfigFile:          options.ConfigFile,
			ConnectTimeout:      options.ConnectTimeout,
			RequestTimeout:      options.RequestTimeout,
			Debug:               options.Debug,
			RequireConfirmation: true,
			MCP:                 &options,
			Version:             Version,
		})
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error creating model: %v\n", err)
			exit(1)
		}
		err = runInteractive(m)
		m.CloseMCP()
		vault.RevokeAll()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error starting program: %v", err)
			exit(1)
		}
		exit(0)
	}

	// Parse command-line flags using pflag for POSIX/GNU-style flags
	var (
		host                  string
		port                  int
		keyspace              string
		username              string
		password              string
		vaultPath             string
		noConfirm             bool
		connectTimeout        int
		requestTimeout        int
		debug                 bool
		ssl                   bool
		sslNoHostVerification bool
		sslInsecureSkipVerify bool
		consistency           string
		execute               string
		executeFile           string
		format                string
		output                string
		noHeader              bool
		fieldSep              string
		pageSize              int
		otelEnabled           bool
		configFile            string
		version               bool
		help                  bool
	)

	// Connection flags
	pflag.StringVar(&host, "host", "", "Cassandra host (overrides config)")
	pflag.IntVar(&port, "port", 0, "Cassandra port (overrides config)")
	pflag.StringVarP(&keyspace, "keyspace", "k", "", "Default keyspace (overrides config)")
	pflag.StringVarP(&username, "username", "u", "", "Username for authentication (overrides config)")
	pflag.StringVarP(&password, "password", "p", "", "Password for authentication (overrides config)")
	pflag.StringVar(&vaultPath, "vault-path", "", "Read the username and password from this Vault/OpenBao path, e.g. database/creds/myrole (needs VAULT_ADDR and VAULT_TOKEN, or BAO_ADDR and BAO_TOKEN)")
	pflag.BoolVar(&noConfirm, "no-confirm", false, "Disable confirmation prompts for dangerous commands")
	pflag.IntVar(&connectTimeout, "connect-timeout", 10, "Connection timeout in seconds")
	pflag.IntVar(&requestTimeout, "request-timeout", 10, "Request timeout in seconds")
	pflag.BoolVar(&debug, "debug", false, "Enable debug logging")
	pflag.BoolVar(&ssl, "ssl", false, "Enable SSL/TLS connection")
	pflag.BoolVar(&sslNoHostVerification, "no-ssl-host-verification", false, "Disable SSL hostname verification")
	pflag.BoolVar(&sslInsecureSkipVerify, "ssl-insecure-skip-verify", false, "Skip SSL certificate verification (not recommended for production)")
	pflag.StringVar(&consistency, "consistency", "", "Default consistency level (e.g., ONE, QUORUM, LOCAL_QUORUM)")
	pflag.StringVar(&configFile, "config-file", "", "Path to config file (overrides default locations)")
	pflag.BoolVar(&otelEnabled, "otel", false, "Send OpenTelemetry spans for CQL requests (exporter set with OTEL_* variables)")

	// Batch mode flags (compatible with cqlsh)
	pflag.StringVarP(&execute, "execute", "e", "", "Execute CQL statement and exit")
	pflag.StringVarP(&executeFile, "file", "f", "", "Execute CQL from file and exit")
	pflag.StringVar(&format, "format", "ascii", "Output format: ascii, json, csv, table")
	pflag.StringVar(&output, "output", "", "Write batch output to a new file instead of stdout")
	pflag.BoolVar(&noHeader, "no-header", false, "Don't output column headers (CSV format)")
	pflag.StringVar(&fieldSep, "field-separator", ",", "Field separator for CSV output")
	pflag.IntVar(&pageSize, "page-size", 100, "Pagination size for batch mode")

	// Version and help flags
	pflag.BoolVarP(&version, "version", "V", false, "Print version and exit")
	pflag.BoolVarP(&help, "help", "h", false, "Show help message")

	pflag.Parse()

	// Handle positional arguments for cqlsh compatibility (cqlai [host] [port])
	args := pflag.Args()

	if len(args) > 2 {
		fmt.Fprintf(os.Stderr, "Error: unexpected positional arguments: %v\nUsage: cqlai [options] [host [port]]\n", args[2:])
		exit(1)
	}

	for i, val := range args {
		switch i {
		case 0: // Host
			if host == "" {
				host = val
			} else {
				fmt.Fprintf(os.Stderr, "Warning: positional argument %q ignored (host already set)\n", val)
			}
		case 1: // Port
			if port != 0 {
				fmt.Fprintf(os.Stderr, "Warning: positional argument %q ignored (port already set)\n", val)
				continue
			}
			p, err := strconv.Atoi(val)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error: invalid port number %q\n", val)
				exit(1)
			}
			port = p
		}
	}

	// Handle help flag
	if help {
		fmt.Println("cqlai - A modern Cassandra CQL shell with AI assistance")
		fmt.Println()
		fmt.Println("Usage: cqlai [options] [host [port]]")
		fmt.Println("       cqlai mcp [options]    the shell, serving MCP to an AI client (cqlai mcp --help)")
		fmt.Println()
		pflag.PrintDefaults()
		exit(0)
	}

	// Handle version flag
	if version {
		fmt.Printf("cqlai version %s\n", Version)
		exit(0)
	}

	// Batch mode also handles commands piped through stdin.
	isBatchMode := execute != "" || executeFile != "" || !isTerminal()
	if pflag.CommandLine.Changed("output") && (output == "" || !isBatchMode) {
		fmt.Fprintln(os.Stderr, "Error: --output requires a file path and batch input (-e, -f or stdin)")
		exit(1)
	}

	// Validate --format value
	switch strings.ToLower(format) {
	case "ascii", "json", "csv", "table":
		// valid
	default:
		fmt.Fprintf(os.Stderr, "Error: invalid output format %q (valid: ascii, json, csv, table)\n", format)
		exit(1)
	}

	// Validate --consistency value if provided
	if consistency != "" {
		switch strings.ToUpper(consistency) {
		case "ANY", "ONE", "TWO", "THREE", "QUORUM", "ALL",
			"LOCAL_QUORUM", "EACH_QUORUM", "LOCAL_ONE", "SERIAL", "LOCAL_SERIAL":
			consistency = strings.ToUpper(consistency)
		default:
			fmt.Fprintf(os.Stderr, "Error: invalid consistency level %q (valid: ANY, ONE, TWO, THREE, QUORUM, ALL, LOCAL_QUORUM, EACH_QUORUM, LOCAL_ONE, SERIAL, LOCAL_SERIAL)\n", consistency)
			exit(1)
		}
	}

	// Override with environment variables if command-line flags not set
	// This allows users to set CQLAI_* env vars as an alternative to flags
	if configFile == "" {
		if envConfigFile := os.Getenv("CQLAI_CONFIG_FILE"); envConfigFile != "" {
			configFile = envConfigFile
		}
	}
	if host == "" {
		if envHost := os.Getenv("CQLAI_HOST"); envHost != "" {
			host = envHost
		}
	}
	if port == 0 {
		if envPort := os.Getenv("CQLAI_PORT"); envPort != "" {
			if p, err := strconv.Atoi(envPort); err == nil {
				port = p
			}
		}
	}
	if keyspace == "" {
		if envKeyspace := os.Getenv("CQLAI_KEYSPACE"); envKeyspace != "" {
			keyspace = envKeyspace
		}
	}
	if username == "" {
		if envUsername := os.Getenv("CQLAI_USERNAME"); envUsername != "" {
			username = envUsername
		}
	}
	if !debug {
		if envDebug := os.Getenv("CQLAI_DEBUG"); envDebug != "" {
			debug = envDebug == "true" || envDebug == "1"
		}
	}
	if !pflag.CommandLine.Changed("connect-timeout") {
		if envTimeout := os.Getenv("CQLAI_CONNECT_TIMEOUT"); envTimeout != "" {
			if t, err := strconv.Atoi(envTimeout); err == nil {
				connectTimeout = t
			}
		}
	}
	if !pflag.CommandLine.Changed("request-timeout") {
		if envTimeout := os.Getenv("CQLAI_REQUEST_TIMEOUT"); envTimeout != "" {
			if t, err := strconv.Atoi(envTimeout); err == nil {
				requestTimeout = t
			}
		}
	}
	if !otelEnabled {
		otelEnabled = envTrue("CQLAI_OTEL")
	}
	if !noConfirm {
		if envNoConfirm := os.Getenv("CQLAI_NO_CONFIRM"); envNoConfirm != "" {
			noConfirm = envNoConfirm == "true" || envNoConfirm == "1"
		}
	}
	// Batch mode environment variables
	if execute == "" {
		if envExecute := os.Getenv("CQLAI_EXECUTE"); envExecute != "" {
			execute = envExecute
		}
	}
	if executeFile == "" {
		if envFile := os.Getenv("CQLAI_FILE"); envFile != "" {
			executeFile = envFile
		}
	}
	if !pflag.CommandLine.Changed("format") {
		if envFormat := os.Getenv("CQLAI_FORMAT"); envFormat != "" {
			format = envFormat
		}
	}
	if !noHeader {
		if envNoHeader := os.Getenv("CQLAI_NO_HEADER"); envNoHeader != "" {
			noHeader = envNoHeader == "true" || envNoHeader == "1"
		}
	}
	if !pflag.CommandLine.Changed("field-separator") {
		if envFieldSep := os.Getenv("CQLAI_FIELD_SEPARATOR"); envFieldSep != "" {
			fieldSep = envFieldSep
		}
	}
	if !pflag.CommandLine.Changed("page-size") {
		if envPageSize := os.Getenv("CQLAI_PAGE_SIZE"); envPageSize != "" {
			if ps, err := strconv.Atoi(envPageSize); err == nil {
				pageSize = ps
			}
		}
	}

	if vaultPath == "" {
		vaultPath = os.Getenv("CQLAI_VAULT_PATH")
	}

	// Check password environment variable before interactive prompt
	// Precedence: CLI flag (-p) > env var > interactive prompt
	if password == "" {
		if envPass := os.Getenv("CQLAI_PASSWORD"); envPass != "" {
			password = envPass
		}
	}

	// SSL host verification and insecure skip verify env vars
	// CLI flags take priority; env vars only apply if the flag was not explicitly set
	if !pflag.CommandLine.Changed("no-ssl-host-verification") {
		if envVal := os.Getenv("CQLAI_NO_SSL_HOST_VERIFICATION"); envVal != "" {
			sslNoHostVerification = envVal == "true" || envVal == "1"
		}
	}
	if !pflag.CommandLine.Changed("ssl-insecure-skip-verify") {
		if envVal := os.Getenv("CQLAI_SSL_INSECURE_SKIP_VERIFY"); envVal != "" {
			sslInsecureSkipVerify = envVal == "true" || envVal == "1"
		}
	}

	// Prompt for password interactively only if still empty and username was provided
	if username != "" && password == "" && vaultPath == "" && isTerminal() {
		fmt.Fprintf(os.Stderr, "Password: ")
		passwordBytes, err := term.ReadPassword(int(os.Stdin.Fd())) //nolint:gosec // G115: fd conversion is safe on all supported platforms
		fmt.Fprintln(os.Stderr)                                     // Print newline after password input
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error reading password: %v\n", err)
			exit(1)
		}
		password = string(passwordBytes)
	}

	// Build optional SSL flag pointers — only override config when explicitly set
	var sslNoHostVerificationPtr *bool
	if pflag.CommandLine.Changed("no-ssl-host-verification") || os.Getenv("CQLAI_NO_SSL_HOST_VERIFICATION") != "" {
		v := !sslNoHostVerification
		sslNoHostVerificationPtr = &v
	}
	var sslInsecureSkipVerifyPtr *bool
	if pflag.CommandLine.Changed("ssl-insecure-skip-verify") || os.Getenv("CQLAI_SSL_INSECURE_SKIP_VERIFY") != "" {
		v := sslInsecureSkipVerify
		sslInsecureSkipVerifyPtr = &v
	}

	// Create connection options
	connOptions := ui.ConnectionOptions{
		Host:                  host,
		Port:                  port,
		Keyspace:              keyspace,
		Username:              username,
		Password:              password,
		VaultPath:             vaultPath,
		RequireConfirmation:   !noConfirm,
		ConnectTimeout:        connectTimeout,
		RequestTimeout:        requestTimeout,
		Debug:                 debug,
		ConfigFile:            configFile,
		SSL:                   ssl,
		SSLHostVerification:   sslNoHostVerificationPtr,
		SSLInsecureSkipVerify: sslInsecureSkipVerifyPtr,
		Consistency:           consistency,
		PageSize:              pageSize,
	}

	startTelemetry(otelEnabled)

	if isBatchMode {
		revokeOnSignal()

		// Batch mode execution
		batchOptions := &batch.Options{
			Execute:     execute,
			File:        executeFile,
			Format:      batch.OutputFormat(strings.ToLower(format)),
			NoHeader:    noHeader,
			FieldSep:    fieldSep,
			PageSize:    pageSize,
			ConnOptions: connOptions,
		}

		err := withBatchOutput(output, os.Stdout, func(writer io.Writer) error {
			executor, err := batch.NewExecutor(batchOptions, writer)
			if err != nil {
				return err
			}
			defer func() { _ = executor.Close() }()

			if execute != "" { //nolint:gocritic // more readable as if
				return executor.ExecuteMulti(execute)
			} else if executeFile != "" {
				return executor.ExecuteFile(executeFile)
			}
			return executor.ExecuteStdin()
		})
		vault.RevokeAll()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			exit(1)
		}
	} else {
		// Interactive mode - use Bubble Tea UI
		m, err := ui.NewMainModelWithConnectionOptions(connOptions)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error creating model: %v\n", err)
			exit(1)
		}

		err = runInteractive(m)
		vault.RevokeAll()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error starting program: %v", err)
			exit(1)
		}
	}
	exit(0)
}

// batchFileWriter keeps the first write failure. Some batch formatters stream
// through fmt.Fprint and do not propagate write errors themselves.
type batchFileWriter struct {
	file io.Writer
	err  error
}

func (w *batchFileWriter) Write(p []byte) (int, error) {
	if w.err != nil {
		return 0, w.err
	}
	n, err := w.file.Write(p)
	if err == nil && n != len(p) {
		err = io.ErrShortWrite
	}
	w.err = err
	return n, err
}

func withBatchOutput(path string, stdout io.Writer, run func(io.Writer) error) error {
	if path == "" {
		return run(stdout)
	}
	// An export may include sensitive data. Create it for the current user,
	// and never truncate an existing file (which might be the input script).
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600) //nolint:gosec // G304: the path is the user's own --output
	if err != nil {
		return fmt.Errorf("open batch output: %w", err)
	}
	writer := &batchFileWriter{file: file}
	runErr := run(writer)
	closeErr := file.Close()
	if writer.err != nil && !errors.Is(runErr, writer.err) {
		runErr = errors.Join(runErr, writer.err)
	}
	return errors.Join(runErr, closeErr)
}

// startTelemetry starts OpenTelemetry tracing when the flag or CQLAI_OTEL asks
// for it. "otel" in cqlai.json is read when the session connects instead,
// since that is where the file is loaded.
func startTelemetry(enabled bool) {
	if !enabled {
		return
	}
	if err := telemetry.Start(context.Background()); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		exit(1)
	}
}

// exit sends the spans still waiting to be exported, then exits. os.Exit
// skips deferred calls, so every way out of main goes through here.
func exit(code int) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	if err := telemetry.Shutdown(ctx); err != nil {
		// Not printed: stderr is the screen or the output.
		logger.DebugfToFile("Telemetry", "spans not all sent: %v", err)
	}
	cancel()
	os.Exit(code)
}

// envTrue reports whether the environment variable is "true" or "1".
func envTrue(name string) bool {
	v := os.Getenv(name)
	return v == "true" || v == "1"
}

// runInteractive runs the Bubble Tea UI.
//
// It exists so the alternate scroll mode set up in the model's Init has a defer
// to undo it on the way out, whether that is a clean quit, an error or a panic.
func runInteractive(m tea.Model) error {
	// v2 has no startup flags for terminal state: the alternate screen and the
	// mouse mode are fields on the View returned each render. See MainModel.View,
	// which asks for the alternate screen and leaves the mouse to the terminal.
	p := tea.NewProgram(m)

	// Without this, kill -TERM or a hangup ended the shell before its Vault
	// lease was revoked.
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGTERM, syscall.SIGHUP)
	defer signal.Stop(signals)
	done := make(chan struct{})
	defer close(done)
	go func() {
		select {
		case <-signals:
			p.Quit()
		case <-done:
		}
	}()

	// Give the wheel back to the terminal however we leave. Bubble Tea already
	// restores the alternate screen and mouse state itself.
	defer ui.DisableAlternateScroll()
	defer ui.ResetMouseReporting()

	_, err := p.Run()
	return err
}

// revokeOnSignal revokes any Vault lease before TERM or HUP ends the process.
// Ctrl+C is left to batch mode, which stops the running statement with it.
func revokeOnSignal() {
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGTERM, syscall.SIGHUP)
	go func() {
		sig := <-signals
		vault.RevokeAll()
		code := 1
		if s, ok := sig.(syscall.Signal); ok {
			code = 128 + int(s)
		}
		exit(code)
	}()
}

// isTerminal checks if stdin is a terminal
func isTerminal() bool {
	fileInfo, err := os.Stdin.Stat()
	if err != nil {
		return true // Assume terminal if we can't stat
	}
	return fileInfo.Mode()&os.ModeCharDevice != 0
}
