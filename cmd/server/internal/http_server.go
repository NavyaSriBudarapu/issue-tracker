package internal

import (
	"context"
	"fmt"

	"git.epam.com/go-language-global-mentoring-program/pkg/pb/issue"
	"git.epam.com/go-language-global-mentoring-program/pkg/pb/project"
	"git.epam.com/go-language-global-mentoring-program/pkg/pb/user"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// NewHTTPServer creates an HTTP gateway that acts as a REST server for the gRPC services.
func NewHTTPServer(grpcServerAddr string) (*runtime.ServeMux, error) {
	// Create HTTP Gateway (mux)
	mux := runtime.NewServeMux()
	opts := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}

	// Register the gRPC handlers for HTTP requests
	ctx := context.Background()

	err := user.RegisterUserServiceHandlerFromEndpoint(ctx, mux, grpcServerAddr, opts)
	if err != nil {
		return nil, fmt.Errorf("failed to register UserService HTTP handler: %v", err)
	}

	err = project.RegisterProjectServiceHandlerFromEndpoint(ctx, mux, grpcServerAddr, opts)
	if err != nil {
		return nil, fmt.Errorf("failed to register ProjectService HTTP handler: %v", err)
	}

	err = issue.RegisterIssueServiceHandlerFromEndpoint(ctx, mux, grpcServerAddr, opts)
	if err != nil {
		return nil, fmt.Errorf("failed to register IssueService HTTP handler: %v", err)
	}

	return mux, nil
}
