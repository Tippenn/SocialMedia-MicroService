package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	posts "github.com/Tippenn/Social-Media-Project/domains/posts/entities"
	"github.com/Tippenn/Social-Media-Project/wizard"
	"github.com/gin-gonic/gin"
)

func main() {
	defer wizard.RabbitMQBroker.Close()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	err := wizard.PostgresDatabase.GetInstance(ctx).AutoMigrate(
		&posts.Posts{},
		&posts.Comments{},
		&posts.Likes{},
	)

	if err != nil {
		log.Fatal("migration failed: ", err)
	}
	router := gin.Default()

	wizard.RegisterServer(router)
	router.Run(fmt.Sprintf(":%d", wizard.Config.Server.Port))
}
