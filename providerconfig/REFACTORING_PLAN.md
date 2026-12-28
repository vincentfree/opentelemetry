# `providerconfig` Refactoring and Improvement Plan

This document outlines a plan to refactor the `providerconfig` library to improve its design, reduce code duplication, and make it more robust and easier to use.

## Key Areas for Improvement

1.  **Code Duplication**: There is significant code duplication between the `providerconfiggrpc` and `providerconfighttp` modules, particularly in configuration options, endpoint validation, and processor creation.
2.  **API Usability**: The current API for initializing providers is verbose. It requires users to create a `SignalProcessor` from a sub-module and pass it to the main `providerconfig.New` function.
3.  **Error Handling**: The library currently uses `panic` and `os.Exit` in several places, which is not ideal for a library. It should return errors to the calling application.
4.  **Endpoint Validation**: The endpoint validation logic is duplicated, inconsistent, and has potential bugs, especially with IPv6 addresses.

## Proposed Changes

### 1. Improve Error Handling

-   **Remove `panic` and `os.Exit`**:
    -   Modify functions that currently `panic` or `os.Exit` (e.g., `providerconfig.New`, `providerconfiggrpc.New`, `providerconfighttp.New`, `validateEndpoint`) to return an `error` instead. This makes the library safer to use and gives the caller control over how to handle errors.
    -   The `providerconfig.New` function signature should change from `func New(...) Provider` to `func New(...) (Provider, error)`.

### 2. Simplify API and Reduce Duplication

-   **Introduce `WithGRPC` and `WithHTTP` Options**:
    -   In the main `providerconfig` package, add new `Option` functions: `WithGRPC(endpoint string, opts ...GRPCProviderOption) Option` and `WithHTTP(endpoint string, opts ...HTTPProviderOption) Option`.
    -   These options will configure the OTLP exporter type and its endpoint directly from the main `New` function, abstracting away the `SignalProcessor`.

-   **Create Internal Packages for OTLP Configuration**:
    -   Create new packages `providerconfig/grpc` and `providerconfig/http`.
    -   Move the provider-specific options from `providerconfiggrpc` and `providerconfighttp` into these new packages. For example, `providerconfiggrpc.WithInsecure()` becomes `grpc.WithInsecure()`.
    -   The `providerconfiggrpc` and `providerconfighttp` modules will be deprecated and eventually removed. The new `grpc` and `http` packages will contain the logic for creating the `SignalProcessor`.

-   **Refactor `providerconfig.New`**:
    -   The `New` function will internally select the correct `SignalProcessor` (gRPC or HTTP) based on which `Option` (`WithGRPC` or `WithHTTP`) is used.
    -   This removes the need for the user to manually create and inject the `SignalProcessor`.

### 3. Centralize and Improve Endpoint Validation

-   **Create a `common` internal package**:
    -   Create an internal package, for example `providerconfig/internal/common`, to host shared logic.
    -   Move the endpoint validation logic into this package.
    -   Improve the validation regex to robustly handle IPv4, IPv6, and hostnames.
    -   The validation function should return an `error` instead of panicking.

### Example of New Usage

Here is how the new, simplified API would look:

```go
// Initialize with a gRPC exporter
provider, err := providerconfig.New(
    providerconfig.WithApplicationName("my-app"),
    providerconfig.WithApplicationVersion("1.0.0"),
    providerconfig.WithGRPC("localhost:4317",
        grpc.WithInsecure(),
    ),
)
if err != nil {
    log.Fatalf("failed to create provider: %v", err)
}
```

```go
// Initialize with an HTTP exporter
provider, err := providerconfig.New(
    providerconfig.WithApplicationName("my-app"),
    providerconfig.WithApplicationVersion("1.0.0"),
    providerconfig.WithHTTP("localhost:4318",
        http.WithInsecure(),
        http.WithCompression(http.GzipCompression),
    ),
)
if err != nil {
    log.Fatalf("failed to create provider: %v", err)
}
```

## Benefits of Refactoring

-   **Improved Usability**: A simpler, more intuitive API.
-   **Better Maintainability**: Reduced code duplication and a clearer project structure.
-   **Increased Robustness**: Proper error handling makes the library safer and more predictable.
-   **Flexibility**: The new design is more extensible for future additions.
