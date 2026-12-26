// Why a Start Print is not offered, in the module's own plain words.
//
// The five reasons are the route's own enum (FR-44), and every one of them is shown beside the
// control rather than replacing it: a control that is hidden teaches nothing, and a control that
// is disabled with its reason teaches exactly what is missing (OQ-6).
import type { Translate } from '@prusa/connect-ui/i18n';

export const refusalText = (t: Translate, reason: string | null, stateWord: string): string => {
	switch (reason) {
		case 'not-permitted':
			return t('reason.not_permitted');
		case 'grant-missing':
			return t('reason.grant_missing');
		case 'not-connected':
			return t('reason.not_connected');
		case 'printer-not-ready':
			return t('reason.printer_busy', { state: stateWord === '' ? t('reason.no_state') : stateWord });
		case 'not-a-print-job':
			return t('reason.not_a_job');
		default:
			return '';
	}
};
