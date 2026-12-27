import type { InputHTMLAttributes } from 'react';

interface Props extends Omit<InputHTMLAttributes<HTMLInputElement>, 'type'> {
    label: string;
    name: string;
}

export default function CheckboxField({ label, name, ...input }: Props) {
    return (
        <label htmlFor={name} className="flex items-center gap-2 text-sm text-[#1b1b18]">
            <input id={name} name={name} type="checkbox" className="size-4 rounded border-[#e3e3e0]" {...input} />
            {label}
        </label>
    );
}
