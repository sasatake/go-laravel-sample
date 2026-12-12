import type { ReactNode } from 'react';

interface Props {
    processing: boolean;
    children: ReactNode;
}

export default function SubmitButton({ processing, children }: Props) {
    return (
        <button
            type="submit"
            disabled={processing}
            className="rounded-md bg-[#1b1b18] px-4 py-2 text-sm font-medium text-white transition hover:bg-black disabled:opacity-50"
        >
            {children}
        </button>
    );
}
