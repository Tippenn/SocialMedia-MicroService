package wizard

import (
	"github.com/Tippenn/Social-Media-Project/config"
	"github.com/Tippenn/Social-Media-Project/domains/posts/handler/http"
	"github.com/Tippenn/Social-Media-Project/domains/posts/repository"
	"github.com/Tippenn/Social-Media-Project/domains/posts/usecase"
	"github.com/Tippenn/Social-Media-Project/domains/posts/worker"
	"github.com/Tippenn/Social-Media-Project/infrastructure/database"
	"github.com/Tippenn/Social-Media-Project/infrastructure/messaging"
)

var (
	Config = config.GetConfig()

	//infra
	PostgresDatabase = database.NewPostgresDatabase(Config)
	
	//message broker
	RabbitMQBroker = messaging.NewRabbitMQBroker(Config)

	//repo
	PostRepository = repository.NewPostsRepository(PostgresDatabase)

	//usecase
	PostUsecase = usecase.NewPostsUsecase(PostRepository)

	//worker
	PostWorker = worker.NewPostsWorker(PostRepository,RabbitMQBroker)

	//handler
	PostHttp = http.NewPostHttp(PostUsecase)
)
