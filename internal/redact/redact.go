// Package redact keeps credentials out of logs, reports and JSON envelopes.
package redact

import (
	"net/url"
	"regexp"
	"strings"
)

var secretQuery = regexp.MustCompile(`(?i)(^|&)((?:password|passwd|secret|token|api_key|apikey|access_token)=)[^&\s]+`)

// DSN returns a connection string with its password replaced. Unparseable
// values are reduced to their scheme so an error can never echo a credential.
func DSN(value string) string {
	if value == "" {
		return ""
	}
	if parsed, err := url.Parse(value); err == nil && parsed.Scheme != "" {
		if parsed.User != nil {
			if _, hasPassword := parsed.User.Password(); hasPassword {
				parsed.User = url.UserPassword(parsed.User.Username(), "REDACTED")
			}
		}
		parsed.RawQuery = secretQuery.ReplaceAllString(parsed.RawQuery, "${1}${2}REDACTED")
		return parsed.String()
	}
	if strings.Contains(value, "@") {
		return "REDACTED@" + value[strings.LastIndex(value, "@")+1:]
	}
	return "REDACTED"
}

// Value replaces a non-empty secret with a stable marker.
func Value(value string) string {
	if value == "" {
		return ""
	}
	return "REDACTED"
}
