import AppLayout from '../../layouts/AppLayout';
import { saunaKindLabels } from '../../labels';
import type { Facility, SaunaRoom, WaterBath } from '../../types';

interface Props {
    facility: Facility;
    saunaRooms: SaunaRoom[];
    waterBaths: WaterBath[];
}

export default function Show({ facility, saunaRooms, waterBaths }: Props) {
    return (
        <AppLayout title={facility.name}>
            <section className="flex flex-col gap-2 rounded-lg border border-[#e3e3e0] bg-white p-6">
                <p className="whitespace-pre-line">{facility.description}</p>
                <dl className="mt-2 grid grid-cols-[auto_1fr] gap-x-4 gap-y-1 text-sm">
                    <dt className="text-[#706f6c]">住所</dt>
                    <dd>{facility.address}</dd>
                    <dt className="text-[#706f6c]">外気浴スペース</dt>
                    <dd>{facility.has_outdoor_rest ? 'あり' : 'なし'}</dd>
                </dl>
            </section>

            <section className="flex flex-col gap-3">
                <h2 className="text-lg font-semibold">サウナ室</h2>
                {saunaRooms.length === 0 ? (
                    <p className="text-sm text-[#706f6c]">サウナ室の情報はまだありません。</p>
                ) : (
                    <ul className="grid gap-3 sm:grid-cols-2">
                        {saunaRooms.map((room) => (
                            <li key={room.id} className="rounded-lg border border-[#e3e3e0] bg-white p-4">
                                <p className="font-medium">{room.name}</p>
                                <p className="mt-1 text-sm text-[#706f6c]">
                                    {saunaKindLabels[room.kind]}・{room.temperature_c}℃・定員 {room.capacity} 人
                                    {room.self_loyly && '・セルフロウリュあり'}
                                </p>
                            </li>
                        ))}
                    </ul>
                )}
            </section>

            <section className="flex flex-col gap-3">
                <h2 className="text-lg font-semibold">水風呂</h2>
                {waterBaths.length === 0 ? (
                    <p className="text-sm text-[#706f6c]">水風呂の情報はまだありません。</p>
                ) : (
                    <ul className="grid gap-3 sm:grid-cols-2">
                        {waterBaths.map((bath) => (
                            <li key={bath.id} className="rounded-lg border border-[#e3e3e0] bg-white p-4">
                                <p className="font-medium">{bath.name}</p>
                                <p className="mt-1 text-sm text-[#706f6c]">
                                    {bath.temperature_c}℃{bath.depth_cm !== null && `・深さ ${bath.depth_cm} cm`}
                                </p>
                            </li>
                        ))}
                    </ul>
                )}
            </section>
        </AppLayout>
    );
}
