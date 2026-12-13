import { Form, Link } from '@inertiajs/react';

import Field from '../../components/Field';
import SubmitButton from '../../components/SubmitButton';
import AuthLayout from '../../layouts/AuthLayout';

export default function ForgotPassword() {
    return (
        <AuthLayout title="パスワードの再設定" description="登録したメールアドレスに、再設定用のリンクをお送りします。">
            <Form action="/forgot-password" method="post" className="flex flex-col gap-4">
                {({ errors, processing }) => (
                    <>
                        <Field
                            label="メールアドレス"
                            name="email"
                            type="email"
                            autoComplete="email"
                            required
                            autoFocus
                            error={errors.email}
                        />
                        <SubmitButton processing={processing}>リンクを送信する</SubmitButton>
                    </>
                )}
            </Form>
            <Link
                href="/login"
                className="text-center text-sm text-[#706f6c] underline underline-offset-4 hover:text-[#1b1b18]"
            >
                ログインに戻る
            </Link>
        </AuthLayout>
    );
}
