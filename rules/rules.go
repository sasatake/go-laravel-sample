package rules

import (
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/validation/rule"
)

var (
	Required  = rule.Required.Message(":attributeを入力してください。")
	Email     = rule.Email.Message(":attributeの形式が正しくありません。")
	Confirmed = rule.Confirmed.Message(":attributeが確認用の入力と一致しません。")
	Password  = hash.Password.Message(":attributeが長すぎます。")
)

func MaxLength(n int) rule.Check {
	return rule.Max(n).Message(":attributeは:max文字以内で入力してください。")
}

func MinLength(n int) rule.Check {
	return rule.Min(n).Message(":attributeは:min文字以上で入力してください。")
}

func Unique[T any]() model.UniqueRule[T] {
	return model.Unique[T]().Message("この:attributeはすでに登録されています。")
}
