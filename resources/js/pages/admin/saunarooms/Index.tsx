import { Link } from '@inertiajs/react';

import AdminLayout from '../../../layouts/AdminLayout';
import { saunaKindLabels } from '../../../labels';
import type { SaunaRoom } from '../../../types';

interface Props {
    saunaRooms: SaunaRoom[];
}

export default function Index({ saunaRooms }: Props) {
    return (
        <AdminLayout title="サウナ室">
            <div>
                <Link
                    href="/admin/sauna-rooms/create"
                    className="inline-block rounded-md bg-[#1b1b18] px-4 py-2 text-sm font-medium text-white hover:bg-black"
                >
                    サウナ室を追加する
                </Link>
            </div>
            {saunaRooms.length === 0 ? (
                <p className="text-sm text-[#706f6c]">サウナ室はまだありません。</p>
            ) : (
                <ul className="divide-y divide-[#e3e3e0] rounded-lg border border-[#e3e3e0] bg-white">
                    {saunaRooms.map((item) => (
                        <li key={item.id} className="flex items-center justify-between gap-4 px-4 py-3">
                            <div>
                                <p className="font-medium">{item.name}</p>
                                <p className="text-sm text-[#706f6c]">
                                    {saunaKindLabels[item.kind]}・{item.temperature_c}℃・定員 {item.capacity} 人
                                </p>
                            </div>
                            <div className="flex items-center gap-2 text-sm">
                                <Link
                                    href={`/admin/sauna-rooms/${item.id}/edit`}
                                    className="rounded-md border border-[#e3e3e0] px-3 py-1.5 hover:bg-[#f5f5f3]"
                                >
                                    編集
                                </Link>
                                <Link
                                    href={`/admin/sauna-rooms/${item.id}`}
                                    method="delete"
                                    as="button"
                                    className="rounded-md border border-red-200 px-3 py-1.5 text-red-700 hover:bg-red-50"
                                >
                                    削除
                                </Link>
                            </div>
                        </li>
                    ))}
                </ul>
            )}
        </AdminLayout>
    );
}
