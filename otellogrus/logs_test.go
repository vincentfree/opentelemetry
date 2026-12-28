// Copyright 2023 Vincent Free
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package otellogrus

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"reflect"
	"testing"

	"github.com/sirupsen/logrus"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
)

func TestWithServiceName(t *testing.T) {
	serviceName := "test-service"
	_, span := otel.Tracer("test").Start(context.Background(), serviceName)

	out := captureWithLogOptions(t, []LogOption{WithServiceName(serviceName)}, func(logger *Logger) {
		logger.WithTracingContext(span).Info("test")
	})

	data := logToMap(t, out)

	idCheck(t, "traceID", data["traceID"], 32)
	idCheck(t, "spanID", data["spanID"], 16)

	if v, ok := data["service.name"].(string); !ok || v != serviceName {
		t.Errorf("expected service.name=%s, got: %v", serviceName, data["service.name"])
	}
}

func TestWithSpanID(t *testing.T) {
	id := "testSpanID"
	_, span := otel.Tracer("test").Start(context.Background(), "serviceName")
	// when a log with AddTracingContext is preformed
	out := captureWithLogOptions(t, []LogOption{WithSpanIDName(id)}, func(logger *Logger) {
		logger.WithTracingContext(span).Info("test")
	})

	data := logToMap(t, out)
	if _, ok := data[id]; !ok {
		t.Errorf("the log should have had a overwritten spanID but the field %s was not found. data: %s", id, data)
	}
}

func TestWithTraceID(t *testing.T) {
	id := "testTraceID"
	_, span := otel.Tracer("test").Start(context.Background(), "serviceName")
	// when a log with AddTracingContext is preformed
	out := captureWithLogOptions(t, []LogOption{WithTraceIDName(id)}, func(logger *Logger) {
		logger.WithTracingContext(span).Info("test")
	})

	data := logToMap(t, out)
	if _, ok := data[id]; !ok {
		t.Errorf("the log should have had a overwritten traceID but the field %s was not found. data: %s", id, data)
	}
}

func TestWithAttributes(t *testing.T) {
	_, span := otel.Tracer("test").Start(context.Background(), "serviceName")
	// when a log with AddTracingContext is preformed
	out := captureWithLogOptions(t, []LogOption{WithAttributes(attribute.String("test", "value"), attribute.Bool("isValid", true))}, func(logger *Logger) {
		logger.WithTracingContext(span).Info("test")
	})

	data := logToMap(t, out)

	if v, ok := data["trace.attribute.test"].(string); !ok {
		t.Errorf("attribute was not found")
	} else {
		if v != "value" {
			t.Error("the value of the attribute did not match")
		}
	}
	if v, ok := data["trace.attribute.isValid"].(bool); !ok {
		t.Errorf("attribute was not found")
	} else {
		if !v {
			t.Error("the value of the attribute did not match")
		}
	}
}

func TestWithAttributePrefix(t *testing.T) {
	_, span := otel.Tracer("test").Start(context.Background(), "serviceName")
	// when a log with AddTracingContext is preformed
	out := captureWithLogOptions(t, []LogOption{WithAttributes(attribute.String("test", "value")), WithAttributePrefix("testing")}, func(logger *Logger) {
		logger.WithTracingContext(span).Info("test")
	})

	data := logToMap(t, out)

	if v, ok := data["testing.test"].(string); !ok {
		t.Errorf("attribute was not found")
	} else {
		if v != "value" {
			t.Error("the value of the attribute did not match")
		}
	}
}

func TestAddTracingContextWithAttributes(t *testing.T) {
	localAttributes := []attribute.KeyValue{
		attribute.Float64("localFloat64", 42.0),
		attribute.Int64("localInt64", 42),
		attribute.BoolSlice("localBoolSlice", []bool{true}),
		attribute.Int64Slice("localInt64Slice", []int64{42}),
		attribute.Float64Slice("localFloat64Slice", []float64{42.0}),
		attribute.StringSlice("localStringSlice", []string{"test"}),
	}
	_, span := otel.Tracer("test").Start(context.Background(), "serviceName")
	// when a log with AddTracingContext is preformed
	out := captureWithLogOptions(t, []LogOption{WithAttributes(attribute.String("test", "value"))}, func(logger *Logger) {
		logger.WithTracingContextAndAttributes(span, localAttributes).Info("test")
	})

	data := logToMap(t, out)

	if v, ok := data["trace.attribute.test"].(string); !ok {
		t.Errorf("attribute was not found")
	} else {
		if v != "value" {
			t.Error("the value of the attribute did not match")
		}
	}

	attributeCheck(t, data["trace.attribute.localFloat64"], 42.0)

	// although the function inject an int64 in the map it's seen as a float64
	attributeCheck(t, data["trace.attribute.localInt64"], 42.0)

	attributeKeyCheck(t, data, "trace.attribute.localBoolSlice")
	attributeKeyCheck(t, data, "trace.attribute.localInt64Slice")
	attributeKeyCheck(t, data, "trace.attribute.localFloat64Slice")
	attributeKeyCheck(t, data, "trace.attribute.localStringSlice")
}

