package tracing

import (
	"context"
	"log"
	"os"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.24.0"
)

// Init inicializa o provedor de tracing global (TracerProvider) quando
// OTEL_EXPORTER_OTLP_ENDPOINT está definido. Sem colector configurado (ex.:
// produção simples sem Jaeger), não inicia exportador para evitar erros
// periódicos de ligação recusada nos logs.
func Init() *sdktrace.TracerProvider {
	endpoint := os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT")
	if endpoint == "" {
		return nil
	}

	ctx := context.Background()
	exporter, err := otlptracehttp.New(ctx,
		otlptracehttp.WithEndpoint(endpoint),
		otlptracehttp.WithInsecure(), // Usa HTTP sem TLS para ambiente local
	)
	if err != nil {
		log.Printf("Aviso: Falha ao inicializar exporter do OpenTelemetry: %v. Tracing desativado.", err)
		return nil
	}

	res, err := resource.New(ctx,
		resource.WithAttributes(
			semconv.ServiceName("autoyetu-backend"),
		),
	)
	if err != nil {
		log.Printf("Aviso: Falha ao criar recurso do OpenTelemetry: %v", err)
		return nil
	}

	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter),
		sdktrace.WithResource(res),
	)

	// Registra como provedor global
	otel.SetTracerProvider(tp)
	otel.SetTextMapPropagator(propagation.TraceContext{})

	log.Printf("OpenTelemetry inicializado. Exportando traces para %s", endpoint)
	return tp
}

// Shutdown garante que os traces sejam enviados antes da aplicação fechar
func Shutdown(tp *sdktrace.TracerProvider) {
	if tp == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := tp.Shutdown(ctx); err != nil {
		log.Printf("Erro ao desligar TracerProvider: %v", err)
	}
}

// StartSpan cria um novo span (intervalo de tempo). Retorna o contexto atualizado e a função para finalizar o span.
func StartSpan(ctx context.Context, name string) (context.Context, func()) {
	tracer := otel.Tracer("autoyetu")
	ctx, span := tracer.Start(ctx, name)
	return ctx, func() {
		span.End()
	}
}
