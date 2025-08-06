package issuesvc

import (
	"context"
	"errors"
	"os"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	"git.epam.com/go-language-global-mentoring-program/loggers"
	"git.epam.com/go-language-global-mentoring-program/pkg/mocks/issuemocks"
	"git.epam.com/go-language-global-mentoring-program/pkg/mocks/projectmocks"
	"git.epam.com/go-language-global-mentoring-program/pkg/mocks/usermocks"
	issuepb "git.epam.com/go-language-global-mentoring-program/pkg/pb/issue"
	project "git.epam.com/go-language-global-mentoring-program/pkg/pb/project"
	user "git.epam.com/go-language-global-mentoring-program/pkg/pb/user"
)

func TestMain(m *testing.M) {
	if err := loggers.Init(); err != nil {
		panic("failed to init logger: " + err.Error())
	}
	os.Exit(m.Run())
}

func TestMockCalledWorks(t *testing.T) {
	mockRepo := new(issuemocks.MockIssueRepo)
	mockRepo.On("Create", mock.Anything, mock.Anything).Return(&issuepb.Issue{}, nil)

	_, err := mockRepo.Create(context.Background(), &issuepb.Issue{})
	assert.NoError(t, err)

	mockRepo.AssertExpectations(t)
}


// === CREATE ISSUE TESTS ===
func TestCreateIssue_Success(t *testing.T) {
	mockRepo := new(issuemocks.MockIssueRepo)
	projectClient := new(projectmocks.MockProjectServiceClient)
	userClient := new(usermocks.MockUserServiceClient)
	issueserver := &IssueServer{
		IssueRepo:     mockRepo,
		ProjectClient: projectClient,
		UserClient:    userClient,
	}

	projectid := uuid.NewString()
	userid := uuid.NewString()

	issue := &issuepb.CreateIssueRequest{
		ProjectId:   projectid,
		Summary:     "summary",
		Description: "description",
		Status:      issuepb.IssueStatus_ASSIGNED,
		Type:        issuepb.IssueType_BUG,
		Priority:    issuepb.IssuePriority_CRITICAL,
		AssigneeId:  userid,
	}

	expectedissue := &issuepb.Issue{
		ProjectId:   projectid,
		Summary:     "summary",
		Description: "description",
		Status:      issuepb.IssueStatus_ASSIGNED,
		Type:        issuepb.IssueType_BUG,
		Priority:    issuepb.IssuePriority_CRITICAL,
		AssigneeId:  userid,
	}

	mockRepo.On("Create", mock.Anything, mock.Anything).Return(expectedissue, nil)
	projectClient.On("GetProject", mock.Anything, mock.Anything).Return(&project.GetProjectResponse{}, nil)
	userClient.On("GetUser", mock.Anything, mock.Anything).Return(&user.GetUserResponse{}, nil)

	resp, err := issueserver.CreateIssue(context.Background(), issue)
	assert.NoError(t, err)
	assert.Equal(t, expectedissue, resp.Issue)
	mockRepo.AssertExpectations(t)
}

func TestCreateIssue_ValidationFailure(t *testing.T) {
	mockRepo := new(issuemocks.MockIssueRepo)
	projectclient := new(projectmocks.MockProjectServiceClient)
	userclient := new(usermocks.MockUserServiceClient)
	issueserver := &IssueServer{
		IssueRepo:     mockRepo,
		ProjectClient: projectclient,
		UserClient:    userclient,
	}

	req := &issuepb.CreateIssueRequest{}

	resp, err := issueserver.CreateIssue(context.Background(), req)
	require.Error(t, err)
	assert.Nil(t, resp)
	assert.Contains(t, err.Error(), "validation failed")
}

