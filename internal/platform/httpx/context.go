package httpx

import "context"

type key int

const requestKey key = iota

func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, requestKey, id)
}
func ContextRequestID(ctx context.Context) string {
	return ctx.Value(requestKey).(string)
}
