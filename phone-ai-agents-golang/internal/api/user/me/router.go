package me

import (
	"github.com/danielgtaylor/huma/v2"
)

func RegisterMeRoutes(api huma.API, ctrl *MeHandler) {
	huma.Register(api, huma.Operation{
		OperationID: "getMe",
		Method:      "GET",
		Path:        "/api/me",
		Summary:     "Get user information",
		Security: []map[string][]string{
			{"bearerAuth": {}},
		},
		Tags: []string{"Me"},
	}, ctrl.GetMe)
}