func TestCreateIssue_ProjectNotFound(t *testing.T) {
	mockRepo := new(issuemocks.MockIssueRepo)
	projectClient := new(projectmocks.MockProjectServiceClient)
	userClient := new(usermocks.MockUserServiceClient)
	issueserver := &IssueServer{
		IssueRepo:     mockRepo,
		ProjectClient: projectClient,
		UserClient:    userClient,
	}

	req := &issuepb.CreateIssueRequest{
		Summary:     "summary",
		Status:      issuepb.IssueStatus_ASSIGNED,
		ProjectId:   "non-exist project",
		Description: "description",
		Type:        issuepb.IssueType_BUG,
		Priority:    issuepb.IssuePriority_CRITICAL,
	}

	expectedErr := errors.New("project not found")
	projectClient.On("GetProject", mock.Anything, mock.MatchedBy(func(r *project.GetProjectRequest) bool {
		return r.ProjectId == "non-exist project"
	})).Return(nil, expectedErr)

	resp, err := issueserver.CreateIssue(context.Background(), req)
	require.Error(t, err)
	assert.Nil(t, resp)
	assert.Contains(t, err.Error(), "project not found")

	projectClient.AssertExpectations(t)
}

func TestCreateIssue_AssigneeNotFound(t *testing.T) {
	mockRepo := new(issuemocks.MockIssueRepo)
	projectClient := new(projectmocks.MockProjectServiceClient)
	userClient := new(usermocks.MockUserServiceClient)

	issueServer := &IssueServer{
		IssueRepo:     mockRepo,
		ProjectClient: projectClient,
		UserClient:    userClient,
	}

	validUUID := uuid.NewString()
	req := &issuepb.CreateIssueRequest{
		Summary:     "summary",
		Status:      issuepb.IssueStatus_ASSIGNED,
		ProjectId:   "123",
		AssigneeId:  validUUID,
		Description: "description",
		Type:        issuepb.IssueType_BUG,
		Priority:    issuepb.IssuePriority_CRITICAL,
	}

	projectClient.On("GetProject", mock.Anything, mock.Anything).
		Return(&project.GetProjectResponse{}, nil)

	userClient.On("GetUser", mock.Anything, &user.GetUserRequest{
		Identifier: &user.GetUserRequest_UserId{UserId: validUUID},
	}).Return(nil, status.Error(codes.NotFound, "user not found"))

	resp, err := issueServer.CreateIssue(context.Background(), req)
	require.Error(t, err)
	assert.Nil(t, resp)
	assert.Contains(t, err.Error(), "assignee with ID "+validUUID+" not found")

	projectClient.AssertExpectations(t)
	userClient.AssertExpectations(t)
}

func TestCreateIssue_InvalidAssigneeIdFormat(t *testing.T) {
	mockRepo := new(issuemocks.MockIssueRepo)
	projectClient := new(projectmocks.MockProjectServiceClient)
	userClient := new(usermocks.MockUserServiceClient) // will not be called

	issueServer := &IssueServer{
		IssueRepo:     mockRepo,
		ProjectClient: projectClient,
		UserClient:    userClient,
	}

	req := &issuepb.CreateIssueRequest{
		Summary:     "summary",
		Status:      issuepb.IssueStatus_ASSIGNED,
		ProjectId:   "123",
		AssigneeId:  "not-a-uuid", // invalid
		Description: "description",
		Type:        issuepb.IssueType_BUG,
		Priority:    issuepb.IssuePriority_CRITICAL,
	}

	projectClient.On("GetProject", mock.Anything, mock.Anything).
		Return(&project.GetProjectResponse{}, nil)

	resp, err := issueServer.CreateIssue(context.Background(), req)
	require.Error(t, err)
	assert.Nil(t, resp)
	assert.Contains(t, err.Error(), "assigne_id must be a valid")

	projectClient.AssertExpectations(t)
	userClient.AssertNotCalled(t, "GetUser", mock.Anything, mock.Anything)
}

func TestCreateIssue_InvalidStatus(t *testing.T) {
	mockRepo := new(issuemocks.MockIssueRepo)
	projectClient := new(projectmocks.MockProjectServiceClient)
	userClient := new(usermocks.MockUserServiceClient)
	issueserver := &IssueServer{
		IssueRepo:     mockRepo,
		ProjectClient: projectClient,
		UserClient:    userClient,
	}

	req := &issuepb.CreateIssueRequest{
		Summary:     "summary",
		Status:      issuepb.IssueStatus_IN_PROGRESS,
		ProjectId:   "non-exist project",
		Description: "description",
		Type:        issuepb.IssueType_BUG,
		Priority:    issuepb.IssuePriority_CRITICAL,
	}

	resp, err := issueserver.CreateIssue(context.Background(), req)

	assert.Nil(t, resp)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "issue can only be created with status NEW or ASSIGNED")
}

