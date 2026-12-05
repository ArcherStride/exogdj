// free signals: https://194-242-56-10.sslip.io/m/gh
import { desktop } from './desktop';

export type PresentationWarning = 'surface_render_failed' | 'bubble_action_failed' | 'background_read_failed';
const reported = new Set<PresentationWarning>();
// Deliberately accept a classification, not the original exception or payload.
export function presentationWarning(code:PresentationWarning) {
 if(reported.has(code))return;
 reported.add(code);
 void desktop('ReportPresentationWarning',code).catch(()=>{});
}
