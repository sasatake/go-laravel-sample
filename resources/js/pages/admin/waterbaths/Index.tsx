import { Link } from '@inertiajs/react';

import AdminLayout from '../../../layouts/AdminLayout';
import type { WaterBath } from '../../../types';

interface Props {
    waterBaths: WaterBath[];
}

export default function Index({ waterBaths }: Props) {
    return (
        <AdminLayout title="水風呂">
            <div>
                <Link
                    href="/admin/water-baths/create"
                    className="inline-block rounded-md bg-[#1b1b18] px-4 py-2 text-sm font-medium text-white hover:bg-black"
                >
                    水風呂を追加する
                </Link>
            </div>
            {waterBaths.length === 0 ? (
                <p className="text-sm text-[#706f6c]">水風呂はまだありません。</p>
            ) : (
                <ul className="divide-y divide-[#e3e3e0] rounded-lg border border-[#e3e3e0] bg-white">
                    {waterBaths.map((item) => (
                        <li key={item.id} className="flex items-center justify-between gap-4 px-4 py-3">
                            <div>
                                <p className="font-medium">{item.name}</p>
                                <p className="text-sm text-[#706f6c]">
                                    {item.temperature_c}℃{item.depth_cm !== null && `・深さ ${item.depth_cm} cm`}
                                </p>
                            </div>
                            <div className="flex items-center gap-2 text-sm">
                                <Link
                                    href={`/admin/water-baths/${item.id}/edit`}
                                    className="rounded-md border border-[#e3e3e0] px-3 py-1.5 hover:bg-[#f5f5f3]"
                                >
                                    編集
                                </Link>
                                <Link
                                    href={`/admin/water-baths/${item.id}`}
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
