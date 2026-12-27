import { Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

import AppLayout from './AppLayout';

interface Props {
    title: string;
    children: ReactNode;
}

const sections = [
    { href: '/admin/facility/edit', label: '施設の情報' },
    { href: '/admin/sauna-rooms', label: 'サウナ室' },
    { href: '/admin/water-baths', label: '水風呂' },
];

export default function AdminLayout({ title, children }: Props) {
    const { url } = usePage();

    return (
        <AppLayout title={title}>
            <nav aria-label="施設の管理" className="flex gap-2 border-b border-[#e3e3e0] text-sm">
                {sections.map((section) => {
                    const current = url.startsWith(section.href.replace('/edit', ''));

                    return (
                        <Link
                            key={section.href}
                            href={section.href}
                            aria-current={current ? 'page' : undefined}
                            className="-mb-px border-b-2 border-transparent px-3 py-2 text-[#706f6c] hover:text-[#1b1b18] aria-[current=page]:border-[#1b1b18] aria-[current=page]:text-[#1b1b18]"
                        >
                            {section.label}
                        </Link>
                    );
                })}
            </nav>
            {children}
        </AppLayout>
    );
}
