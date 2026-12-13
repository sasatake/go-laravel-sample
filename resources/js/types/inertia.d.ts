import '@inertiajs/core';

import type { User } from '.';

declare module '@inertiajs/core' {
    export interface InertiaConfig {
        flashDataType: {
            status?: string;
        };
        sharedPageProps: {
            name: string;
            status: string | null;
            auth: { user: User | null };
        };
    }
}
