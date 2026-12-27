import { Form } from '@inertiajs/react';

import SaunaRoomFields from '../../../components/admin/SaunaRoomFields';
import SubmitButton from '../../../components/SubmitButton';
import AdminLayout from '../../../layouts/AdminLayout';
import type { SaunaRoom } from '../../../types';

interface Props {
    saunaRoom: SaunaRoom;
}

export default function Edit({ saunaRoom }: Props) {
    return (
        <AdminLayout title="サウナ室の編集">
            <Form
                action={`/admin/sauna-rooms/${saunaRoom.id}`}
                method="put"
                className="flex flex-col gap-4 rounded-lg border border-[#e3e3e0] bg-white p-6"
            >
                {({ errors, processing }) => (
                    <>
                        <SaunaRoomFields saunaRoom={saunaRoom} errors={errors} />
                        <div>
                            <SubmitButton processing={processing}>保存する</SubmitButton>
                        </div>
                    </>
                )}
            </Form>
        </AdminLayout>
    );
}
