package usersvc

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"git.epam.com/go-language-global-mentoring-program/loggers"
	"git.epam.com/go-language-global-mentoring-program/pkg/pb/user"
	userpb "git.epam.com/go-language-global-mentoring-program/pkg/pb/user"
	"git.epam.com/go-language-global-mentoring-program/pkg/repository/repositoryuser"
)

type UserServer struct {
	user.UnimplementedUserServiceServer
	// Server represents your gRPC service struct with DI
	UserRepo repositoryuser.UserRepository
}

// ==== User gRPC Methods ====

func (s *UserServer) CreateUser(ctx context.Context, req *userpb.CreateUserRequest) (*userpb.CreateUserResponse, error) {
	if err := req.Validate(); err != nil {
		loggers.Logger.Warn("CreateUser validation failed", zap.Error(err))
		return nil, status.Errorf(codes.InvalidArgument, "validation failed: %v", err)
	}

	u := &userpb.User{
		UserId:       uuid.NewString(),
		FirstName:    req.GetFirstName(),
		LastName:     req.GetLastName(),
		EmailAddress: req.GetEmailAddress(),
	}

	created, err := s.UserRepo.Create(ctx, u)
	if err != nil {
		loggers.Logger.Error("CreateUser failed", zap.Error(err))
		return nil, status.Errorf(codes.Internal, "could not create user: %v", err)
	}

	loggers.Logger.Info("User created", zap.String("user_id", created.UserId))
	return &userpb.CreateUserResponse{User: created}, nil
}

func (s *UserServer) GetUser(ctx context.Context, req *userpb.GetUserRequest) (*userpb.GetUserResponse, error) {
	if err := req.Validate(); err != nil {
		loggers.Logger.Warn("GetUser validation failed", zap.Error(err))
		return nil, status.Errorf(codes.InvalidArgument, "validation failed: %v", err)
	}

	var (
		u   *userpb.User
		err error
	)

	switch id := req.Identifier.(type) {
	case *userpb.GetUserRequest_UserId:
		u, err = s.UserRepo.GetByID(ctx, id.UserId)
	case *userpb.GetUserRequest_EmailAddress:
		u, err = s.UserRepo.GetByEmail(ctx, id.EmailAddress)
	default:
		err = errors.New("no valid identifier provided")
	}

	if err != nil {
		loggers.Logger.Warn("GetUser failed", zap.Error(err))
		return nil, status.Errorf(codes.Internal, "failed to get user")
	}

	loggers.Logger.Info("GetUsers success", zap.String("user_id", u.UserId))
	return &userpb.GetUserResponse{User: u}, nil
}

func (s *UserServer) ListUsers(ctx context.Context, _ *userpb.ListUsersRequest) (*userpb.ListUsersResponse, error) {
	users, err := s.UserRepo.List(ctx)
	if err != nil {
		loggers.Logger.Error("ListUsers failed", zap.Error(err))
		return nil, status.Errorf(codes.Internal, "failed to list users")
	}
	loggers.Logger.Info("ListUsers success", zap.Int("total users ", len(users)))
	return &userpb.ListUsersResponse{Users: users}, nil
}

func (s *UserServer) UpdateUser(ctx context.Context, req *userpb.UpdateUserRequest) (*userpb.User, error) {
	if err := req.Validate(); err != nil {
		loggers.Logger.Warn("UpdateUser validation failed", zap.Error(err))
		return nil, status.Errorf(codes.InvalidArgument, "validation failed: %v", err)
	}

	u := req.GetUser()
	if u == nil || u.UserId == "" || u.FirstName == "" || u.LastName == "" || u.EmailAddress == "" {
		return nil, status.Error(codes.InvalidArgument, "all fields are required for update")
	}

	updated, err := s.UserRepo.Update(ctx, u)
	if err != nil {
		loggers.Logger.Warn("UpdateUser failed", zap.Error(err))
		return nil, status.Errorf(codes.Internal, "failed to update user")

		// return nil, status.Errorf(codes.NotFound, err.Error())
	}

	loggers.Logger.Info("User updated", zap.String("user_id", updated.UserId))
	return updated, nil
}

func (s *UserServer) DeleteUser(ctx context.Context, req *userpb.DeleteUserRequest) (*userpb.User, error) {
	deleted, err := s.UserRepo.Delete(ctx, req.GetUserId())
	if err != nil {
		loggers.Logger.Warn("DeleteUser failed", zap.Error(err))
		return nil, status.Error(codes.NotFound, err.Error())
	}

	loggers.Logger.Info("User deleted", zap.String("user_id", deleted.UserId))
	return deleted, nil
}
