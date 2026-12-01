package worker

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/Tippenn/Social-Media-Project/domains/posts"
	"github.com/Tippenn/Social-Media-Project/domains/posts/entities"
)

type postsWorker struct {
	repo             posts.PostsRepository
	messagePublisher posts.MessagePublisher
	routingKey       string
}

func NewPostsWorker(repo posts.PostsRepository, messagePublisher posts.MessagePublisher) posts.PostsWorker {
	return postsWorker{repo: repo, messagePublisher: messagePublisher}
}

func (p postsWorker) Start(ctx context.Context) {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return

		case <-ticker.C:
			if err := p.ProcessOutboxData(ctx); err != nil {
				log.Println("Outbox worker error:", err)
			}
		}
	}
}

// ProcessOutboxData implements [posts.PostsWorker].
func (p postsWorker) ProcessOutboxData(ctx context.Context) error {
	events, err := p.repo.FindPendingEvent(ctx, 100)
	if err != nil {
		return fmt.Errorf("failed to retrieve pending events: %w", err)
	}

	for _, event := range events {
		// Payload is already JSON bytes.
		message := []byte(event.Payload)

		// Publish to RabbitMQ.
		err := p.messagePublisher.Publish(ctx, p.routingKey, message)

		if err != nil {
			log.Printf(
				"Failed to publish event %s: %v",
				event.Id,
				err,
			)
			continue
		}

		// Mark as published.
		err = p.repo.UpdateStatus(
			ctx,
			event.Id,
			entities.OutboxPublished,
		)
		if err != nil {
			log.Printf(
				"Failed to update event %s: %v",
				event.Id,
				err,
			)
		}
	}

	return nil
}
