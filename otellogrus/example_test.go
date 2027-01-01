// Copyright 2027 Vincent Free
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

package otellogrus_test

import (
	"context"
	"errors"

	"github.com/sirupsen/logrus"
	"github.com/vincentfree/opentelemetry/otellogrus"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace/noop"
)

func ExampleAddTracingContext() {
	tracer := otel.Tracer("otellogrus/example")
	_, span := tracer.Start(context.Background(), "example-span")

	logrus.WithFields(otellogrus.AddTracingContext(span)).Info("in case of a success")
	// or in the case of an error
	err := errors.New("example error")
	logrus.WithFields(otellogrus.AddTracingContext(span, err)).Info("in case of a failure")
}

func ExampleAddTracingContextWithAttributes() {
	tracer := otel.Tracer("otellogrus/example")
	_, span := tracer.Start(context.Background(), "example-span")

	attributes := []attribute.KeyValue{
		attribute.String("exampleKey", "exampleValue"),
		attribute.Bool("isValid", true),
	}

	logrus.WithFields(otellogrus.AddTracingContextWithAttributes(span, attributes)).Info("in case of a success")
	// or in the case of an error
	err := errors.New("example error")
	logrus.WithFields(otellogrus.AddTracingContextWithAttributes(span, attributes, err)).Info("in case of a failure")
}

func ExampleWithAttributes() {
	option := otellogrus.WithAttributes(attribute.String("test", "value"), attribute.Bool("isValid", true))
	logger := otellogrus.NewWithLogOptions(option)

	tracer := otel.Tracer("otellogrus/example")
	_, span := tracer.Start(context.Background(), "example-span")

	logger.WithFields(otellogrus.AddTracingContext(span)).Info("in case of a success")

	// or in the case of an error
	err := errors.New("example error")
	logger.WithFields(otellogrus.AddTracingContext(span, err)).Info("in case of a failure")
}

func ExampleWithAttributePrefix() {
	otellogrus.NewWithLogOptions(otellogrus.WithAttributePrefix("prefix"))
	// use AddTracingContext or AddTracingContextWithAttributes
}

func ExampleWithServiceName() {
	otellogrus.NewWithLogOptions(otellogrus.WithServiceName("example-service"))
	// use AddTracingContext or AddTracingContextWithAttributes
}

func ExampleWithSpanIDName() {
	_ = otellogrus.NewWithLogOptions(otellogrus.WithSpanIDName("span-id"))
	// use AddTracingContext or AddTracingContextWithAttributes
}

func ExampleWithTraceIDName() {
	_ = otellogrus.NewWithLogOptions(otellogrus.WithTraceIDName("trace-id"))
	// use AddTracingContext or AddTracingContextWithAttributes
}

func ExampleSetLogOptions() {
	option := otellogrus.WithAttributes(attribute.String("test", "value"), attribute.Bool("isValid", true))
	// use of SetLogOptions
	logger := otellogrus.NewWithLogOptions(option)

	// set up a tracer
	tracer := otel.Tracer("otellogrus/example")
	_, span := tracer.Start(context.Background(), "example-span")

	logger.WithFields(otellogrus.AddTracingContext(span)).Info("in case of a success")

	// or in the case of an error
	err := errors.New("example error")
	logger.WithFields(otellogrus.AddTracingContext(span, err)).Info("in case of a failure")
}

func ExampleNew() {
	logger := otellogrus.New(otellogrus.WithLevel(logrus.ErrorLevel), otellogrus.WithFormatter(&logrus.JSONFormatter{}))
	logger.Info("message")
}

func ExampleNewWithLogOptions() {
	// Create a new logger with LogOptions
	logger := otellogrus.NewWithLogOptions(
		otellogrus.WithServiceName("example-service"),
		otellogrus.WithAttributes(attribute.String("app", "example")),
	)

	// Set up tracer
	tracer := otel.Tracer("otellogrus/example")
	_, span := tracer.Start(context.Background(), "example-span")

	// Log with tracing context
	logger.WithTracingContext(span).Info("example message with OpenTelemetry bridge")
}

