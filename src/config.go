package source

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"net/url"
	"strings"
	"time"
)

type Config struct {
	URL         string
	Method      string
	Connections int
	Duration    time.Duration
	HTMLPath    string
}

func Parse(args []string, output io.Writer) (*Config, error) {
	cfg := &Config{}

	fs := flag.NewFlagSet("gobench", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.StringVar(&cfg.HTMLPath, "html", "", "write HTML report with charts to this file")
	fs.IntVar(&cfg.Connections, "c", 10, "number of connections (virtual users)")
	fs.DurationVar(&cfg.Duration, "d", 10*time.Second, "test duration, e.g. 30s or 2m")
	fs.StringVar(&cfg.Method, "m", "GET", "HTTP method")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fs.SetOutput(output)
			_, _ = fmt.Fprintln(output, "Usage: gobench [options] <url>")
			fs.PrintDefaults()
		}
		return nil, err
	}

	if fs.NArg() != 1 {
		return nil, errors.New("expected exactly one URL, placed after all options")
	}
	cfg.URL = fs.Arg(0)
	cfg.Method = strings.ToUpper(cfg.Method)

	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}

func (c *Config) Validate() error {
	u, err := url.Parse(c.URL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fmt.Errorf("invalid URL %q: expected http:// or https:// and a host", c.URL)
	}
	switch c.Method {
	case "GET", "POST", "PUT", "PATCH", "DELETE", "HEAD":
	default:
		return fmt.Errorf("unsupported method %q", c.Method)
	}
	if c.Connections < 1 {
		return errors.New("connections (-c) must be at least 1")
	}
	if c.Duration <= 0 {
		return errors.New("duration (-d) must be positive")
	}
	return nil
}
