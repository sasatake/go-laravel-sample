import type { SelectHTMLAttributes } from 'react';

interface Props extends SelectHTMLAttributes<HTMLSelectElement> {
    label: string;
    name: string;
    options: Record<string, string>;
    error?: string;
}

export default function SelectField({ label, name, options, error, ...select }: Props) {
    const errorId = `${name}-error`;

    return (
        <div className="flex flex-col gap-1.5">
            <label htmlFor={name} className="text-sm font-medium text-[#1b1b18]">
                {label}
            </label>
            <select
                id={name}
                name={name}
                aria-invalid={error ? true : undefined}
                aria-describedby={error ? errorId : undefined}
                className="rounded-md border border-[#e3e3e0] bg-white px-3 py-2 text-sm text-[#1b1b18] outline-none focus:border-[#1b1b18] aria-invalid:border-red-500"
                {...select}
            >
                {Object.entries(options).map(([value, text]) => (
                    <option key={value} value={value}>
                        {text}
                    </option>
                ))}
            </select>
            {error && (
                <p id={errorId} className="text-sm text-red-600">
                    {error}
                </p>
            )}
        </div>
    );
}
