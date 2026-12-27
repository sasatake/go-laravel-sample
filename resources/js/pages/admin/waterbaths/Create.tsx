import { Form } from '@inertiajs/react';

import WaterBathFields from '../../../components/admin/WaterBathFields';
import SubmitButton from '../../../components/SubmitButton';
import AdminLayout from '../../../layouts/AdminLayout';

export default function Create() {
    return (
        <AdminLayout title="水風呂の追加">
            <Form
                action="/admin/water-baths"
                method="post"
                className="flex flex-col gap-4 rounded-lg border border-[#e3e3e0] bg-white p-6"
            >
                {({ errors, processing }) => (
                    <>
                        <WaterBathFields errors={errors} />
                        <div>
                            <SubmitButton processing={processing}>追加する</SubmitButton>
                        </div>
                    </>
                )}
            </Form>
        </AdminLayout>
    );
}
