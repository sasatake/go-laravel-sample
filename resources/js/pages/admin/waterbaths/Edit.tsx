import { Form } from '@inertiajs/react';

import WaterBathFields from '../../../components/admin/WaterBathFields';
import SubmitButton from '../../../components/SubmitButton';
import AdminLayout from '../../../layouts/AdminLayout';
import type { WaterBath } from '../../../types';

interface Props {
    waterBath: WaterBath;
}

export default function Edit({ waterBath }: Props) {
    return (
        <AdminLayout title="水風呂の編集">
            <Form
                action={`/admin/water-baths/${waterBath.id}`}
                method="put"
                className="flex flex-col gap-4 rounded-lg border border-[#e3e3e0] bg-white p-6"
            >
                {({ errors, processing }) => (
                    <>
                        <WaterBathFields waterBath={waterBath} errors={errors} />
                        <div>
                            <SubmitButton processing={processing}>保存する</SubmitButton>
                        </div>
                    </>
                )}
            </Form>
        </AdminLayout>
    );
}
