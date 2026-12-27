import { Link, usePage } from '@inertiajs/react';

import AppLayout from '../layouts/AppLayout';

interface Props {
    canManageFacility: boolean;
}

export default function Dashboard({ canManageFacility }: Props) {
    const { auth } = usePage().props;

    return (
        <AppLayout title="マイページ">
            <section className="rounded-lg border border-[#e3e3e0] bg-white p-6">
                <p>ようこそ、{auth.user?.name} さん。</p>
                <p className="mt-2 text-sm text-[#706f6c]">予約やサ活ログの機能はこれから追加します。</p>
            </section>
            {canManageFacility && (
                <section className="flex items-center justify-between gap-4 rounded-lg border border-[#e3e3e0] bg-white p-6">
                    <p className="text-sm">施設の情報と設備を編集できます。</p>
                    <Link
                        href="/admin/facility/edit"
                        className="rounded-md bg-[#1b1b18] px-4 py-2 text-sm font-medium text-white hover:bg-black"
                    >
                        施設の管理
                    </Link>
                </section>
            )}
        </AppLayout>
    );
}
