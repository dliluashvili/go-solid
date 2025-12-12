package principles

// Open-Closed Principle

import "log"

// notifiers
type Notifier interface {
	Send(userID int64, message string) error
}

type EmailNotifier struct {
	// mailerSend
	email string
}

func (n *EmailNotifier) Send(userID int64, message string) error {
	//email send logic via MailerSend and email

	return nil
}

type SMSNotifier struct {
	// twillio
	phone string
}

func (n *SMSNotifier) Send(userID int64, message string) error {
	//sms send logic via twillio and phone

	return nil
}

// new business request to add a new notifier
type WhatsappNotifier struct {
	//twilio
	phone string
}

func (w *WhatsappNotifier) Send(userID int64, message string) error {
	//whatsapp send logic via twillio and phone

	return nil
}

// ------

// services
type NotificationService struct {
	notifiers []Notifier
}

func (s *NotificationService) notify(userID int64) error {
	message := "Hello"

	for _, n := range s.notifiers {
		if err := n.Send(userID, message); err != nil {
			log.Printf("notification failed: %v", err)
		}
	}

	return nil
}

// runner
func RunOCP() error {
	userID := int64(1)

	notificationService := &NotificationService{
		notifiers: []Notifier{
			&EmailNotifier{email: "smtp.example.com"},
			&SMSNotifier{phone: "0911919111"},
			&WhatsappNotifier{phone: "0911919111"},
		},
	}

	notificationService.notify(userID)

	return nil
}
