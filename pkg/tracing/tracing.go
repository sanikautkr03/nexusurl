package tracing

import "context"

type TracerProvider struct {}

func NewTracerProvider(serviceName string) (*TracerProvider, error) {
	return &TracerProvider{}, nil
}

func Shutdown(ctx context.Context, provider *TracerProvider) error {
	return nil
}
