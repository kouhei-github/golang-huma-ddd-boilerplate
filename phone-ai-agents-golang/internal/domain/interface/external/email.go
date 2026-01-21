package external

import "context"

type Email interface {
	Send(ctx context.Context, to string, subject string, body string) error
}
