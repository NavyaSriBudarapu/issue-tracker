package fakedata

import (
	"context"
	"log"
	"math/rand"

	issuepb "git.epam.com/go-language-global-mentoring-program/pkg/pb/issue"
	"git.epam.com/go-language-global-mentoring-program/pkg/repository/issuerepository"
	"github.com/brianvoe/gofakeit/v6"
	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func SeedFakeIssues(repo issuerepository.IssueRepository, projectIDs, userIDs []string) {
	gofakeit.Seed(0)

	for i := 0; i < 2; i++ {
		status := issuepb.IssueStatus_NEW
		var assigneeID string

		// 50% chance to be ASSIGNED
		if rand.Intn(2) == 0 {
			status = issuepb.IssueStatus_ASSIGNED
			assigneeID = userIDs[rand.Intn(len(userIDs))]
		}

		projectID := projectIDs[rand.Intn(len(projectIDs))]

		issue := &issuepb.Issue{
			IssueId:     uuid.NewString(),
			Summary:     gofakeit.Sentence(5),
			Description: gofakeit.Paragraph(1, 2, 10, " "),
			Status:      status,
			Type:        issuepb.IssueType_BUG, // or randomize it
			Priority:    issuepb.IssuePriority_CRITICAL,
			ProjectId:   projectID,
			AssigneeId:  assigneeID,
			CreateDate:  timestamppb.Now(), // These will be set by CreateIssue method
			ModifyDate:  timestamppb.Now(),
		}

		// Call repo.Create to insert directly, or better:
		// Call service.CreateIssue (for full validation path)
		_, err := repo.Create(context.Background(), issue)
		if err != nil {
			log.Printf("Error seeding issue %d: %v", i, err)
		}
	}
}
