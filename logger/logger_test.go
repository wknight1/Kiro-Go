package logger

import (
	"bytes"
	"strings"
	"testing"
)

func TestParseLevelAllValues(t *testing.T) {
	cases := []struct {
		input string
		want  Level
		ok    bool
	}{
		{"debug", LevelDebug, true},
		{"DEBUG", LevelDebug, true},
		{"trace", LevelDebug, true},
		{"info", LevelInfo, true},
		{"INFO", LevelInfo, true},
		{"warn", LevelWarn, true},
		{"WARNING", LevelWarn, true},
		{"error", LevelError, true},
		{"ERR", LevelError, true},
		{"", LevelInfo, false},
		{"unknown", LevelInfo, false},
		{"  info  ", LevelInfo, true},
	}

	for _, c := range cases {
		got, ok := ParseLevel(c.input)
		if ok != c.ok {
			t.Errorf("ParseLevel(%q) ok=%v, want %v", c.input, ok, c.ok)
		}
		if got != c.want {
			t.Errorf("ParseLevel(%q) = %v, want %v", c.input, got, c.want)
		}
	}
}

func TestLevelName(t *testing.T) {
	cases := []struct{ level Level; want string }{
		{LevelDebug, "debug"},
		{LevelInfo, "info"},
		{LevelWarn, "warn"},
		{LevelError, "error"},
		{Level(99), "info"}, // unknown falls back to info
	}
	for _, c := range cases {
		if got := LevelName(c.level); got != c.want {
			t.Errorf("LevelName(%v) = %q, want %q", c.level, got, c.want)
		}
	}
}

func TestSetAndGetLevel(t *testing.T) {
	original := GetLevel()
	defer SetLevel(original)

	SetLevel(LevelDebug)
	if got := GetLevel(); got != LevelDebug {
		t.Errorf("GetLevel() = %v, want LevelDebug", got)
	}

	SetLevel(LevelError)
	if got := GetLevel(); got != LevelError {
		t.Errorf("GetLevel() = %v, want LevelError", got)
	}
}

func TestInitFromEnv(t *testing.T) {
	original := GetLevel()
	defer SetLevel(original)

	t.Setenv("LOG_LEVEL", "debug")
	Init("info")
	if got := GetLevel(); got != LevelDebug {
		t.Errorf("Init with LOG_LEVEL=debug: GetLevel() = %v, want LevelDebug", got)
	}
}

func TestInitFallback(t *testing.T) {
	original := GetLevel()
	defer SetLevel(original)

	t.Setenv("LOG_LEVEL", "")
	Init("warn")
	if got := GetLevel(); got != LevelWarn {
		t.Errorf("Init fallback warn: GetLevel() = %v, want LevelWarn", got)
	}
}

func TestInitInvalidFallback(t *testing.T) {
	original := GetLevel()
	defer SetLevel(original)

	t.Setenv("LOG_LEVEL", "")
	// Invalid fallback: level should remain unchanged
	Init("invalid")
	if got := GetLevel(); got != original {
		t.Errorf("Init invalid fallback: level changed to %v, want %v", got, original)
	}
}

func TestLoggingOutputFiltered(t *testing.T) {
	original := GetLevel()
	defer SetLevel(original)

	var buf bytes.Buffer
	SetOutput(&buf)
	defer SetOutput(nil) // restore to os.Stdout/Stderr after test

	SetLevel(LevelWarn)
	Debugf("should not appear")
	Infof("should not appear either")
	Warnf("this should appear: %s", "yes")
	Errorf("this too: %d", 42)

	out := buf.String()
	if strings.Contains(out, "should not appear") {
		t.Errorf("debug/info output leaked through warn-level filter: %s", out)
	}
	if !strings.Contains(out, "this should appear") {
		t.Errorf("warn output missing: %s", out)
	}
	if !strings.Contains(out, "this too") {
		t.Errorf("error output missing: %s", out)
	}
}

func TestDebugLevelShowsAll(t *testing.T) {
	original := GetLevel()
	defer SetLevel(original)

	var buf bytes.Buffer
	SetOutput(&buf)
	defer SetOutput(nil)

	SetLevel(LevelDebug)
	Debugf("debug-msg")
	Infof("info-msg")
	Warnf("warn-msg")

	out := buf.String()
	for _, want := range []string{"debug-msg", "info-msg", "warn-msg"} {
		if !strings.Contains(out, want) {
			t.Errorf("debug level: %q not found in output: %s", want, out)
		}
	}
}
