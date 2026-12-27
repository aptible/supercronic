package main

import (
	"fmt"
	"maps"
	"os"
	"strings"

	"github.com/sirupsen/logrus"
)

// logMetadata maps JSON field names to environment variable names.
type logMetadata map[string]string

func (m logMetadata) add(spec string) error {
	field, variable, named := strings.Cut(spec, "=")
	if !named {
		field, variable = strings.ToLower(spec), spec
	}
	if field == "" || variable == "" || strings.Contains(variable, "=") || strings.ContainsAny(spec, " \t\r\n") {
		return fmt.Errorf("expected ENV or field=ENV")
	}
	switch field {
	case "time", "level", "msg", "logrus_error", "job.schedule", "job.command", "job.position", "iteration", "channel":
		return fmt.Errorf("reserved log field %q", field)
	}
	if _, exists := m[field]; exists {
		return fmt.Errorf("duplicate log field %q", field)
	}
	m[field] = variable
	return nil
}

func (m logMetadata) formatter() logrus.Formatter {
	fields := logrus.Fields{}
	for field, variable := range m {
		if value, ok := os.LookupEnv(variable); ok {
			fields[field] = value
		}
	}
	if len(fields) == 0 {
		return &logrus.JSONFormatter{}
	}
	return &metadataFormatter{fields: fields}
}

type metadataFormatter struct {
	logrus.JSONFormatter
	fields logrus.Fields
}

func (f *metadataFormatter) Format(entry *logrus.Entry) ([]byte, error) {
	// Only enrich the serialized output. Hooks such as Sentry should still
	// receive the original entry, and job-specific fields take precedence.
	enriched := *entry
	enriched.Data = maps.Clone(f.fields)
	maps.Copy(enriched.Data, entry.Data)
	return f.JSONFormatter.Format(&enriched)
}
