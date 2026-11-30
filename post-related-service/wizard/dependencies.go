package wizard

import (
	"github.com/Tippenn/Social-Media-Project/config"
	"github.com/Tippenn/Social-Media-Project/domains/posts/handler/http"
	"github.com/Tippenn/Social-Media-Project/domains/posts/repository"
	"github.com/Tippenn/Social-Media-Project/domains/posts/usecase"
	"github.com/Tippenn/Social-Media-Project/infrastructure/database"
)

var (
	Config = config.GetConfig()

	//infra
	PostgresDatabase = database.NewPostgresDatabase(Config)

	//repo
	PostRepository = repository.NewPostsRepository(PostgresDatabase)

	//usecase
	PostUsecase = usecase.NewPostsUsecase(PostRepository)

	//handler
	PostHttp = http.NewPostHttp(PostUsecase)
)
