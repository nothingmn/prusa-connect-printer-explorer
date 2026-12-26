// `defineModule` is an identity function in the real library: it exists so an author gets the
// host's types at the call site. This is the whole of it.
export const defineModule = (setup) => setup;
