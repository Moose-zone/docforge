package llm

import (
	"context"
	"math/rand"
	"time"
)

// RetryingProvider wraps a provider with retry logic.
type RetryingProvider struct {
	provider   Provider
	maxRetries int
	baseDelay  time.Duration
	maxDelay   time.Duration
}

// RetryOption configures retry behavior.
type RetryOption func(*RetryingProvider)

// WithMaxRetries sets the maximum number of retry attempts.
func WithMaxRetries(n int) RetryOption {
	return func(p *RetryingProvider) {
		p.maxRetries = n
	}
}

// WithBaseDelay sets the base delay between retries.
func WithBaseDelay(d time.Duration) RetryOption {
	return func(p *RetryingProvider) {
		p.baseDelay = d
	}
}

// WithMaxDelay sets the maximum delay between retries.
func WithMaxDelay(d time.Duration) RetryOption {
	return func(p *RetryingProvider) {
		p.maxDelay = d
	}
}

// NewRetryingProvider creates a provider with retry logic.
func NewRetryingProvider(provider Provider, opts ...RetryOption) *RetryingProvider {
	rp := &RetryingProvider{
		provider:   provider,
		maxRetries: 3,
		baseDelay:  1 * time.Second,
		maxDelay:   30 * time.Second,
	}

	for _, opt := range opts {
		opt(rp)
	}

	return rp
}

// Name returns the underlying provider name.
func (p *RetryingProvider) Name() string {
	return p.provider.Name()
}

// Complete sends a completion request with retry logic.
func (p *RetryingProvider) Complete(ctx context.Context, req *CompletionRequest) (*CompletionResponse, error) {
	var lastErr error

	for attempt := 0; attempt <= p.maxRetries; attempt++ {
		if attempt > 0 {
			// Calculate backoff delay with jitter
			delay := p.calculateDelay(attempt)
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(delay):
			}
		}

		resp, err := p.provider.Complete(ctx, req)
		if err == nil {
			return resp, nil
		}

		lastErr = err

		// Check if error is retryable
		if !isRetryable(err) {
			return nil, err
		}
	}

	return nil, &RetryExhaustedError{
		Attempts: p.maxRetries + 1,
		LastErr:  lastErr,
	}
}

// Close releases resources.
func (p *RetryingProvider) Close() error {
	return p.provider.Close()
}

// calculateDelay calculates the backoff delay for an attempt.
func (p *RetryingProvider) calculateDelay(attempt int) time.Duration {
	// Exponential backoff: baseDelay * 2^attempt
	delay := p.baseDelay * time.Duration(1<<uint(attempt-1))

	// Add jitter (10-30% of delay)
	jitter := time.Duration(float64(delay) * (0.1 + rand.Float64()*0.2))
	delay += jitter

	// Cap at maxDelay
	if delay > p.maxDelay {
		delay = p.maxDelay
	}

	return delay
}

// isRetryable determines if an error should be retried.
func isRetryable(err error) bool {
	// Check for provider errors
	if provErr, ok := err.(*ProviderError); ok {
		// Retry on rate limits and server errors
		switch provErr.StatusCode {
		case 429: // Rate limited
			return true
		case 500, 502, 503, 504: // Server errors
			return true
		}
		return false
	}

	// Retry on context deadline exceeded (timeout)
	if err == context.DeadlineExceeded {
		return true
	}

	// Don't retry on context canceled
	if err == context.Canceled {
		return false
	}

	// Default: retry unknown errors
	return true
}

// RetryExhaustedError indicates all retries were exhausted.
type RetryExhaustedError struct {
	Attempts int
	LastErr  error
}

func (e *RetryExhaustedError) Error() string {
	return e.LastErr.Error()
}

func (e *RetryExhaustedError) Unwrap() error {
	return e.LastErr
}

// RateLimiter implements token bucket rate limiting.
type RateLimiter struct {
	rate      float64       // tokens per second
	bucket    float64       // current tokens
	maxBucket float64       // max bucket size
	lastTime  time.Time     // last refill time
}

// NewRateLimiter creates a new rate limiter.
func NewRateLimiter(requestsPerMinute int) *RateLimiter {
	rate := float64(requestsPerMinute) / 60.0
	return &RateLimiter{
		rate:      rate,
		bucket:    rate, // Start with one second's worth
		maxBucket: float64(requestsPerMinute),
		lastTime:  time.Now(),
	}
}

// Wait blocks until a token is available.
func (r *RateLimiter) Wait(ctx context.Context) error {
	for {
		// Refill bucket
		now := time.Now()
		elapsed := now.Sub(r.lastTime).Seconds()
		r.bucket += elapsed * r.rate
		if r.bucket > r.maxBucket {
			r.bucket = r.maxBucket
		}
		r.lastTime = now

		// Check if we have a token
		if r.bucket >= 1 {
			r.bucket--
			return nil
		}

		// Calculate wait time for next token
		waitTime := time.Duration((1-r.bucket)/r.rate*1000) * time.Millisecond
		if waitTime < 10*time.Millisecond {
			waitTime = 10 * time.Millisecond
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(waitTime):
		}
	}
}