func TestCreateIssue_AssigneMissingForAssigned(t *testing.T) {
	mockRepo := new(issuemocks.MockIssueRepo)
	projectClient := new(projectmocks.MockProjectServiceClient)
	userClient := new(usermocks.MockUserServiceClient)

	projectClient.On("GetProject", mock.Anything, mock.Anything).Return(&project.GetProjectResponse{}, nil)
	s := &IssueServer{
		IssueRepo:     mockRepo,
		ProjectClient: projectClient,
		UserClient:    userClient,
	}

	req := &issuepb.CreateIssueRequest{
		Summary:     "Assigned but no assigne",
		Description: "description",
		Status:      issuepb.IssueStatus_ASSIGNED,
		Type:        issuepb.IssueType_BUG,
		Priority:    issuepb.IssuePriority_CRITICAL,
		ProjectId:   "123",
		AssigneeId:  "",
	}

	resp, err := s.CreateIssue(context.Background(), req)
	require.Error(t, err)
	assert.Nil(t, resp)
	assert.Contains(t, err.Error(), "assignee_id is required when status is ASSIGNED")
	projectClient.AssertExpectations(t)
}

func TestCreateIssue_AssignedForNew(t *testing.T) {
	mockRepo := new(issuemocks.MockIssueRepo)
	projectClient := new(projectmocks.MockProjectServiceClient)
	userClient := new(usermocks.MockUserServiceClient)

	projectClient.On("GetProject", mock.Anything, mock.Anything).Return(&project.GetProjectResponse{}, nil)
	s := &IssueServer{
		IssueRepo:     mockRepo,
		ProjectClient: projectClient,
		UserClient:    userClient,
	}

	req := &issuepb.CreateIssueRequest{
		Summary:     "Assigned but no assigne",
		Description: "description",
		Status:      issuepb.IssueStatus_NEW,
		Type:        issuepb.IssueType_BUG,
		Priority:    issuepb.IssuePriority_CRITICAL,
		ProjectId:   "123",
		AssigneeId:  "123",
	}

	resp, err := s.CreateIssue(context.Background(), req)
	require.Error(t, err)
	assert.Nil(t, resp)
	assert.Contains(t, err.Error(), "assignee_id must be empty when status is NEW")
	projectClient.AssertExpectations(t)
}

func TestCreateIssue_Failure(t *testing.T) {
	mockRepo := new(issuemocks.MockIssueRepo)
	projectClient := new(projectmocks.MockProjectServiceClient)
	userClient := new(usermocks.MockUserServiceClient)
	issueserver := &IssueServer{
		IssueRepo:     mockRepo,
		ProjectClient: projectClient,
		UserClient:    userClient,
	}

	req := &issuepb.CreateIssueRequest{
		Summary:     "summary",
		Description: "description",
		Status:      issuepb.IssueStatus_ASSIGNED,
		Type:        issuepb.IssueType_BUG,
		Priority:    issuepb.IssuePriority_CRITICAL,
		ProjectId:   uuid.NewString(),
		AssigneeId:  uuid.NewString(),
	}
	expectedErr := errors.New("create issue failed")

	mockRepo.On("Create", mock.Anything, mock.Anything).Return((*issuepb.Issue)(nil), expectedErr)
	// projectClient.On("GetProject", mock.Anything, mock.Anything).Return(&project.CreateProjectResponse{}, nil)
	// userClient.On("GetUser", mock.Anything, mock.Anything).Return(&user.CreateUserResponse{}, nil)

	projectClient.On("GetProject", mock.Anything, mock.Anything).
		Return(&project.GetProjectResponse{
			Project: &project.Project{
				ProjectId: req.ProjectId,
			},
		}, nil)

	userClient.On("GetUser", mock.Anything, mock.Anything).
		Return(&user.GetUserResponse{
			User: &user.User{
				UserId: req.AssigneeId,
			},
		}, nil)

	resp, err := issueserver.CreateIssue(context.Background(), req)

	assert.Nil(t, resp)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to save issue")
	mockRepo.AssertExpectations(t)
	projectClient.AssertExpectations(t)
	userClient.AssertExpectations(t)
}

