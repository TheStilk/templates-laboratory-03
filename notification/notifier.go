// Package notification
package notification

import (
	"fmt"
)

type NotificationService interface {
	Send(message string)
}

type Notification struct {
	service NotificationService
}

func NewNotification(service NotificationService) *Notification {
	return &Notification{service: service}
}

func (n *Notification) Send(message string) {
	n.service.Send(message)
}

type (
	EmailService struct{}
	SMSService   struct{}
)

func (e *EmailService) Send(message string) {
	fmt.Printf("Sending message to email: %s\n", message)
}

func (s *SMSService) Send(message string) {
	fmt.Printf("Sending message to SMS: %s\n", message)
}
