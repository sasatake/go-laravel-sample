import { Link } from '@inertiajs/react';
import type { ReactNode } from 'react';

import FlashStatus from '../components/FlashStatus';

interface Props {
    title: string;
    description?: string;
    children: ReactNode;
}

export default function AuthLayout({ title, description, children }: Props) {
    return (
        <div className="flex min-h-screen flex-col items-center justify-center gap-6 bg-[#fdfdfc] px-4 py-12 text-[#1b1b18]">
            <Link href="/" className="text-sm font-medium text-[#706f6c] hover:text-[#1b1b18]">
                トップへ戻る
            </Link>
            <main className="flex w-full max-w-sm flex-col gap-6 rounded-lg border border-[#e3e3e0] bg-white p-8 shadow-sm">
                <header className="flex flex-col gap-1">
                    <h1 className="text-xl font-semibold">{title}</h1>
                    {description && <p className="text-sm text-[#706f6c]">{description}</p>}
                </header>
                <FlashStatus />
                {children}
            </main>
        </div>
    );
}
