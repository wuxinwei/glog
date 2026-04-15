package glog

import (
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestGlog_New(t *testing.T) {
	// Default level should be LogLevelError: only Errorf produces output
	l := New(false)
	assert.Equal(t, "", l.Debugf("test"), "New logger should suppress debug")
	assert.Equal(t, "", l.Infof("test"), "New logger should suppress info")
	assert.Equal(t, "", l.Warnf("test"), "New logger should suppress warn")
	assert.Equal(t, "[LOG][ERROR]: test", l.Errorf("test"), "New logger should pass error")
}

func TestGlog_SetLevel(t *testing.T) {
	l := New(false)

	l.SetLevel(LogLevelError)
	assert.Nilf(t, l.SetLevel(LogLevelDebug), "Want: nil, Got: %s", l.SetLevel(LogLevelDebug))
	assert.Nilf(t, l.SetLevel(LogLevelInfo), "Want: nil, Got: %s", l.SetLevel(LogLevelInfo))
	assert.Nilf(t, l.SetLevel(LogLevelWarn), "Want: nil, Got: %s", l.SetLevel(LogLevelWarn))
	assert.Nilf(t, l.SetLevel(LogLevelError), "Want: nil, Got: %s", l.SetLevel(LogLevelError))
}

func TestGlog_SetLevel_Invalid(t *testing.T) {
	l := New(false)

	err := l.SetLevel(-1)
	assert.NotNil(t, err, "SetLevel(-1) should return an error")

	err = l.SetLevel(LogLevelError + 1)
	assert.NotNil(t, err, "SetLevel(4) should return an error")
}

func TestGlog_SetInterval(t *testing.T) {
	l := New(false)

	// Values below the minimum should be clamped to 10
	l.SetInterval(0)
	assert.Equal(t, 10, l.interval, "interval below minimum should be clamped to 10")

	l.SetInterval(5)
	assert.Equal(t, 10, l.interval, "interval below minimum should be clamped to 10")

	// Values at or above the minimum should be used as-is
	l.SetInterval(10)
	assert.Equal(t, 10, l.interval, "interval of 10 should be accepted")

	l.SetInterval(30)
	assert.Equal(t, 30, l.interval, "interval of 30 should be accepted")
}

func TestGlog_SetReload(t *testing.T) {
	l := New(false)
	l.SetReload(true)
	assert.True(t, l.isReload, "isReload should be true after SetReload(true)")

	l.SetReload(false)
	assert.False(t, l.isReload, "isReload should be false after SetReload(false)")
}

func TestGlog_FormatArgs(t *testing.T) {
	l := New(false)
	l.SetLevel(LogLevelDebug)

	assert.Equal(t, "[LOG][DEBUG]: hello world 42", l.Debugf("hello %s %d", "world", 42))
	assert.Equal(t, "[LOG][INFO]: count=7", l.Infof("count=%d", 7))
	assert.Equal(t, "[LOG][WARN]: val=3.14", l.Warnf("val=%.2f", 3.14159))
	assert.Equal(t, "[LOG][ERROR]: x=true", l.Errorf("x=%v", true))
}

func TestGlog_Debugf(t *testing.T) {
	l := New(false)

	// Test debug level
	l.SetLevel(LogLevelDebug)
	assert.Equal(t, "[LOG][DEBUG]: test", l.Debugf("test"), "them should be equal")
	assert.Equal(t, "[LOG][INFO]: test", l.Infof("test"), "them should be equal")
	assert.Equal(t, "[LOG][WARN]: test", l.Warnf("test"), "them should be equal")
	assert.Equal(t, "[LOG][ERROR]: test", l.Errorf("test"), "them should be equal")
}

func TestGlog_Infof(t *testing.T) {
	l := New(false)

	// Test info level
	l.SetLevel(LogLevelInfo)
	assert.Equal(t, "", l.Debugf("test"), "them should be equal")
	assert.Equal(t, "[LOG][INFO]: test", l.Infof("test"), "them should be equal")
	assert.Equal(t, "[LOG][WARN]: test", l.Warnf("test"), "them should be equal")
	assert.Equal(t, "[LOG][ERROR]: test", l.Errorf("test"), "them should be equal")
}

func TestGlog_Warnf(t *testing.T) {
	l := New(false)

	// Test warn level
	l.SetLevel(LogLevelWarn)
	assert.Equal(t, "", l.Debugf("test"), "them should be equal")
	assert.Equal(t, "", l.Infof("test"), "them should be equal")
	assert.Equal(t, "[LOG][WARN]: test", l.Warnf("test"), "them should be equal")
	assert.Equal(t, "[LOG][ERROR]: test", l.Errorf("test"), "them should be equal")
}

func TestGlog_Errorf(t *testing.T) {
	l := New(false)

	// Test error level
	l.SetLevel(LogLevelError)
	assert.Equal(t, "", l.Debugf("test"), "them should be equal")
	assert.Equal(t, "", l.Infof("test"), "them should be equal")
	assert.Equal(t, "", l.Warnf("test"), "them should be equal")
	assert.Equal(t, "[LOG][ERROR]: test", l.Errorf("test"), "them should be equal")
}

func TestGlog_ReloadLogLevel(t *testing.T) {
	l := New(true)

	// Test error level
	l.SetLevel(LogLevelDebug)
	assert.Equal(t, "[LOG][DEBUG]: test", l.Debugf("test"), "them should be equal")

	// Test change the log level when running
	os.Setenv("LOG_LEVEL", "ERROR")
	time.Sleep(11 * time.Second)
	assert.Equal(t, "", l.Debugf("test"), "them should be equal")
	assert.Equal(t, "[LOG][ERROR]: test", l.Errorf("test"), "them should be equal")

	os.Setenv("LOG_LEVEL", "DEBUG")
	time.Sleep(11 * time.Second)
	assert.Equal(t, "[LOG][DEBUG]: test", l.Debugf("test"), "them should be equal")
	assert.Equal(t, "[LOG][ERROR]: test", l.Errorf("test"), "them should be equal")
}

func TestGlog_ReloadLogLevel_InvalidEnv(t *testing.T) {
	l := New(true)
	l.SetLevel(LogLevelInfo)

	os.Setenv("LOG_LEVEL", "GARBAGE")
	time.Sleep(11 * time.Second)

	// Unrecognised value should leave level unchanged
	assert.Equal(t, "", l.Debugf("test"), "debug should still be suppressed after invalid env value")
	assert.Equal(t, "[LOG][INFO]: test", l.Infof("test"), "info should still be active after invalid env value")

	os.Unsetenv("LOG_LEVEL")
}
