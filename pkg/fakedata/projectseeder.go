package fakedata

import (
	"context"
	"log"

	projectpb "git.epam.com/go-language-global-mentoring-program/pkg/pb/project"

	"git.epam.com/go-language-global-mentoring-program/pkg/repository/projectrepository"
	"github.com/brianvoe/gofakeit/v6"
	"github.com/google/uuid"
)

func SeedFakeProjects(repo projectrepository.ProjectRepository) {
	gofakeit.Seed(0)

	for i := 0; i < 2; i++ {
		project := &projectpb.Project{
			ProjectId:   uuid.NewString(),
			Name:        gofakeit.Name(),
			Description: gofakeit.Sentence(10),
		}
		_, err := repo.Create(context.Background(), project)
		if err != nil {
			log.Printf("Error seeding user %d: %v", i, err)
		}
	}

}
