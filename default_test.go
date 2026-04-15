package glog

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// resetDefault resets the package-level default logger to a known state before each test.
func resetDefault() {
	defaultLogger = New(false)
	defaultLogger.SetLevel(LogLevelError)
}

func TestDefault_SetLevel(t *testing.T) {
	resetDefault()

	assert.Nil(t, SetLevel(LogLevelDebug))
	assert.Nil(t, SetLevel(LogLevelInfo))
	assert.Nil(t, SetLevel(LogLevelWarn))
	assert.Nil(t, SetLevel(LogLevelError))
}

func TestDefault_SetLevel_Invalid(t *testing.T) {
	resetDefault()

	assert.NotNil(t, SetLevel(-1), "SetLevel(-1) should return an error")
	assert.NotNil(t, SetLevel(LogLevelError+1), "SetLevel(4) should return an error")
}

func TestDefault_SetReload(t *testing.T) {
	resetDefault()

	SetReload(true)
	assert.True(t, defaultLogger.isReload)

	SetReload(false)
	assert.False(t, defaultLogger.isReload)
}

func TestDefault_SetInterval(t *testing.T) {
	resetDefault()

	SetInterval(5)
	assert.Equal(t, 10, defaultLogger.interval, "interval below minimum should be clamped to 10")

	SetInterval(60)
	assert.Equal(t, 60, defaultLogger.interval, "interval of 60 should be accepted")
}

func TestDefault_Debugf(t *testing.T) {
	resetDefault()
	SetLevel(LogLevelDebug)

	assert.Equal(t, "[LOG][DEBUG]: test", Debugf("test"))
	assert.Equal(t, "[LOG][INFO]: test", Infof("test"))
	assert.Equal(t, "[LOG][WARN]: test", Warnf("test"))
	assert.Equal(t, "[LOG][ERROR]: test", Errorf("test"))
}

func TestDefault_Infof(t *testing.T) {
	resetDefault()
	SetLevel(LogLevelInfo)

	assert.Equal(t, "", Debugf("test"))
	assert.Equal(t, "[LOG][INFO]: test", Infof("test"))
	assert.Equal(t, "[LOG][WARN]: test", Warnf("test"))
	assert.Equal(t, "[LOG][ERROR]: test", Errorf("test"))
}

func TestDefault_Warnf(t *testing.T) {
	resetDefault()
	SetLevel(LogLevelWarn)

	assert.Equal(t, "", Debugf("test"))
	assert.Equal(t, "", Infof("test"))
	assert.Equal(t, "[LOG][WARN]: test", Warnf("test"))
	assert.Equal(t, "[LOG][ERROR]: test", Errorf("test"))
}

func TestDefault_Errorf(t *testing.T) {
	resetDefault()
	SetLevel(LogLevelError)

	assert.Equal(t, "", Debugf("test"))
	assert.Equal(t, "", Infof("test"))
	assert.Equal(t, "", Warnf("test"))
	assert.Equal(t, "[LOG][ERROR]: test", Errorf("test"))
}

func TestDefault_FormatArgs(t *testing.T) {
	resetDefault()
	SetLevel(LogLevelDebug)

	assert.Equal(t, "[LOG][DEBUG]: hello world 42", Debugf("hello %s %d", "world", 42))
	assert.Equal(t, "[LOG][ERROR]: count=7", Errorf("count=%d", 7))
}