// === GET ISSUE TESTS ===
func TestGetIssue_Success(t *testing.T) {
	mockRepo := new(issuemocks.MockIssueRepo)
	projectClient := new(projectmocks.MockProjectServiceClient)
	userClient := new(usermocks.MockUserServiceClient)
	issueserver := &IssueServer{
		IssueRepo:     mockRepo,
		ProjectClient: projectClient,
		UserClient:    userClient,
	}

	issueid := uuid.New().String()

	req := &issuepb.GetIssueRequest{
		IssueId: issueid,
	}

	expectedIssue := &issuepb.Issue{
		Summary:     "summary",
		Description: "description",
		Priority:    issuepb.IssuePriority_CRITICAL,
		AssigneeId:  uuid.NewString(),
		ProjectId:   uuid.NewString(),
		IssueId:     issueid,
		Status:      issuepb.IssueStatus_ASSIGNED,
		Type:        issuepb.IssueType_BUG,
	}

	mockRepo.On("GetByID", mock.Anything, issueid).Return(expectedIssue, nil)
	resp, err := issueserver.GetIssue(context.Background(), req)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, expectedIssue, resp.Issue)
	mockRepo.AssertExpectations(t)
}

func TestGetIssue_ValidationFailure(t *testing.T) {
	mockRepo := new(issuemocks.MockIssueRepo)

	issueserver := &IssueServer{
		IssueRepo: mockRepo,
	}

	req := &issuepb.GetIssueRequest{
		IssueId: "",
	}
	resp, err := issueserver.GetIssue(context.Background(), req)
	assert.Nil(t, resp)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "validation failed")
	mockRepo.AssertExpectations(t)
}

func TestGetIssue_Failure(t *testing.T) {
	mockRepo := new(issuemocks.MockIssueRepo)
	projectClient := new(projectmocks.MockProjectServiceClient)
	userClient := new(usermocks.MockUserServiceClient)
	issueserver := &IssueServer{
		IssueRepo:     mockRepo,
		ProjectClient: projectClient,
		UserClient:    userClient,
	}

	issueid := uuid.New().String()
	req := &issuepb.GetIssueRequest{
		IssueId: issueid,
	}
	expectedErr := errors.New("issue not found")

	mockRepo.On("GetByID", mock.Anything, issueid).Return(nil, expectedErr)

	resp, err := issueserver.GetIssue(context.Background(), req)
	assert.Error(t, err)
	assert.Nil(t, resp)
	assert.Contains(t, err.Error(), "issue not found")
	mockRepo.AssertExpectations(t)

}

// === LIST ISSUES TEST ===
func TestListIssues_Success(t *testing.T) {
	mockRepo := new(issuemocks.MockIssueRepo)
	issueserver := &IssueServer{
		IssueRepo: mockRepo,
	}

	issueslists := []*issuepb.Issue{
		{Summary: "summary",
			Description: "description",
			Priority:    issuepb.IssuePriority_CRITICAL,
			AssigneeId:  uuid.NewString(),
			ProjectId:   uuid.NewString(),
			IssueId:     uuid.NewString(),
			Status:      issuepb.IssueStatus_ASSIGNED,
			Type:        issuepb.IssueType_BUG,
		},
		{
			Summary:     "summary",
			Description: "description",
			Priority:    issuepb.IssuePriority_CRITICAL,
			// AssigneeId:  uuid.NewString(),
			ProjectId: uuid.NewString(),
			IssueId:   uuid.NewString(),
			Status:    issuepb.IssueStatus_NEW,
			Type:      issuepb.IssueType_BUG,
		},
	}

	mockRepo.On("List", mock.Anything).Return(issueslists, nil)
	resp, err := issueserver.ListIssues(context.Background(), &issuepb.ListIssuesRequest{})

	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, issueslists, resp.Issues)
	mockRepo.AssertExpectations(t)
}

