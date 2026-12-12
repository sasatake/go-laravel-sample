import { usePage } from '@inertiajs/react';

export default function FlashStatus() {
    const { status } = usePage().flash;

    if (typeof status !== 'string') {
        return null;
    }

    return (
        <div
            role="status"
            className="rounded-md border border-emerald-200 bg-emerald-50 px-4 py-3 text-sm text-emerald-800"
        >
            {status}
        </div>
    );
}
