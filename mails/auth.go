package mails

import "go.laravel.com/mail"

// linkMinutes matches the lifetime the framework gives verification and reset links...
const linkMinutes = 60

type VerifyEmail struct {
	Name string
	URL  string
}

func (m VerifyEmail) Build() mail.Message {
	return mail.Message{
		Subject: "メールアドレスの確認",
		View:    "mails.verify-email",
		Data:    linkEmail{Name: m.Name, URL: m.URL, Minutes: linkMinutes},
	}
}

type ResetPassword struct {
	Name string
	URL  string
}

func (m ResetPassword) Build() mail.Message {
	return mail.Message{
		Subject: "パスワードの再設定",
		View:    "mails.reset-password",
		Data:    linkEmail{Name: m.Name, URL: m.URL, Minutes: linkMinutes},
	}
}

type linkEmail struct {
	Name    string
	URL     string
	Minutes int
}