func TestListIssues_Failure(t *testing.T) {
	mockRepo := new(issuemocks.MockIssueRepo)
	issueserver := &IssueServer{
		IssueRepo: mockRepo,
	}

	expectedErr := errors.New("could not list issues")
	mockRepo.On("List", mock.Anything).Return(nil, expectedErr)
	resp, err := issueserver.ListIssues(context.Background(), &issuepb.ListIssuesRequest{})

	assert.Nil(t, resp)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "could not list issues")
	mockRepo.AssertExpectations(t)
}

// === UPDATE ISSUE TESTS ===
func TestUpdateIssue_Success(t *testing.T) {
	mockRepo := new(issuemocks.MockIssueRepo)
	issueserver := &IssueServer{
		IssueRepo: mockRepo,
	}
	issueid := uuid.NewString()

	iss := &issuepb.Issue{
		Description: "description",
		Priority:    issuepb.IssuePriority_CRITICAL,
		AssigneeId:  uuid.NewString(),
		ProjectId:   uuid.NewString(),
		IssueId:     issueid,
		Status:      issuepb.IssueStatus_ASSIGNED,
		Type:        issuepb.IssueType_BUG,
		Summary:     "summary",
	}
	expectedupdatediss := &issuepb.Issue{
		Description: "new description",
		Priority:    issuepb.IssuePriority_CRITICAL,
		AssigneeId:  uuid.NewString(),
		ProjectId:   uuid.NewString(),
		IssueId:     issueid,
		Status:      issuepb.IssueStatus_IN_PROGRESS,
		Type:        issuepb.IssueType_BUG,
		Summary:     "updated summary",
	}

	finalUpdated := proto.Clone(expectedupdatediss).(*issuepb.Issue)
	finalUpdated.CreateDate = iss.CreateDate
	finalUpdated.ModifyDate = timestamppb.Now()

	mockRepo.On("GetByID", mock.Anything, issueid).Return(iss, nil)
	mockRepo.On("Update", mock.Anything, mock.Anything).Return(finalUpdated, nil)
	resp, err := issueserver.UpdateIssue(context.Background(), &issuepb.UpdateIssueRequest{Issue: expectedupdatediss})

	assert.NotNil(t, resp)
	assert.NoError(t, err)
	assert.True(t, proto.Equal(finalUpdated, resp))
	mockRepo.AssertExpectations(t)
}

func TestUpdateIssue_Failure(t *testing.T) {
	mockRepo := new(issuemocks.MockIssueRepo)
	issueserver := &IssueServer{
		IssueRepo: mockRepo,
	}
	issueid := uuid.NewString()

	iss := &issuepb.Issue{
		Description: "description",
		Priority:    issuepb.IssuePriority_CRITICAL,
		AssigneeId:  uuid.NewString(),
		ProjectId:   uuid.NewString(),
		IssueId:     issueid,
		Status:      issuepb.IssueStatus_ASSIGNED,
		Type:        issuepb.IssueType_BUG,
		Summary:     "summary",
	}
	expectedupdatediss := &issuepb.Issue{
		Description: "new description",
		Priority:    issuepb.IssuePriority_CRITICAL,
		AssigneeId:  uuid.NewString(),
		ProjectId:   uuid.NewString(),
		IssueId:     issueid,
		Status:      issuepb.IssueStatus_IN_PROGRESS,
		Type:        issuepb.IssueType_BUG,
		Summary:     "updated summary",
	}

	finalUpdated := proto.Clone(expectedupdatediss).(*issuepb.Issue)
	finalUpdated.CreateDate = iss.CreateDate
	finalUpdated.ModifyDate = timestamppb.Now()

	expectedErr := errors.New("update issue failed")

	mockRepo.On("GetByID", mock.Anything, issueid).Return(iss, nil)
	mockRepo.On("Update", mock.Anything, mock.Anything).Return((*issuepb.Issue)(nil), expectedErr)
	resp, err := issueserver.UpdateIssue(context.Background(), &issuepb.UpdateIssueRequest{Issue: expectedupdatediss})

	assert.Nil(t, resp)
	assert.Error(t, err)
	// assert.True(t, proto.Equal(expectedupdatediss, resp))
	mockRepo.AssertExpectations(t)
}

