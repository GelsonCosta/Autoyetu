package llm

import (
	"context"
	"fmt"
	"log"
	"sync"

	"github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/domain"
)

// credentialSource is one candidate credential for the same provider.
type credentialSource struct {
	client domain.ILLMClient
	label  string
}

// fallbackClient tries credential sources in order and moves to the next one when the provider
// rejects the current credential.
//
// This is what makes a stale workspace credential harmless: the request no longer fails with a 401,
// it continues with the platform key and the user is told which credential was refused. The active
// source is remembered, so the failing call happens at most once per request.
type fallbackClient struct {
	sources []credentialSource

	mu     sync.Mutex
	active int
	notice string
}

// newFallbackClient returns a chained client, or the single source when there is nothing to chain.
func newFallbackClient(sources []credentialSource) domain.ILLMClient {
	usable := make([]credentialSource, 0, len(sources))
	for _, source := range sources {
		if source.client != nil {
			usable = append(usable, source)
		}
	}

	switch len(usable) {
	case 0:
		return nil
	case 1:
		return usable[0].client
	default:
		return &fallbackClient{sources: usable}
	}
}

func (f *fallbackClient) current() credentialSource {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.sources[f.active]
}

// advanceToNext switches to the next source and records a notice for the user.
func (f *fallbackClient) advanceToNext(rejected credentialSource, err error) bool {
	f.mu.Lock()
	defer f.mu.Unlock()

	next := f.active + 1
	if next >= len(f.sources) {
		return false
	}

	replacement := f.sources[next]
	f.active = next
	f.notice = fmt.Sprintf(
		"A %s foi rejeitada pelo provedor (%v). O copilot continuou com %s — corrige ou remove a credencial nas definições do workspace.",
		rejected.label, err, replacement.label)

	log.Printf("[AI Copilot] credential fallback: %s -> %s (%v)", rejected.label, replacement.label, err)

	return true
}

// FallbackNotice returns the user-facing message about a credential that was refused, if any.
func (f *fallbackClient) FallbackNotice() string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.notice
}

// SupportsJSONSchema delegates to the active source.
func (f *fallbackClient) SupportsJSONSchema() bool {
	if capable, ok := f.current().client.(domain.IJSONSchemaCapable); ok {
		return capable.SupportsJSONSchema()
	}
	return false
}

// SupportsToolCalling delegates to the active source.
func (f *fallbackClient) SupportsToolCalling() bool {
	if capable, ok := f.current().client.(domain.IToolCallingClient); ok {
		return capable.SupportsToolCalling()
	}
	return false
}

func (f *fallbackClient) StreamCompletion(
	ctx context.Context,
	systemPrompt string,
	messages []domain.ChatMessage,
	onChunk func(chunk string) error,
	opts ...domain.CompletionOptions,
) (string, error) {
	for {
		source := f.current()

		text, err := source.client.StreamCompletion(ctx, systemPrompt, messages, onChunk, opts...)
		if err == nil {
			return text, nil
		}
		if !isAuthRejection(err) || !f.advanceToNext(source, err) {
			return text, err
		}
	}
}

func (f *fallbackClient) StreamCompletionWithTools(
	ctx context.Context,
	systemPrompt string,
	messages []domain.ChatMessage,
	tools []domain.ToolDefinition,
	onChunk func(chunk string) error,
) (string, []domain.ToolCall, error) {
	for {
		source := f.current()

		capable, ok := source.client.(domain.IToolCallingClient)
		if !ok {
			// The replacement credential's provider cannot call tools; the caller degrades to the
			// plain JSON path.
			return "", nil, fmt.Errorf("o provedor ativo não suporta tool calling")
		}

		text, calls, err := capable.StreamCompletionWithTools(ctx, systemPrompt, messages, tools, onChunk)
		if err == nil {
			return text, calls, nil
		}
		if !isAuthRejection(err) || !f.advanceToNext(source, err) {
			return text, calls, err
		}
	}
}
