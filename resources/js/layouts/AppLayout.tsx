import { Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

import FlashStatus from '../components/FlashStatus';

interface Props {
    title: string;
    children: ReactNode;
}

export default function AppLayout({ title, children }: Props) {
    const { name, auth } = usePage().props;

    return (
        <div className="min-h-screen bg-[#fdfdfc] text-[#1b1b18]">
            <nav className="border-b border-[#e3e3e0] bg-white">
                <div className="mx-auto flex max-w-4xl items-center justify-between gap-4 px-4 py-3">
                    <div className="flex items-center gap-6">
                        <Link href={auth.user ? '/dashboard' : '/'} className="font-semibold">
                            {name}
                        </Link>
                        <Link href="/facility" className="text-sm text-[#706f6c] hover:text-[#1b1b18]">
                            施設
                        </Link>
                    </div>
                    {auth.user && (
                        <div className="flex items-center gap-4 text-sm">
                            <span className="text-[#706f6c]">{auth.user.name}</span>
                            <Link
                                href="/logout"
                                method="post"
                                as="button"
                                className="rounded-md border border-[#e3e3e0] px-3 py-1.5 hover:bg-[#f5f5f3]"
                            >
                                ログアウト
                            </Link>
                        </div>
                    )}
                </div>
            </nav>
            <main className="mx-auto flex max-w-4xl flex-col gap-6 px-4 py-8">
                <h1 className="text-2xl font-semibold">{title}</h1>
                <FlashStatus />
                {children}
            </main>
        </div>
    );
}
