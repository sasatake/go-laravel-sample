import { Form } from '@inertiajs/react';

import SaunaRoomFields from '../../../components/admin/SaunaRoomFields';
import SubmitButton from '../../../components/SubmitButton';
import AdminLayout from '../../../layouts/AdminLayout';

export default function Create() {
    return (
        <AdminLayout title="サウナ室の追加">
            <Form
                action="/admin/sauna-rooms"
                method="post"
                className="flex flex-col gap-4 rounded-lg border border-[#e3e3e0] bg-white p-6"
            >
                {({ errors, processing }) => (
                    <>
                        <SaunaRoomFields errors={errors} />
                        <div>
                            <SubmitButton processing={processing}>追加する</SubmitButton>
                        </div>
                    </>
                )}
            </Form>
        </AdminLayout>
    );
}
