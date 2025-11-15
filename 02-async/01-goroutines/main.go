package main

import "fmt"

type User struct {
	Email string
}

type UserRepository interface {
	CreateUserAccount(u User) error
}

type NotificationsClient interface {
	SendNotification(u User) error
}

type NewsletterClient interface {
	AddToNewsletter(u User) error
}

type Handler struct {
	repository          UserRepository
	newsletterClient    NewsletterClient
	notificationsClient NotificationsClient
}

func NewHandler(
	repository UserRepository,
	newsletterClient NewsletterClient,
	notificationsClient NotificationsClient,
) Handler {
	return Handler{
		repository:          repository,
		newsletterClient:    newsletterClient,
		notificationsClient: notificationsClient,
	}
}

func (h Handler) SignUp(u User) error {
	// This is a critical operation, so it should be done synchronously.
	if err := h.repository.CreateUserAccount(u); err != nil {
		return err
	}

	go sendAsync(h.newsletterClient.AddToNewsletter, u)

	go sendAsync(h.notificationsClient.SendNotification, u)

	return nil
}

func sendAsync(fn func(args User) error, args User) {
	for {
		if err := fn(args); err != nil {
			fmt.Printf("Encountered an error: %v", err)
			continue
		}
		break
	}
}
