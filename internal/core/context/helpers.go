package core_context

import "context"

func WithUserID(ctx context.Context, userID int) context.Context {
	return context.WithValue(ctx, userIDKeyInstance, userID)
}

func UserIDFromContext(ctx context.Context) (int, bool) {
	userID, ok := ctx.Value(userIDKeyInstance).(int)
	return userID, ok
}
