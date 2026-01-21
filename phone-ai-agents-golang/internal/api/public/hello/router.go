package hello

import (
	"github.com/danielgtaylor/huma/v2"
)

func RegisterHealthRoutes(api huma.API, ctrl *HelloHandler) {
	huma.Register(api, huma.Operation{
		OperationID: "getHealth",
		Method:      "GET",
		Path:        "/api/public/health",
		Summary:     "Health check",
		Tags:        []string{"Health"},
	}, ctrl.GetHello)
}
