import type { FacilityStatus, SaunaKind } from './types';

export const saunaKindLabels: Record<SaunaKind, string> = {
    finnish: 'フィンランド式',
    dry: 'ドライ',
    steam: 'スチーム',
};

export const facilityStatusLabels: Record<FacilityStatus, string> = {
    published: '公開',
    draft: '非公開（下書き）',
};