func TestLogWithError(t *testing.T) {
	_, span := otel.Tracer("test").Start(context.Background(), "serviceName")
	// when a log with AddTracingContext is preformed
	err := errors.New("error")
	out := captureLog(t, func(logger *logrus.Logger) {
		logger.WithFields(AddTracingContext(span, err)).Info("test")
	})

	data := logToMap(t, out)
	if _, ok := data["error"]; !ok {
		t.Errorf("the error was to injected int the log, msg: %s", data)
	}
}

func TestWithLevel(t *testing.T) {
	logger := New(WithLevel(logrus.WarnLevel))
	if logger.Level != logrus.WarnLevel {
		t.Errorf("logger level should be set to : %s but was %s", logrus.WarnLevel, logger.Level)
	}
}

func TestWithFormatter(t *testing.T) {
	logger := New(WithFormatter(&logrus.JSONFormatter{}))
	typeName := "*logrus.JSONFormatter"
	actualType := reflect.TypeOf(logger.Formatter).String()

	if actualType != typeName {
		t.Errorf("the formatting type should be: %s, but was: %s", typeName, actualType)
	}
}

func TestWithLogOptions(t *testing.T) {
	config := &loggerConfig{level: logrus.WarnLevel}
	WithFormatter(&logrus.JSONFormatter{})(config)
	formatter := config.formatter

	WithLogOptions(
		WithServiceName("first"),
		WithServiceName("second"),
	)(config)

	if len(config.logOptions) != 2 {
		t.Fatalf("expected 2 log options, got %d", len(config.logOptions))
	}

	logConfig := &logConfig{}
	for _, option := range config.logOptions {
		option(logConfig)
	}
	if logConfig.serviceName != "second" {
		t.Errorf("expected later log option to set service name to second, got %q", logConfig.serviceName)
	}

	WithLogOptions()(config)
	if len(config.logOptions) != 0 {
		t.Errorf("expected empty log options to replace stored options, got %d", len(config.logOptions))
	}
	if config.level != logrus.WarnLevel {
		t.Errorf("expected logger level to remain %s, got %s", logrus.WarnLevel, config.level)
	}
	if config.formatter != formatter {
		t.Errorf("expected formatter to remain unchanged")
	}

	logger := New(
		WithLevel(logrus.WarnLevel),
		WithFormatter(&logrus.JSONFormatter{}),
		WithLogOptions(WithServiceName("first")),
		WithLogOptions(WithServiceName("second")),
	)
	if logger.Level != logrus.WarnLevel {
		t.Errorf("expected logger level to remain %s, got %s", logrus.WarnLevel, logger.Level)
	}
	if _, ok := logger.Formatter.(*logrus.JSONFormatter); !ok {
		t.Errorf("expected JSON formatter, got %T", logger.Formatter)
	}
	_, span := otel.Tracer("test").Start(context.Background(), "serviceName")
	if serviceName := logger.WithTracingContext(span).Data["service.name"]; serviceName != "second" {
		t.Errorf("expected later log options to set service name to second, got %v", serviceName)
	}
}

func TestLogger_WithTracingContext(t *testing.T) {
	_, span := otel.Tracer("test").Start(context.Background(), "serviceName")
	out := captureWithLogger(t, func(logger *Logger) {
		logger.WithTracingContext(span).Info("test")
	})
	data := logToMap(t, out)

	idCheck(t, "traceID", data["traceID"], 32)
	idCheck(t, "spanID", data["spanID"], 16)
}

func TestLogger_WithTracingContextAndAttributes(t *testing.T) {
	attrs := []attribute.KeyValue{attribute.String("test", "value")}
	_, span := otel.Tracer("test").Start(context.Background(), "serviceName")
	out := captureWithLogger(t, func(logger *Logger) {
		logger.WithTracingContextAndAttributes(span, attrs).Info("test")
	})
	data := logToMap(t, out)

	idCheck(t, "traceID", data["traceID"], 32)
	idCheck(t, "spanID", data["spanID"], 16)

	attributeKeyCheck(t, data, "trace.attribute.test")
}

func attributeCheck[T cmp.Ordered](t *testing.T, data any, checkValue T) {
	if v, ok := data.(T); !ok {
		t.Errorf("attribute was not found, incoming field %s", data)
	} else {
		if v != checkValue {
			t.Error("the value of the attribute did not match")
		}
	}
}

func attributeKeyCheck(t *testing.T, data map[string]any, field string) {
	if _, ok := data[field]; !ok {
		t.Errorf("attribute was not found")
	}
}

