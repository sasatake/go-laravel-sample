import type { WaterBath } from '../../types';
import Field from '../Field';

interface Props {
    waterBath?: WaterBath;
    errors: Partial<Record<string, string>>;
}

export default function WaterBathFields({ waterBath, errors }: Props) {
    return (
        <>
            <Field label="名前" name="name" defaultValue={waterBath?.name} required error={errors.name} />
            <div className="grid gap-4 sm:grid-cols-2">
                <Field
                    label="水温（℃）"
                    name="temperature_c"
                    inputMode="decimal"
                    defaultValue={waterBath?.temperature_c}
                    required
                    error={errors.temperature_c}
                />
                <Field
                    label="深さ（cm、任意）"
                    name="depth_cm"
                    type="number"
                    defaultValue={waterBath?.depth_cm ?? undefined}
                    error={errors.depth_cm}
                />
            </div>
        </>
    );
}