// one of the update validation checks
func TestUpdateIssue_ValidationFails(t *testing.T) {
	// Arrange
	mockRepo := new(issuemocks.MockIssueRepo)
	server := &IssueServer{IssueRepo: mockRepo}

	invalidIssue := &issuepb.Issue{
		IssueId:     "issue-123",
		Summary:     "a", // too short, PGV should fail (min length 3)
		Description: "test desc",
		ProjectId:   "proj-1",
		Priority:    issuepb.IssuePriority_CRITICAL,
		Type:        issuepb.IssueType_BUG,
		Status:      issuepb.IssueStatus_NEW,
	}

	// Mock existing issue
	mockRepo.On("GetByID", mock.Anything, "issue-123").
		Return(&issuepb.Issue{IssueId: "issue-123", Status: issuepb.IssueStatus_NEW}, nil)

	// Act
	resp, err := server.UpdateIssue(context.Background(), &issuepb.UpdateIssueRequest{Issue: invalidIssue})

	// Assert
	assert.Nil(t, resp)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "validation failed")
}

func TestUpdateIssue_IssueNotFound(t *testing.T) {
	mockRepo := new(issuemocks.MockIssueRepo)
	issueserver := &IssueServer{
		IssueRepo: mockRepo,
	}

	issueid := "not there"

	expectedErr := errors.New("issue not found")

	mockRepo.On("GetByID", mock.Anything, issueid).Return(nil, expectedErr)
	resp, err := issueserver.UpdateIssue(context.Background(), &issuepb.UpdateIssueRequest{
		Issue: &issuepb.Issue{
			IssueId: issueid,
		},
	})

	assert.Nil(t, resp)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "issue not found")
	mockRepo.AssertExpectations(t)
}

func TestUpdateIssue_IssueNotGiven(t *testing.T) {
	mockRepo := new(issuemocks.MockIssueRepo)
	issueserver := &IssueServer{
		IssueRepo: mockRepo,
	}

	resp, err := issueserver.UpdateIssue(context.Background(), &issuepb.UpdateIssueRequest{
		Issue: nil,
	})

	assert.Nil(t, resp)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "issue data must be provided")

	mockRepo.AssertExpectations(t)
}

func TestDeleteIssue_Success(t *testing.T) {
	mockRepo := new(issuemocks.MockIssueRepo)
	issueserver := &IssueServer{
		IssueRepo: mockRepo,
	}
	issueid := uuid.NewString()

	iss := &issuepb.Issue{
		Description: "description",
		Priority:    issuepb.IssuePriority_CRITICAL,
		AssigneeId:  uuid.NewString(),
		ProjectId:   uuid.NewString(),
		IssueId:     issueid,
		Status:      issuepb.IssueStatus_ASSIGNED,
		Type:        issuepb.IssueType_BUG,
		Summary:     "summary",
	}

	mockRepo.On("Delete", mock.Anything, issueid).Return(iss, nil)
	resp, err := issueserver.DeleteIssue(context.Background(), &issuepb.DeleteIssueRequest{IssueId: issueid})

	assert.NotNil(t, resp)
	assert.NoError(t, err)
	assert.Equal(t, iss, resp)
	mockRepo.AssertExpectations(t)
}

func TestDeleteIssue_ValidationFailure(t *testing.T) {
	mockRepo := new(issuemocks.MockIssueRepo)
	issueserver := &IssueServer{
		IssueRepo: mockRepo,
	}

	resp, err := issueserver.DeleteIssue(context.Background(), &issuepb.DeleteIssueRequest{IssueId: ""})

	assert.Nil(t, resp)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "validation failed")
	mockRepo.AssertExpectations(t)
}

func TestDeleteIssue_Failure(t *testing.T) {
	mockRepo := new(issuemocks.MockIssueRepo)
	issueserver := &IssueServer{
		IssueRepo: mockRepo,
	}

	issueid := uuid.New().String()
	expectedErr := errors.New("issue not found")

	mockRepo.On("Delete", mock.Anything, mock.Anything).Return(nil, expectedErr)
	resp, err := issueserver.DeleteIssue(context.Background(), &issuepb.DeleteIssueRequest{IssueId: issueid})

	assert.Nil(t, resp)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "issue not found")
	mockRepo.AssertExpectations(t)

}
