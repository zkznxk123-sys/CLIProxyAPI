package handlers

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	coreexecutor "github.com/router-for-me/CLIProxyAPI/v6/sdk/cliproxy/executor"
	"golang.org/x/net/context"
)

func TestRequestExecutionMetadataIncludesExecutionSessionWithoutIdempotencyKey(t *testing.T) {
	ctx := WithExecutionSessionID(context.Background(), "session-1")

	meta := requestExecutionMetadata(ctx)
	if got := meta[coreexecutor.ExecutionSessionMetadataKey]; got != "session-1" {
		t.Fatalf("ExecutionSessionMetadataKey = %v, want %q", got, "session-1")
	}
	if _, ok := meta[idempotencyKeyMetadataKey]; ok {
		t.Fatalf("unexpected idempotency key in metadata: %v", meta[idempotencyKeyMetadataKey])
	}
}

func ginCtxWithHeaders(t *testing.T, headers map[string]string) context.Context {
	t.Helper()
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	ginCtx, _ := gin.CreateTestContext(rec)
	req, err := http.NewRequest(http.MethodPost, "/", nil)
	if err != nil {
		t.Fatalf("NewRequest: %v", err)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	ginCtx.Request = req
	return context.WithValue(context.Background(), "gin", ginCtx)
}

func TestRequestExecutionMetadataReadsXPinnedAuthIDHeader(t *testing.T) {
	ctx := ginCtxWithHeaders(t, map[string]string{
		"X-Pinned-Auth-ID": "claude-family-A@example.com",
	})

	meta := requestExecutionMetadata(ctx)
	if got, _ := meta[coreexecutor.PinnedAuthMetadataKey].(string); got != "claude-family-A@example.com" {
		t.Fatalf("PinnedAuthMetadataKey = %v, want %q", got, "claude-family-A@example.com")
	}
}

func TestRequestExecutionMetadataContextPinningOverridesHeader(t *testing.T) {
	ctx := ginCtxWithHeaders(t, map[string]string{
		"X-Pinned-Auth-ID": "from-header",
	})
	ctx = WithPinnedAuthID(ctx, "from-context")

	meta := requestExecutionMetadata(ctx)
	if got, _ := meta[coreexecutor.PinnedAuthMetadataKey].(string); got != "from-context" {
		t.Fatalf("expected context pinning to win, got %v", got)
	}
}

func TestRequestExecutionMetadataNoPinningWithoutHeaderOrContext(t *testing.T) {
	ctx := ginCtxWithHeaders(t, map[string]string{
		"Idempotency-Key": "abc",
	})

	meta := requestExecutionMetadata(ctx)
	if _, ok := meta[coreexecutor.PinnedAuthMetadataKey]; ok {
		t.Fatalf("unexpected pinned auth metadata: %v", meta[coreexecutor.PinnedAuthMetadataKey])
	}
	if got, _ := meta[idempotencyKeyMetadataKey].(string); got != "abc" {
		t.Fatalf("idempotencyKey = %v, want abc", got)
	}
}
