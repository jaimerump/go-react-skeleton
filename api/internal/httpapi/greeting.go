package httpapi

import (
	"context"
	"errors"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/jaimerump/go-react-skeleton/api/internal/services/greeting"
)

// This file is the template for a domain's HTTP surface: its request/response
// types plus a register<Domain> function that wires the domain's operations to
// its service. Each new domain gets a sibling file (httpapi/users.go, …) in the
// same shape, a field on Services, and one register call in New — see httpapi.go.

// greetingOutput is the response body for the example route.
type greetingOutput struct {
	Body struct {
		Message string `json:"message" example:"Hello, Ada!" doc:"The greeting"`
	}
}

// registerGreeting wires the example operation to the greeting service. It
// demonstrates mapping the service's sentinel error to an HTTP status (ADR
// 0001): ErrEmptyName becomes a 400.
func registerGreeting(api huma.API, greeter *greeting.Service) {
	huma.Register(api, huma.Operation{
		OperationID: "get-greeting",
		Method:      http.MethodGet,
		Path:        "/greeting/{name}",
		Summary:     "Get a greeting",
		Description: "Return a greeting for the given name. The example route of the skeleton.",
		Tags:        []string{"Greetings"},
	}, func(_ context.Context, input *struct {
		Name string `path:"name" doc:"Name to greet"`
	}) (*greetingOutput, error) {
		msg, err := greeter.Greet(input.Name)
		if err != nil {
			if errors.Is(err, greeting.ErrEmptyName) {
				return nil, huma.Error400BadRequest("name must not be empty")
			}
			return nil, err
		}
		resp := &greetingOutput{}
		resp.Body.Message = msg
		return resp, nil
	})
}
