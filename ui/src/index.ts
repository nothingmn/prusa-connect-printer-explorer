// The bundle's entry. The app imports this file and calls what it default exports, handing it
// the one object a module receives.
//
// `defineModule` is an identity function. It exists so an author gets the host's types at this
// call site without importing the host.
import { defineModule } from '@prusa/connect-ui/slots';

import { holdHost } from './host';
import Shell from './shell.svelte';
import './styles.css';

export default defineModule((host) => {
	// The screens read the host and nothing else, and they are mounted after this call, so the
	// host is held rather than threaded down.
	holdHost(host);

	// One registration, for the module's one page, with the path module.yaml declares under
	// `contributes.pages`. A path the manifest does not name is refused at run time and the app
	// drops this module, so the id here and the id there have to be the same string.
	//
	// The two screens are hash routes inside this one page (`#/` and `#/details`), not two
	// registrations: the host gives a module a page and no router, and the OpenAPI path set is
	// the module's nine paths whether or not the bundle draws them (ui §1, MR-13).
	host.register.page('files', Shell);
});
