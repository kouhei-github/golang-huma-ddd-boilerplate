package hello

import (
	"context"
	"fmt"
)

type HelloService struct{}

func NewHelloService() *HelloService {
	return &HelloService{}
}

func (s *HelloService) Hello(ctx context.Context, name string) (*HelloResponse, error) {
	if name == "" {
		name = "World"
	}

	return &HelloResponse{
		Message: fmt.Sprintf("Hello %s", name),
	}, nil
}
