package hello

import (
	"context"
)

type HelloHandler struct {
	service *HelloService
}

func NewHelloHandler(svc *HelloService) *HelloHandler {
	return &HelloHandler{service: svc}
}

type HelloOutput struct {
	Body HelloResponse
}

func (h *HelloHandler) GetHello(ctx context.Context, input *HelloInput) (*HelloOutput, error) {
	resp, err := h.service.Hello(ctx, input.Name)
	if err != nil {
		return nil, err
	}
	return &HelloOutput{
		Body: *resp,
	}, nil
}
