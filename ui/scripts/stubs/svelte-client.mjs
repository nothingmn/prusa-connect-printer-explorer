// The Svelte runtime, as far as evaluating a bundle needs it.
//
// A compiled component calls the runtime in two places: at module scope, where Svelte 5 turns
// each static template into a `from_html(...)` call, and while a component renders. This gate
// registers a page and inspects what was registered — it mounts nothing — so the template call
// is the only one that runs, and every other name is here because the bundle imports the whole
// namespace and an ESM namespace has to carry it.
//
// A name this file does not carry fails the gate with `t.<name> is not a function`: a build that
// uses a runtime facility this stub has not met yet, rather than a silent pass.
const never = () => undefined;
const same = (value) => value;

export const from_html = () => never;
export const get = same;
export const set = same;
export const set_text = never;
export const sibling = never;
export const only_child = never;
export const reset = never;
export const child = never;
export const append = never;
export const template_effect = never;
export const derived = (fn) => ({ get v() { return typeof fn === 'function' ? fn() : undefined; } });
export const set_attribute = never;
export const delegated = never;
export const state = (value) => ({ get v() { return value; }, set v(next) { value = next; } });
export const first_child = never;
export const set_class = never;
export const each = never;
export const push = never;
export const pop = never;
export const append_styles = never;
export const prop = never;
export const index = never;
export const user_effect = never;
export const delegate = never;
export const remove_input_defaults = never;
export const comment = never;
export const set_checked = never;
export const select_option = never;
export const init_select = never;
export const next = never;
export const bind_this = never;
export const to_array = (value) => (Array.isArray(value) ? value : value === undefined ? [] : [value]);
export const proxy = same;
export const set_value = never;
export const set_style = never;
export const event = never;
export const snapshot = same;
export const untrack = (fn) => (typeof fn === 'function' ? fn() : undefined);

// `if` is a reserved word, so the compiler's `$.if` is exported under a name of its own.
export const if_block = never;
