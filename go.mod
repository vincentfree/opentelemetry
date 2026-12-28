module github.com/vincentfree/opentelemetry

go 1.27.5

require (
	github.com/rs/zerolog v1.35.1
	github.com/sirupsen/logrus v1.10.2
	github.com/vincentfree/opentelemetry/otellogrus v0.0.2
	github.com/vincentfree/opentelemetry/otelslog v0.1.0
	github.com/vincentfree/opentelemetry/otelzerolog v0.1.1
	go.opentelemetry.io/otel v1.48.0
)

require (
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/go-logr/logr v1.4.4 // indirect
	github.com/go-logr/stdr v1.2.2 // indirect
	github.com/mattn/go-colorable v0.1.16 // indirect
	github.com/mattn/go-isatty v0.0.24 // indirect
	go.opentelemetry.io/auto/sdk v1.2.2 // indirect
	go.opentelemetry.io/contrib/bridges/otelslog v0.21.1 // indirect
	go.opentelemetry.io/contrib/bridges/otelzerolog v0.0.0-20240809024635-0c3fcdf3c470 // indirect
	go.opentelemetry.io/otel/log v1.48.0 // indirect
	go.opentelemetry.io/otel/log/global v1.48.0 // indirect
	go.opentelemetry.io/otel/log/logtest v0.24.0 // indirect
	go.opentelemetry.io/otel/metric v1.48.0 // indirect
	go.opentelemetry.io/otel/trace v1.48.0 // indirect
	golang.org/x/sys v0.51.0 // indirect
)

replace github.com/vincentfree/opentelemetry/otelzerolog => ./otelzerolog

replace github.com/vincentfree/opentelemetry/otelslog => ./otelslog
