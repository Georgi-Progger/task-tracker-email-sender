package model

type Email struct {
	Recipient string `json:"recipient"`
	Subject   string `json:"subject"`
	Body      string `json:"body"`
}

type EmailConfig struct {
	Login    string
	Password string
	Host     string
	Port     int
}
