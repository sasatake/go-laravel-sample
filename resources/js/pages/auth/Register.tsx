import { Form, Link } from '@inertiajs/react';

import Field from '../../components/Field';
import SubmitButton from '../../components/SubmitButton';
import AuthLayout from '../../layouts/AuthLayout';

export default function Register() {
    return (
        <AuthLayout title="会員登録" description="登録後、確認用のメールをお送りします。">
            <Form
                action="/register"
                method="post"
                resetOnError={['password', 'password_confirmation']}
                className="flex flex-col gap-4"
            >
                {({ errors, processing }) => (
                    <>
                        <Field label="名前" name="name" autoComplete="name" required autoFocus error={errors.name} />
                        <Field
                            label="メールアドレス"
                            name="email"
                            type="email"
                            autoComplete="email"
                            required
                            error={errors.email}
                        />
                        <Field
                            label="パスワード（8文字以上）"
                            name="password"
                            type="password"
                            autoComplete="new-password"
                            required
                            error={errors.password}
                        />
                        <Field
                            label="パスワード（確認）"
                            name="password_confirmation"
                            type="password"
                            autoComplete="new-password"
                            required
                            error={errors.password_confirmation}
                        />
                        <SubmitButton processing={processing}>登録する</SubmitButton>
                    </>
                )}
            </Form>
            <p className="text-center text-sm text-[#706f6c]">
                登録済みの方は{' '}
                <Link href="/login" className="font-medium text-[#1b1b18] underline underline-offset-4">
                    ログイン
                </Link>
            </p>
        </AuthLayout>
    );
}