func ExampleWithBridgeDisabled() {
	// Create a logger with the OpenTelemetry bridge disabled
	logger := otellogrus.NewWithLogOptions(
		otellogrus.WithBridgeDisabled(),
		otellogrus.WithServiceName("example-service"),
	)

	// Set up tracer
	tracer := otel.Tracer("otellogrus/example")
	_, span := tracer.Start(context.Background(), "example-span")

	// Log with tracing context (bridge is disabled, but tracing context is still added to logs)
	logger.WithTracingContext(span).Info("example message with bridge disabled")
}

func Example_noopSpan() {
	// Create a logger with default options
	logger := otellogrus.NewWithLogOptions(
		otellogrus.WithServiceName("example-service"),
	)

	// Use a noop span for demonstration
	span := noop.Span{}

	// Log with the noop span
	logger.WithTracingContext(span).Info("example message with noop span")

	// Log with attributes
	attributes := []attribute.KeyValue{
		attribute.String("exampleKey", "exampleValue"),
	}
	logger.WithTracingContextAndAttributes(span, attributes).Info("example with attributes and noop span")
}

func Example_openTelemetryBridge() {
	// Create a logger with OpenTelemetry bridge enabled (default)
	// The bridge sends logs to OpenTelemetry in the OTLP format
	logger := otellogrus.NewWithLogOptions(
		otellogrus.WithServiceName("example-service"),
		// By default, the bridge uses a noop logger provider
		// In a real application, you would configure this with your actual logger provider
	)

	// Set up tracer
	tracer := otel.Tracer("otellogrus/example")
	_, span := tracer.Start(context.Background(), "example-span")

	// Log with tracing context - this will be sent to both the configured logrus output
	// and to the OpenTelemetry backend via the bridge
	logger.WithTracingContext(span).Info("example message with OpenTelemetry bridge")

	// You can also log with additional attributes
	attributes := []attribute.KeyValue{
		attribute.String("http.method", "GET"),
		attribute.String("http.url", "https://example.com"),
	}
	logger.WithTracingContextAndAttributes(span, attributes).Info("request processed")
}

func ExampleLogger_WithTracingContext() {
	tracer := otel.Tracer("otellogrus/example")
	_, span := tracer.Start(context.Background(), "example-span")

	logger := otellogrus.New(otellogrus.WithLevel(logrus.ErrorLevel), otellogrus.WithFormatter(&logrus.JSONFormatter{}))
	// the logger returned by the otellogrus lib extends logrus but only does it if you use the logger.WithTracingContext(...) function as the first entry
	// the function returns a logrus.Entry which has not been extended
	logger.WithTracingContext(span).Info("example message")

	err := errors.New("example error")
	// with error is not used due to WithTracingContext doing the same thing internally
	logger.WithTracingContext(span, err).Error("example error message")
}

func ExampleLogger_WithTracingContextAndAttributes() {
	attributes := []attribute.KeyValue{
		attribute.String("exampleKey", "exampleValue"),
		attribute.Bool("isValid", true),
	}

	tracer := otel.Tracer("otellogrus/example")
	_, span := tracer.Start(context.Background(), "example-span")

	logger := otellogrus.New(otellogrus.WithLevel(logrus.ErrorLevel), otellogrus.WithFormatter(&logrus.JSONFormatter{}))
	// the logger returned by the otellogrus lib extends logrus but only does it if you use the logger.WithTracingContext(...) function as the first entry
	// the function returns a logrus.Entry which has not been extended
	logger.WithTracingContextAndAttributes(span, attributes).Info("example message")

	err := errors.New("example error")
	// with error is not used due to WithTracingContextAndAttributes doing the same thing internally
	logger.WithTracingContextAndAttributes(span, attributes, err).Error("example error message")

}