func captureLog(t *testing.T, fn func(logger *logrus.Logger)) []byte {
	r, w, _ := os.Pipe()
	logger := &logrus.Logger{
		Out:          w,
		Hooks:        make(logrus.LevelHooks),
		Level:        logrus.DebugLevel,
		Formatter:    &logrus.JSONFormatter{},
		ReportCaller: false,
		BufferPool:   nil,
	}
	fn(logger)
	err := w.Close()
	if err != nil {
		t.Errorf("should not fail while closing the Pipe file")
	}
	out, _ := io.ReadAll(r)
	return out
}

func captureWithLogger(t *testing.T, fn func(logger *Logger)) []byte {
	logger := New(WithFormatter(&logrus.JSONFormatter{}))
	return captureLogger(t, logger, fn)
}

func captureWithLogOptions(t *testing.T, options []LogOption, fn func(logger *Logger)) []byte {
	logger := New(WithLogOptions(options...))
	return captureLogger(t, logger, fn)
}

func captureLogger(t *testing.T, logger *Logger, fn func(logger *Logger)) []byte {
	r, w, _ := os.Pipe()
	logger.Out = w
	logger.Formatter = &logrus.JSONFormatter{}
	fn(logger)
	err := w.Close()
	if err != nil {
		t.Errorf("should not fail while closing the Pipe file")
	}
	out, _ := io.ReadAll(r)
	return out
}

func restoreDefaultLogger(t *testing.T) {
	t.Helper()
	previousLogger := _logger
	t.Cleanup(func() {
		_logger = previousLogger
	})
}

func logToMap(t *testing.T, out []byte) map[string]any {
	var data map[string]any
	err := json.Unmarshal(out, &data)
	if err != nil {
		t.Error("unable to unmarshal json log into map")
	}
	return data
}

func idCheck(t *testing.T, name string, value any, length int) {
	if v, ok := value.(string); ok {
		if len(v) != length {
			t.Errorf("%s should be %d log but was: %d", name, length, len(v))
		}

	} else {
		t.Errorf("%s should be in the log", name)
	}
}

func TestWithAttributePrefix_TrailingDot(t *testing.T) {
	_, span := otel.Tracer("test").Start(context.Background(), "serviceName")
	out := captureWithLogOptions(t, []LogOption{WithAttributes(attribute.String("test", "value")), WithAttributePrefix("testing.")}, func(logger *Logger) {
		logger.WithTracingContext(span).Info("test")
	})

	data := logToMap(t, out)

	if _, ok := data["testing.test"]; !ok {
		t.Errorf("attribute with trimmed prefix was not found; expected key %q, data: %v", "testing.test", data)
	}
	if _, ok := data["testing..test"]; ok {
		t.Errorf("unexpected key with double dot present: testing..test")
	}
}

func TestNewWithLogOptions_AppliesOptions(t *testing.T) {
	restoreDefaultLogger(t)
	logger := NewWithLogOptions(WithServiceName("svc"), WithAttributes(attribute.String("foo", "bar")))
	_, span := otel.Tracer("test").Start(context.Background(), "svc")
	out := captureLogger(t, logger, func(logger *Logger) {
		logger.WithTracingContext(span).Info("test")
	})
	data := logToMap(t, out)

	if v, ok := data["service.name"].(string); !ok || v != "svc" {
		t.Errorf("expected service.name=svc, got: %v", data["service.name"])
	}

	if v, ok := data["trace.attribute.foo"].(string); !ok || v != "bar" {
		t.Errorf("expected trace.attribute.foo=bar, got: %v", data["trace.attribute.foo"])
	}
}

func TestNew_WithLogOptionsBridgeHookPresence(t *testing.T) {
	if logger := New(); len(logger.Hooks) != 0 {
		t.Errorf("expected New without log options to have no bridge hook")
	}

	// Explicitly passing empty log options initializes the bridge by default.
	if logger := New(WithLogOptions()); len(logger.Hooks) == 0 {
		t.Errorf("expected otellogrus bridge hook to be added when log options are supplied")
	}

	// When bridge is disabled, there should be no hooks.
	if logger := New(WithLogOptions(WithBridgeDisabled())); len(logger.Hooks) != 0 {
		t.Errorf("expected no hooks when bridge is disabled")
	}
}

func TestNew_WithLogOptionsDoesNotChangePackageDefaults(t *testing.T) {
	restoreDefaultLogger(t)
	NewWithLogOptions(WithTraceIDName("packageTraceID"), WithBridgeDisabled())

	_, span := otel.Tracer("test").Start(context.Background(), "serviceName")
	logger := New(WithLogOptions(WithTraceIDName("instanceTraceID"), WithBridgeDisabled()))
	if _, ok := logger.WithTracingContext(span).Data["instanceTraceID"]; !ok {
		t.Errorf("expected New logger to use its configured trace ID name")
	}

	defaultFields := AddTracingContext(span)
	if _, ok := defaultFields["packageTraceID"]; !ok {
		t.Errorf("expected New to leave the package default trace ID name unchanged")
	}
	if _, ok := defaultFields["instanceTraceID"]; ok {
		t.Errorf("New logger options leaked into package default logger")
	}
}
