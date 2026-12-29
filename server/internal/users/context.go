package users

import "context"

type contextKey struct{}

func NewContext(parent context.Context, user User) context.Context {
	return context.WithValue(parent, contextKey{}, user)
}

func FromContext(requestContext context.Context) (User, bool) {
	user, found := requestContext.Value(contextKey{}).(User)
	return user, found
}
