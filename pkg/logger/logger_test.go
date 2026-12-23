package logger

import (
	"bytes"
	"errors"
	"log/slog"
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
)

var timePrefix = regexp.MustCompile(`^\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2} `)

func TestHandlerFormat(t *testing.T) {
	tests := []struct {
		name string
		log  func(l *slog.Logger)
		want string
	}{
		{
			name: "message only",
			log:  func(l *slog.Logger) { l.Info("Setting up Odoo") },
			want: "INFO Setting up Odoo\n",
		},
		{
			name: "attributes",
			log: func(l *slog.Logger) {
				l.Error("Error running command", "command", "chmod ugo+rwxt /tmp", "error", errors.New("exit status 1"))
			},
			want: `ERROR Error running command command="chmod ugo+rwxt /tmp" error="exit status 1"` + "\n",
		},
		{
			name: "logger attributes and groups",
			log: func(l *slog.Logger) {
				l.With("file", "odoo.conf").WithGroup("git").Warn("Cannot run git", "repo", "/home/odoo/instance")
			},
			want: "WARN Cannot run git file=odoo.conf git.repo=/home/odoo/instance\n",
		},
		{
			name: "empty value",
			log:  func(l *slog.Logger) { l.Info("Autostart", "value", "") },
			want: `INFO Autostart value=""` + "\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			tt.log(slog.New(NewHandler(&buf, slog.LevelInfo)))
			line := buf.String()
			assert.Regexp(t, timePrefix, line)
			assert.Equal(t, tt.want, timePrefix.ReplaceAllString(line, ""))
		})
	}
}

func TestHandlerLevel(t *testing.T) {
	var buf bytes.Buffer
	l := slog.New(NewHandler(&buf, slog.LevelInfo))
	l.Debug("hidden")
	assert.Empty(t, buf.String())

	l = slog.New(NewHandler(&buf, slog.LevelDebug))
	l.Debug("shown")
	assert.Contains(t, buf.String(), "DEBUG shown")
}
