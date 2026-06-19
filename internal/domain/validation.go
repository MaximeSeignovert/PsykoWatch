package domain

import (
	"net/url"
	"strings"
	"time"
)

const (
	DefaultConcurrency = 8
	MinConcurrency     = 1
	MaxConcurrency     = 50

	DefaultTimeoutMS = 5000
	MinTimeoutMS     = 100
	MaxTimeoutMS     = 30000

	MaxURLs = 100
)

func ValidateURLs(urls []string) error {
	if len(urls) == 0 {
		return ValidationError{Field: "urls", Message: "au moins une URL est requise"}
	}
	if len(urls) > MaxURLs {
		return ValidationError{Field: "urls", Message: "100 URLs maximum sont autorisees"}
	}

	for i, raw := range urls {
		if strings.TrimSpace(raw) == "" {
			return ValidationError{Field: "urls", Message: "une URL ne peut pas etre vide"}
		}

		parsed, err := url.ParseRequestURI(raw)
		if err != nil || parsed.Host == "" {
			return ValidationError{Field: "urls", Message: "URL invalide a l'index " + itoa(i)}
		}
		if parsed.Scheme != "http" && parsed.Scheme != "https" {
			return ValidationError{Field: "urls", Message: "schema http ou https requis a l'index " + itoa(i)}
		}
	}

	return nil
}

func NormalizeOptions(opts Options) (Options, error) {
	if opts.Concurrency == 0 {
		opts.Concurrency = DefaultConcurrency
	}
	if opts.TimeoutMS == 0 {
		opts.TimeoutMS = DefaultTimeoutMS
	}

	if opts.Concurrency < MinConcurrency || opts.Concurrency > MaxConcurrency {
		return Options{}, ValidationError{Field: "options.concurrency", Message: "doit etre entre 1 et 50"}
	}
	if opts.TimeoutMS < MinTimeoutMS || opts.TimeoutMS > MaxTimeoutMS {
		return Options{}, ValidationError{Field: "options.timeout_ms", Message: "doit etre entre 100 et 30000"}
	}

	return opts, nil
}

func AggregateSummary(results []CheckResult, startedAt time.Time) Summary {
	summary := Summary{
		Total:      len(results),
		DurationMS: time.Since(startedAt).Milliseconds(),
	}

	for _, result := range results {
		if result.OK {
			summary.Up++
			continue
		}
		summary.Down++
	}

	return summary
}

func itoa(v int) string {
	if v == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for v > 0 {
		i--
		buf[i] = byte('0' + v%10)
		v /= 10
	}
	return string(buf[i:])
}
