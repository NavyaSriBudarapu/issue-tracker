package fakedata

import (
	"context"
	"log"

	userpb "git.epam.com/go-language-global-mentoring-program/pkg/pb/user"
	"git.epam.com/go-language-global-mentoring-program/pkg/repository/repositoryuser"
	"github.com/brianvoe/gofakeit/v6"
	"github.com/google/uuid"
)

func SeedFakeUsers(repo repositoryuser.UserRepository) {
	gofakeit.Seed(0)

	for i := 0; i < 2; i++ {
		user := &userpb.User{
			UserId:       uuid.NewString(),
			FirstName:    gofakeit.FirstName(),
			LastName:     gofakeit.LastName(),
			EmailAddress: gofakeit.Email(),
		}
		_, err := repo.Create(context.Background(), user)
		if err != nil {
			log.Printf("Error seeding user %d: %v", i, err)
		}
	}
}
