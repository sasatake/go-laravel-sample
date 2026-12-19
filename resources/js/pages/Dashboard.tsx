import { usePage } from '@inertiajs/react';

import AppLayout from '../layouts/AppLayout';

export default function Dashboard() {
    const { auth } = usePage().props;

    return (
        <AppLayout title="マイページ">
            <section className="rounded-lg border border-[#e3e3e0] bg-white p-6">
                <p>ようこそ、{auth.user?.name} さん。</p>
                <p className="mt-2 text-sm text-[#706f6c]">予約やサ活ログの機能はこれから追加します。</p>
            </section>
        </AppLayout>
    );
}
