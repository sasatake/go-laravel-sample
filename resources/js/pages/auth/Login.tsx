import { Form, Link } from '@inertiajs/react';

import Field from '../../components/Field';
import SubmitButton from '../../components/SubmitButton';
import AuthLayout from '../../layouts/AuthLayout';

export default function Login() {
    return (
        <AuthLayout title="ログイン">
            <Form action="/login" method="post" resetOnError={['password']} className="flex flex-col gap-4">
                {({ errors, processing }) => (
                    <>
                        <Field
                            label="メールアドレス"
                            name="email"
                            type="email"
                            autoComplete="username"
                            required
                            autoFocus
                            error={errors.email}
                        />
                        <Field
                            label="パスワード"
                            name="password"
                            type="password"
                            autoComplete="current-password"
                            required
                            error={errors.password}
                        />
                        <label className="flex items-center gap-2 text-sm text-[#706f6c]">
                            <input type="checkbox" name="remember" value="1" />
                            ログインしたままにする
                        </label>
                        <SubmitButton processing={processing}>ログイン</SubmitButton>
                    </>
                )}
            </Form>
            <div className="flex flex-col gap-2 text-center text-sm text-[#706f6c]">
                <Link href="/forgot-password" className="underline underline-offset-4 hover:text-[#1b1b18]">
                    パスワードを忘れた方
                </Link>
                <p>
                    アカウントをお持ちでない方は{' '}
                    <Link href="/register" className="font-medium text-[#1b1b18] underline underline-offset-4">
                        会員登録
                    </Link>
                </p>
            </div>
        </AuthLayout>
    );
}
