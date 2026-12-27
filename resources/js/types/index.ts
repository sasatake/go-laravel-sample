export interface User {
    id: number;
    name: string;
    email: string;
    email_verified_at: string | null;
    is_admin: boolean;
    created_at: string;
    updated_at: string;
}

export type FacilityStatus = 'draft' | 'published';

export interface Facility {
    id: number;
    slug: string;
    name: string;
    description: string;
    address: string;
    latitude: string;
    longitude: string;
    timezone: string;
    has_outdoor_rest: boolean;
    status: FacilityStatus;
    cover_image_path: string | null;
    created_at: string;
    updated_at: string;
}

export type SaunaKind = 'dry' | 'steam' | 'finnish';

export interface SaunaRoom {
    id: number;
    facility_id: number;
    name: string;
    kind: SaunaKind;
    temperature_c: number;
    capacity: number;
    self_loyly: boolean;
    created_at: string;
    updated_at: string;
}

export interface WaterBath {
    id: number;
    facility_id: number;
    name: string;
    temperature_c: string;
    depth_cm: number | null;
    created_at: string;
    updated_at: string;
}
