import { Form, Link } from '@inertiajs/react';

import SubmitButton from '../../components/SubmitButton';
import AuthLayout from '../../layouts/AuthLayout';

interface Props {
    email: string;
}

export default function VerifyEmail({ email }: Props) {
    return (
        <AuthLayout
            title="メールアドレスの確認"
            description={`${email} に確認用のリンクをお送りしました。メール内のリンクを開いて、登録を完了してください。`}
        >
            <Form action="/email/verification-notification" method="post" className="flex flex-col">
                {({ processing }) => <SubmitButton processing={processing}>確認メールを再送信する</SubmitButton>}
            </Form>
            <Link
                href="/logout"
                method="post"
                as="button"
                className="text-center text-sm text-[#706f6c] underline underline-offset-4 hover:text-[#1b1b18]"
            >
                ログアウト
            </Link>
        </AuthLayout>
    );
}
