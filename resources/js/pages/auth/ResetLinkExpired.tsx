import { Link } from '@inertiajs/react';

import AuthLayout from '../../layouts/AuthLayout';

export default function ResetLinkExpired() {
    return (
        <AuthLayout
            title="リンクの有効期限切れ"
            description="このパスワード再設定用のリンクは、有効期限が切れているか、すでに使われています。"
        >
            <Link
                href="/forgot-password"
                className="rounded-md bg-[#1b1b18] px-4 py-2 text-center text-sm font-medium text-white hover:bg-black"
            >
                もう一度リンクを送信する
            </Link>
        </AuthLayout>
    );
}
