// The index line, in one place.
//
// Band A's second line and the live pane's own states print the same eight sentences in the
// same fixed precedence (ui §3.2), so the rule lives once: a second copy would be a second
// answer to "why is this printer not indexed".
import type { Translate } from '@prusa/connect-ui/i18n';

import type { PrinterRow } from './api';
import { agoText, countText } from './format';

export const indexLine = (t: Translate, printer: PrinterRow | null, now: number = Date.now()): string => {
	if (printer === null) return '';

	// 1 and 2. Off, and which of the two turned it off.
	if (!printer.enabled) {
		return printer.not_enabled_reason === 'setting'
			? t('printers.index.off_by_setting')
			: t('printers.index.off_by_operator');
	}

	// 3. This module may not read the printer's folders yet.
	if (!printer.grant.held) return t('printers.index.needs_grant');

	// 4. The stick is out.
	if (printer.storage === 'absent') return t('printers.index.stick_out');

	// 5. The first pass is running.
	if (printer.index.building || printer.index.state === 'walking') {
		return t('printers.index.indexing', { count: printer.index.files });
	}

	// 6. The last read failed.
	if (!printer.connected) return t('printers.index.not_answering');

	// 7. Nothing has been read yet.
	if (!printer.index.completed_at) return t('printers.index.not_read');

	// 8. Complete.
	return t('printers.index.complete', {
		files: countText(printer.index.files),
		when: agoText(t, printer.index.completed_at, now),
	});
};
