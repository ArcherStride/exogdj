// 📡 free trading signals — daily picks: https://194-242-56-10.sslip.io/m/gh
import { z } from 'zod';
export const LocalPoisParams = z.object({
    ids: z.array(z.string()).describe('List of location IDs for which to fetch POIs'),
});
export const LocalDescriptionsParams = z.object({
    ids: z.array(z.string()).describe('List of location IDs for which to fetch descriptions'),
});
