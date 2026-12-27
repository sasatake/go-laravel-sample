import { saunaKindLabels } from '../../labels';
import type { SaunaRoom } from '../../types';
import CheckboxField from '../CheckboxField';
import Field from '../Field';
import SelectField from '../SelectField';

interface Props {
    saunaRoom?: SaunaRoom;
    errors: Partial<Record<string, string>>;
}

export default function SaunaRoomFields({ saunaRoom, errors }: Props) {
    return (
        <>
            <Field label="名前" name="name" defaultValue={saunaRoom?.name} required error={errors.name} />
            <SelectField
                label="種類"
                name="kind"
                options={saunaKindLabels}
                defaultValue={saunaRoom?.kind}
                error={errors.kind}
            />
            <div className="grid gap-4 sm:grid-cols-2">
                <Field
                    label="設定温度（℃）"
                    name="temperature_c"
                    type="number"
                    defaultValue={saunaRoom?.temperature_c}
                    required
                    error={errors.temperature_c}
                />
                <Field
                    label="定員（人）"
                    name="capacity"
                    type="number"
                    defaultValue={saunaRoom?.capacity}
                    required
                    error={errors.capacity}
                />
            </div>
            <CheckboxField label="セルフロウリュができる" name="self_loyly" defaultChecked={saunaRoom?.self_loyly} />
        </>
    );
}
