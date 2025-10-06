package application

import postgresrepo "github.com/JanArsMAI/SubscribeService/internal/infrastructure/repos/postgresRepo"

type SubscribeService struct {
	repo *postgresrepo.PostgresRepo
}

func NewSubscribeService(repo *postgresrepo.PostgresRepo) *SubscribeService {
	return &SubscribeService{
		repo: repo,
	}
}
