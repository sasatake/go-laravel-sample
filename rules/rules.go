package rules

import (
	"fmt"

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

// InvalidNumber is the message for input that a number field can't read, set with FieldRules.Invalid...
const InvalidNumber = ":attributeは数値で入力してください。"

var Timezone = rule.Timezone.Message(":attributeは正しいタイムゾーンの名前で入力してください。")

func Between[T rule.Number](min, max T) rule.Check {
	return rule.Between(min, max).Message(":attributeは:minから:maxまでの値で入力してください。")
}

func In[T rule.Scalar](values ...T) rule.Check {
	return rule.In(values...).Message(":attributeの値が正しくありません。")
}

func DecimalPlaces(places int) rule.Check {
	return rule.DecimalBetween(0, places).Message(fmt.Sprintf(":attributeは小数点以下%d桁までで入力してください。", places))
}
