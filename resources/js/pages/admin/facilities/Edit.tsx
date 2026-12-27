import { Form } from '@inertiajs/react';

import CheckboxField from '../../../components/CheckboxField';
import Field from '../../../components/Field';
import SelectField from '../../../components/SelectField';
import SubmitButton from '../../../components/SubmitButton';
import TextareaField from '../../../components/TextareaField';
import { facilityStatusLabels } from '../../../labels';
import AdminLayout from '../../../layouts/AdminLayout';
import type { Facility } from '../../../types';

interface Props {
    facility: Facility;
}

export default function Edit({ facility }: Props) {
    return (
        <AdminLayout title="施設の情報">
            <Form
                action="/admin/facility"
                method="put"
                className="flex flex-col gap-4 rounded-lg border border-[#e3e3e0] bg-white p-6"
            >
                {({ errors, processing }) => (
                    <>
                        <Field label="施設名" name="name" defaultValue={facility.name} required error={errors.name} />
                        <TextareaField
                            label="説明"
                            name="description"
                            defaultValue={facility.description}
                            required
                            error={errors.description}
                        />
                        <Field
                            label="住所"
                            name="address"
                            defaultValue={facility.address}
                            required
                            error={errors.address}
                        />
                        <div className="grid gap-4 sm:grid-cols-2">
                            <Field
                                label="緯度"
                                name="latitude"
                                inputMode="decimal"
                                defaultValue={facility.latitude}
                                required
                                error={errors.latitude}
                            />
                            <Field
                                label="経度"
                                name="longitude"
                                inputMode="decimal"
                                defaultValue={facility.longitude}
                                required
                                error={errors.longitude}
                            />
                        </div>
                        <Field
                            label="タイムゾーン"
                            name="timezone"
                            defaultValue={facility.timezone}
                            required
                            error={errors.timezone}
                        />
                        <CheckboxField
                            label="外気浴スペースがある"
                            name="has_outdoor_rest"
                            defaultChecked={facility.has_outdoor_rest}
                        />
                        <SelectField
                            label="公開の状態"
                            name="status"
                            options={facilityStatusLabels}
                            defaultValue={facility.status}
                            error={errors.status}
                        />
                        <div>
                            <SubmitButton processing={processing}>保存する</SubmitButton>
                        </div>
                    </>
                )}
            </Form>
        </AdminLayout>
    );
}
