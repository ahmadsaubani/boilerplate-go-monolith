package Services

import (
	"boilerplate-go/Services/Emails"
	"boilerplate-go/Services/News"
	"boilerplate-go/Services/RabbitMQ"
)

type service struct {
	Email    Emails.EmailServices
	News     News.NewsServices
	RabbitMQ RabbitMQ.RabbitServices
}
