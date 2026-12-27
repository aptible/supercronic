package main

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"

	"github.com/aptible/supercronic/log/hook"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/require"
)

func TestLogMetadata(t *testing.T) {
	t.Setenv("SUPERCRONIC_TEST_ENV", "prod \"east\"\n北")
	t.Setenv("SUPERCRONIC_TEST_TAG", "")
	t.Setenv("SUPERCRONIC_TEST_EXTRA", "not requested")
	t.Setenv("SUPERCRONIC_TEST_UNSET", "")
	require.NoError(t, os.Unsetenv("SUPERCRONIC_TEST_UNSET"))

	fields := logMetadata{}
	require.NoError(t, fields.add("SUPERCRONIC_TEST_ENV"))
	require.NoError(t, fields.add("release.version=SUPERCRONIC_TEST_TAG"))
	require.NoError(t, fields.add("unused=SUPERCRONIC_TEST_UNSET"))

	logger := logrus.New()
	logger.SetFormatter(fields.formatter())
	t.Setenv("SUPERCRONIC_TEST_ENV", "changed after setup")

	var output bytes.Buffer
	logger.SetOutput(&output)
	logger.WithField("iteration", 3).Info("starting")

	var record logrus.Fields
	require.NoError(t, json.Unmarshal(output.Bytes(), &record))
	require.Equal(t, "prod \"east\"\n北", record["supercronic_test_env"])
	require.Equal(t, "", record["release.version"])
	require.NotContains(t, record, "unused")
	require.NotContains(t, record, "supercronic_test_extra")
	require.Equal(t, "starting", record["msg"])
	require.Equal(t, "info", record["level"])
	require.Equal(t, float64(3), record["iteration"])
}

func TestLogMetadataInvalid(t *testing.T) {
	for _, spec := range []string{"", "=", "=ENV", "field=", "field=A=B", " FIELD", "MSG", "time=NOW", "level=X", "job.command=X", "iteration=COUNT", "channel=OUTPUT"} {
		fields := logMetadata{}
		require.Error(t, fields.add(spec), spec)
		require.Empty(t, fields)
	}

	fields := logMetadata{}
	require.NoError(t, fields.add("SERVICE"))
	require.Error(t, fields.add("service=OTHER"))
}

func TestLogMetadataSplitStreams(t *testing.T) {
	t.Setenv("SUPERCRONIC_TEST_SERVICE", "worker")
	fields := logMetadata{}
	require.NoError(t, fields.add("service=SUPERCRONIC_TEST_SERVICE"))

	logger := logrus.New()
	logger.SetFormatter(fields.formatter())
	var out, errs bytes.Buffer
	hook.RegisterSplitLogger(logger, &out, &errs)
	logger.Info("starting")
	logger.WithField("service", "job").Warn("late")

	require.Contains(t, out.String(), `"service":"worker"`)
	require.Contains(t, errs.String(), `"service":"job"`)
	require.NotContains(t, errs.String(), "worker")
}

func TestLogMetadataDoesNotMutateEntry(t *testing.T) {
	t.Setenv("SUPERCRONIC_TEST_SERVICE", "worker")
	fields := logMetadata{}
	require.NoError(t, fields.add("service=SUPERCRONIC_TEST_SERVICE"))
	entry := logrus.NewEntry(logrus.New()).WithField("job.position", 2)
	_, err := fields.formatter().Format(entry)
	require.NoError(t, err)
	require.Equal(t, logrus.Fields{"job.position": 2}, entry.Data)
}
