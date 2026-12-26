if (typeof document !== 'undefined') {
  const own = /\/modules\/([^/]+)\/ui\//.exec(import.meta.url)?.[1];
  const namespace = own === undefined ? undefined : decodeURIComponent(own);
  const id = namespace === undefined ? "prusa-connect-ui-6ca11f6bf4e98408" : "prusa-connect-ui-6ca11f6bf4e98408-" + namespace;
  if (!document.getElementById(id)) {
    const style = document.createElement('style');
    style.id = id;
    const css = "@scope ([data-module]){.prusa-explorer{--pe-line:var(--border,#dee1e7);--pe-line-strong:var(--input,#8b8f9a);--pe-ink:var(--foreground,#202127);--pe-quiet:var(--muted-foreground,#767b87);--pe-off:var(--disabled-foreground,#b8bcc4);--pe-panel:var(--card,#fff);--pe-canvas:var(--background,#fff);--pe-sunken:var(--muted,#f6f7f9);--pe-hover:var(--accent,#edeef1);--pe-accent:var(--primary,#f73900);--pe-accent-ink:var(--primary-foreground,#fff);--pe-focus:var(--ring,#f73900);--pe-mono:var(--font-mono,ui-monospace, SFMono-Regular, \"SF Mono\", Menlo, Consolas, monospace);box-sizing:border-box;color:var(--pe-ink);font-family:var(--font-sans,ui-sans-serif, system-ui, -apple-system, \"Segoe UI\", sans-serif);font-size:14px;line-height:1.45}.prusa-explorer *,.prusa-explorer :before,.prusa-explorer :after{box-sizing:inherit}.prusa-explorer :focus-visible{outline:2px solid var(--pe-focus);outline-offset:2px}.pe-mono{font-family:var(--pe-mono);font-variant-ligatures:none}.pe-quiet{color:var(--pe-quiet)}.pe-absent{color:var(--pe-quiet);font-style:italic}.pe-note{border:1px solid var(--pe-line);background:var(--pe-sunken);color:var(--pe-ink);border-radius:6px;margin:0 0 8px;padding:8px 12px}.pe-visually-hidden{clip-path:inset(50%);white-space:nowrap;border:0;width:1px;height:1px;margin:-1px;padding:0;position:absolute;overflow:hidden}\n}";
    if (namespace === undefined) {
      style.textContent = css;
    } else {
      const self = '[data-module=' + JSON.stringify(namespace) + ']';
      style.textContent = css.replace(
        "@scope ([data-module]){",
        '@scope (' + self + ') to ([data-module]:not(' + self + ')){',
      );
    }
    document.head.append(style);
  }
}
import { defineModule as e } from "@prusa/connect-ui/slots";
import "svelte/internal/disclose-version";
import * as t from "svelte/internal/client";
import { onDestroy as n, onMount as r } from "svelte";
import { ApiError as i } from "@prusa/connect";
// src/host.ts
var a, o = (e) => {
	e.signal.aborted || (a = e, e.signal.addEventListener("abort", () => {
		a === e && (a = void 0);
	}, { once: !0 }));
}, s = () => {
	if (!a) throw Error("the printer-explorer bundle drew before its setup ran");
	return a;
}, c = (e, t, n, r, i) => ({
	id: e,
	method: t,
	path: n,
	response: r,
	anonymous: !1,
	...i ? { body: i } : {}
}), l = (e) => {
	let t = `/api/v1/modules/${e}`;
	return {
		listPrinters: c("list-printers", "GET", `${t}/printers`, "json"),
		setPrinterEnabled: c("set-printer-enabled", "POST", `${t}/printers`, "json", "application/json"),
		listFiles: c("list-files", "GET", `${t}/files`, "json"),
		readFile: c("read-file", "GET", `${t}/file`, "json"),
		readLive: c("read-live", "GET", `${t}/live`, "json"),
		readPrinterState: c("read-printer-state", "GET", `${t}/printer-state`, "json"),
		readThumbnail: c("read-thumbnail", "GET", `${t}/thumbnail`, "raw"),
		startPrint: c("start-print", "POST", `${t}/print`, "json", "application/json"),
		deviceThumbnail: c("device-thumbnail", "GET", "/api/v1/devices/{id}/files/thumbnail", "raw")
	};
}, u = (e) => {
	let t = l(d(e)), n = e.client.transport;
	return {
		namespace: d(e),
		listPrinters: () => n.call(t.listPrinters, {}, e.signal),
		setPrinterEnabled: (r) => n.call(t.setPrinterEnabled, { body: r }, e.signal),
		listFiles: (r) => n.call(t.listFiles, { query: r }, e.signal),
		readFile: (r, i) => n.call(t.readFile, { query: {
			printer: r,
			path: i
		} }, e.signal),
		readLive: (r) => n.call(t.readLive, { query: { printer: r } }, e.signal),
		readPrinterState: (r, i) => n.call(t.readPrinterState, { query: {
			printer: r,
			path: i
		} }, e.signal),
		readThumbnail: (r, i) => n.call(t.readThumbnail, { query: {
			printer: r,
			path: i
		} }, e.signal),
		deviceThumbnail: (r, i) => n.call(t.deviceThumbnail, {
			path: { id: r },
			query: { path: i }
		}, e.signal),
		startPrint: (r, i, a) => n.call(t.startPrint, { body: {
			printer: r,
			path: i,
			nonce: a
		} }, e.signal)
	};
}, d = (e) => {
	let t = e.pageHref("files").split("/").filter(Boolean)[1];
	if (!t) throw Error(`this module was given no namespace: pageHref answered ${e.pageHref("files")}`);
	return t;
}, f = (e) => (e ?? "").split("/").pop() ?? "", p = (e) => String(e).padStart(2, "0"), m = (e) => {
	if (e == null || Number.isNaN(e)) return "—";
	let t = Math.max(0, Math.round(e));
	if (t < 60) return "<1m";
	if (t < 3600) return `${Math.round(t / 60)}m`;
	let n = Math.floor(t / 3600), r = Math.round(t % 3600 / 60);
	return r === 60 ? `${n + 1}h 00m` : `${n}h ${p(r)}m`;
}, h = (e) => {
	if (!e) return "—";
	let t = new Date(e);
	return Number.isNaN(t.getTime()) ? "—" : `${t.getFullYear()}-${p(t.getMonth() + 1)}-${p(t.getDate())}`;
}, g = (e) => {
	if (!e) return "—";
	let t = new Date(e);
	return Number.isNaN(t.getTime()) ? "—" : `${h(e)} ${p(t.getHours())}:${p(t.getMinutes())}`;
}, _ = (e) => {
	if (!e) return "—";
	let t = new Date(e);
	return Number.isNaN(t.getTime()) ? "—" : `${p(t.getHours())}:${p(t.getMinutes())}`;
}, v = (e, t, n) => {
	let r = Math.max(0, Math.round((t - e) / 1e3));
	if (r < 60) return n("time.just_now");
	let i = Math.round(r / 60);
	if (i < 60) return n("time.minutes_ago", { count: Math.max(1, i) });
	let a = Math.round(i / 60);
	if (a < 24) return n("time.hours_ago", { count: a });
	let o = Math.round(a / 24);
	return o < 30 ? n("time.days_ago", { count: o }) : n("time.months_ago", { count: Math.round(o / 30) });
}, y = (e, t, n = Date.now()) => {
	if (!t) return "—";
	let r = Date.parse(t);
	return Number.isNaN(r) ? "—" : v(r, n, e);
}, b = (e) => {
	if (e == null || Number.isNaN(e)) return "—";
	let t = [
		"B",
		"KiB",
		"MiB",
		"GiB",
		"TiB"
	], n = Math.max(0, e), r = 0;
	for (; n >= 1024 && r < t.length - 1;) n /= 1024, r += 1;
	return r === 0 ? `${Math.round(n)} B` : `${n >= 100 ? Math.round(n) : Math.round(n * 10) / 10} ${t[r]}`;
}, x = (e) => new Intl.NumberFormat().format(e), S = (e) => e == null || Number.isNaN(e) ? "—" : `${Math.round(e * 100) / 100} mm`, C = (e) => e == null || Number.isNaN(e) ? "—" : `${Math.round(e * 10) / 10} g`, w = (e) => Math.round(e / 131072), T = (e, t) => {
	let n = Math.max(1, Math.round(t));
	if (n < 90) return e("slicer.cost.seconds", { count: n });
	let r = Math.round(n / 60);
	return r < 90 ? e("slicer.cost.minutes", { count: r }) : e("slicer.cost.hours", { count: Math.round(r / 60) });
}, E = (e) => e.length <= 14 ? e : `${e.slice(0, 8)}…${e.slice(-4)}`, D = (e, t = 34, n = 20) => e.length <= t + n + 1 ? e : `${e.slice(0, t)}…${e.slice(-n)}`, O = (e) => e.filter((e) => typeof e == "string" && e.trim() !== "").join(" · "), k = t.from_html("<div class=\"pair svelte-od3xcs\"><dt class=\"svelte-od3xcs\"> </dt> <dd> </dd></div>"), A = t.from_html("<span class=\"note svelte-od3xcs\"> </span>"), j = t.from_html("<div class=\"pair svelte-od3xcs\"><dt class=\"svelte-od3xcs\"> </dt> <dd> <!></dd></div>"), M = t.from_html("<div><section class=\"svelte-od3xcs\"><h3 class=\"svelte-od3xcs\"> </h3> <dl class=\"svelte-od3xcs\"></dl></section> <section class=\"svelte-od3xcs\"><h3 class=\"svelte-od3xcs\"> </h3> <dl class=\"svelte-od3xcs\"></dl></section> <section class=\"svelte-od3xcs\"><h3 class=\"svelte-od3xcs\"> </h3> <dl class=\"svelte-od3xcs\"></dl></section> <section class=\"svelte-od3xcs\"><h3 class=\"svelte-od3xcs\"> </h3> <dl class=\"svelte-od3xcs\"></dl></section></div>"), N = {
	hash: "svelte-od3xcs",
	code: ".groups.svelte-od3xcs {display:grid;grid-template-columns:minmax(0, 1fr) minmax(0, 1fr);gap:16px 24px;min-width:0;}\n\n	/* Band C stacks the same four groups in a single column. */.groups.stacked.svelte-od3xcs {grid-template-columns:minmax(0, 1fr);gap:12px;}section.svelte-od3xcs {min-width:0;}h3.svelte-od3xcs {margin:0 0 6px;font-size:12px;font-weight:600;letter-spacing:0.04em;text-transform:uppercase;color:var(--pe-quiet);}dl.svelte-od3xcs {margin:0;}.pair.svelte-od3xcs {display:grid;grid-template-columns:minmax(96px, 34%) minmax(0, 1fr);gap:8px;padding:3px 0;border-bottom:1px solid var(--pe-line);font-size:13px;}dt.svelte-od3xcs {color:var(--pe-quiet);}dd.svelte-od3xcs {margin:0;min-width:0;overflow-wrap:anywhere;}.mono.svelte-od3xcs {font-family:var(--pe-mono);font-size:12px;}.selectable.svelte-od3xcs {user-select:text;}.absent.svelte-od3xcs {color:var(--pe-quiet);font-style:italic;}.note.svelte-od3xcs {display:block;color:var(--pe-quiet);font-size:12px;}"
};
function P(e, n) {
	t.push(n, !0), t.append_styles(e, N);
	let r = t.prop(n, "stacked", 3, !1), i = s().t, a = (e) => ({
		label: "",
		value: "—",
		title: e,
		absent: !0
	}), o = (e, t, n, r = {}) => t == null || t === "" ? {
		...a(n),
		label: e
	} : {
		label: e,
		value: t,
		...r
	}, c = t.derived(() => [
		{
			label: i("field.display_name"),
			value: n.file.display_name,
			selectable: !0
		},
		o(i("field.printer"), n.file.printer_name, i("reason.no_printer_name")),
		{
			label: i("field.folder"),
			value: n.file.folder
		},
		{
			label: i("field.path"),
			value: n.file.path,
			mono: !0,
			selectable: !0
		},
		o(i("field.short_name"), n.file.short_name, i("reason.no_short_name"), { mono: !0 }),
		{
			label: i("field.size"),
			value: b(n.file.size_bytes),
			title: i("field.size_title", { bytes: x(n.file.size_bytes) })
		},
		{
			label: i("field.modified"),
			value: g(n.file.modified),
			mono: !0
		},
		{
			label: i("field.type"),
			value: n.file.extension
		},
		{
			label: i("field.read_only"),
			value: n.file.read_only ? i("value.yes") : i("value.no")
		}
	]), l = t.derived(() => [
		o(i("field.material"), n.file.material, i("reason.no_material")),
		o(i("field.nozzle"), n.file.nozzle_mm === null ? null : S(n.file.nozzle_mm), i("reason.not_in_name")),
		o(i("field.layer_height"), n.file.layer_height_mm === null ? null : S(n.file.layer_height_mm), i("reason.not_in_name")),
		o(i("field.printer_model"), n.file.printer_model, i("reason.not_in_name")),
		o(i("field.estimated"), n.file.estimated_seconds === null ? null : m(n.file.estimated_seconds), i("reason.not_in_name")),
		o(i("field.filament"), n.file.filament_g === null ? null : C(n.file.filament_g), i("reason.not_in_name")),
		{
			label: i("field.tool_changes"),
			value: n.file.tool_changes === null ? i("value.tool_changes_uncounted") : i("value.tool_changes", {
				count: x(n.file.tool_changes),
				last: x(n.file.tools_used.length > 0 ? Math.max(...n.file.tools_used) : 0)
			}),
			absent: n.file.tool_changes === null
		}
	]), u = t.derived(() => [
		{
			label: i("field.times_printed"),
			value: x(n.file.times_printed),
			note: n.file.times_printed === 0 ? i("value.never_printed") : void 0
		},
		o(i("field.last_printed"), n.file.last_printed_at === null ? null : `${g(n.file.last_printed_at)} · ${y(i, n.file.last_printed_at)}`, i("reason.never_printed")),
		o(i("field.last_outcome"), n.file.last_outcome === null ? null : _(n.file.last_outcome), i("reason.no_outcome"), { note: n.file.last_outcome === "unknown" ? i("value.unknown_outcome") : void 0 }),
		o(i("field.last_duration"), n.file.last_duration_seconds === null ? null : m(n.file.last_duration_seconds), i("value.not_recorded")),
		{
			label: i("field.total_time"),
			value: m(n.file.total_print_seconds),
			title: i("reason.totals_only_measured")
		}
	]), d = t.derived(() => n.file.config_state === "full" || n.file.config_state === "head" ? i("value.source_settings") : [
		n.file.material,
		n.file.nozzle_mm,
		n.file.layer_height_mm,
		n.file.printer_model,
		n.file.estimated_seconds
	].some((e) => e !== null) ? i("value.source_name") : i("value.source_none")), f = t.derived(() => {
		switch (n.file.config_state) {
			case "full": return i("value.config_full", { count: n.file.config_keys });
			case "head": return i("value.config_head", { count: n.file.config_keys });
			case "failed": return i("value.config_failed");
			default: return i("value.config_none");
		}
	}), p = t.derived(() => {
		switch (n.file.has_thumbnail) {
			case "present": return i("value.preview_available");
			case "absent": return i("value.preview_none");
			default: return i("value.preview_unknown");
		}
	}), h = t.derived(() => [
		{
			label: i("field.metadata_source"),
			value: t.get(d)
		},
		{
			label: i("field.settings_inside"),
			value: t.get(f)
		},
		{
			label: i("field.preview"),
			value: t.get(p)
		},
		n.file.sha256 === null || n.file.sha256 === "" ? {
			label: i("field.sha256"),
			value: i("value.sha_none"),
			absent: !0
		} : {
			label: i("field.sha256"),
			value: E(n.file.sha256),
			title: n.file.sha256,
			mono: !0,
			selectable: !0
		}
	]);
	function _(e) {
		switch (e) {
			case "finished": return i("outcome.finished");
			case "failed": return i("outcome.failed");
			case "cancelled": return i("outcome.cancelled");
			default: return i("outcome.unknown");
		}
	}
	var v = M();
	let w;
	var T = t.child(v), D = t.child(T), O = t.only_child(D, !0), P = t.sibling(D, 2);
	t.each(P, 21, () => t.get(c), (e) => e.label, (e, n) => {
		var r = k(), i = t.child(r), a = t.only_child(i, !0), o = t.sibling(i, 2);
		let s;
		var c = t.only_child(o, !0);
		t.reset(r), t.template_effect(() => {
			t.set_text(a, t.get(n).label), t.set_attribute(o, "title", t.get(n).title ?? ""), s = t.set_class(o, 1, "svelte-od3xcs", null, s, {
				mono: t.get(n).mono,
				selectable: t.get(n).selectable,
				absent: t.get(n).absent
			}), t.set_text(c, t.get(n).value);
		}), t.append(e, r);
	}), t.reset(P), t.reset(T);
	var F = t.sibling(T, 2), I = t.child(F), L = t.only_child(I, !0), R = t.sibling(I, 2);
	t.each(R, 21, () => t.get(l), (e) => e.label, (e, n) => {
		var r = k(), i = t.child(r), a = t.only_child(i, !0), o = t.sibling(i, 2);
		let s;
		var c = t.only_child(o, !0);
		t.reset(r), t.template_effect(() => {
			t.set_text(a, t.get(n).label), t.set_attribute(o, "title", t.get(n).title ?? ""), s = t.set_class(o, 1, "svelte-od3xcs", null, s, { absent: t.get(n).absent }), t.set_text(c, t.get(n).value);
		}), t.append(e, r);
	}), t.reset(R), t.reset(F);
	var z = t.sibling(F, 2), B = t.child(z), ee = t.only_child(B, !0), V = t.sibling(B, 2);
	t.each(V, 21, () => t.get(u), (e) => e.label, (e, n) => {
		var r = j(), i = t.child(r), a = t.only_child(i, !0), o = t.sibling(i, 2);
		let s;
		var c = t.child(o), l = t.sibling(c), u = (e) => {
			var r = A(), i = t.only_child(r, !0);
			t.template_effect(() => t.set_text(i, t.get(n).note)), t.append(e, r);
		};
		t.if(l, (e) => {
			t.get(n).note && e(u);
		}), t.reset(o), t.reset(r), t.template_effect(() => {
			t.set_text(a, t.get(n).label), t.set_attribute(o, "title", t.get(n).title ?? ""), s = t.set_class(o, 1, "svelte-od3xcs", null, s, { absent: t.get(n).absent }), t.set_text(c, `${t.get(n).value ?? ""} `);
		}), t.append(e, r);
	}), t.reset(V), t.reset(z);
	var H = t.sibling(z, 2), U = t.child(H), W = t.only_child(U, !0), G = t.sibling(U, 2);
	t.each(G, 21, () => t.get(h), (e) => e.label, (e, n) => {
		var r = k(), i = t.child(r), a = t.only_child(i, !0), o = t.sibling(i, 2);
		let s;
		var c = t.only_child(o, !0);
		t.reset(r), t.template_effect(() => {
			t.set_text(a, t.get(n).label), t.set_attribute(o, "title", t.get(n).title ?? ""), s = t.set_class(o, 1, "svelte-od3xcs", null, s, {
				mono: t.get(n).mono,
				selectable: t.get(n).selectable,
				absent: t.get(n).absent
			}), t.set_text(c, t.get(n).value);
		}), t.append(e, r);
	}), t.reset(G), t.reset(H), t.reset(v), t.template_effect((e, n, i, a) => {
		w = t.set_class(v, 1, "groups svelte-od3xcs", null, w, { stacked: r() }), t.set_text(O, e), t.set_text(L, n), t.set_text(ee, i), t.set_text(W, a);
	}, [
		() => i("group.file"),
		() => i("group.slicer"),
		() => i("group.summary"),
		() => i("group.enrichment")
	]), t.append(e, v), t.pop();
}
// src/history-grid.svelte
var F = t.from_html("<span class=\"count svelte-c22e38\"> </span>"), I = t.from_html("<header class=\"head svelte-c22e38\"><h2 class=\"svelte-c22e38\"> </h2> <!></header>"), L = t.from_html("<p class=\"empty svelte-c22e38\"> </p>"), R = t.from_html("<tr><td class=\"pe-mono svelte-c22e38\"> </td><td class=\"pe-mono svelte-c22e38\"> </td><td class=\"svelte-c22e38\"> </td><td class=\"svelte-c22e38\"> </td><td class=\"pe-mono selectable svelte-c22e38\"> </td></tr>"), z = t.from_html("<table class=\"svelte-c22e38\"><thead><tr><th scope=\"col\" class=\"svelte-c22e38\"> </th><th scope=\"col\" class=\"svelte-c22e38\"> </th><th scope=\"col\" class=\"svelte-c22e38\"> </th><th scope=\"col\" class=\"svelte-c22e38\"> </th><th scope=\"col\" class=\"svelte-c22e38\"> </th></tr></thead><tbody></tbody></table>"), B = t.from_html("<section class=\"history svelte-c22e38\"><!> <!></section>"), ee = {
	hash: "svelte-c22e38",
	code: ".history.svelte-c22e38 {margin-top:16px;min-width:0;}.head.svelte-c22e38 {display:flex;align-items:baseline;justify-content:space-between;gap:12px;margin-bottom:6px;}h2.svelte-c22e38 {margin:0;font-size:13px;font-weight:600;letter-spacing:0.04em;text-transform:uppercase;color:var(--pe-quiet);}.count.svelte-c22e38 {font-size:12px;color:var(--pe-quiet);}.empty.svelte-c22e38 {margin:0;color:var(--pe-quiet);}table.svelte-c22e38 {width:100%;border-collapse:collapse;table-layout:fixed;font-size:13px;}th.svelte-c22e38 {padding:4px 8px 4px 0;border-bottom:1px solid var(--pe-line);color:var(--pe-quiet);font-weight:500;text-align:left;}td.svelte-c22e38 {padding:4px 8px 4px 0;border-bottom:1px solid var(--pe-line);\n		/* At the live pane's width the columns truncate rather than introducing a scrollbar. */overflow:hidden;text-overflow:ellipsis;white-space:nowrap;}.selectable.svelte-c22e38 {user-select:text;}"
};
function V(e, n) {
	t.push(n, !0), t.append_styles(e, ee);
	let r = t.prop(n, "heading", 3, !0), i = s().t, a = t.derived(() => [...n.history].sort((e, t) => Date.parse(t.started) - Date.parse(e.started))), o = (e) => {
		switch (e) {
			case "finished": return i("outcome.finished");
			case "failed": return i("outcome.failed");
			case "cancelled": return i("outcome.cancelled");
			default: return i("outcome.unknown");
		}
	};
	var c = B(), l = t.child(c), u = (e) => {
		var n = I(), r = t.child(n), o = t.only_child(r, !0), s = t.sibling(r, 2), c = (e) => {
			var n = F(), r = t.only_child(n, !0);
			t.template_effect((e) => t.set_text(r, e), [() => i("history.count", { count: t.get(a).length })]), t.append(e, n);
		};
		t.if(s, (e) => {
			t.get(a).length > 0 && e(c);
		}), t.reset(n), t.template_effect((e) => t.set_text(o, e), [() => i("history.heading")]), t.append(e, n);
	};
	t.if(l, (e) => {
		r() && e(u);
	});
	var d = t.sibling(l, 2), f = (e) => {
		var n = L(), r = t.only_child(n, !0);
		t.template_effect((e) => t.set_text(r, e), [() => i("history.empty")]), t.append(e, n);
	}, p = (e) => {
		var n = z(), r = t.child(n), s = t.child(r), c = t.child(s), l = t.only_child(c, !0), u = t.sibling(c), d = t.only_child(u, !0), f = t.sibling(u), p = t.only_child(f, !0), h = t.sibling(f), _ = t.only_child(h, !0), v = t.sibling(h), y = t.only_child(v, !0);
		t.reset(s), t.reset(r);
		var b = t.sibling(r);
		t.each(b, 21, () => t.get(a), (e) => e.job_id, (e, n) => {
			var r = R(), i = t.child(r), a = t.only_child(i, !0), s = t.sibling(i), c = t.only_child(s, !0), l = t.sibling(s), u = t.only_child(l, !0), d = t.sibling(l), f = t.only_child(d, !0), p = t.sibling(d), h = t.only_child(p, !0);
			t.reset(r), t.template_effect((e, r, i, o) => {
				t.set_text(a, e), t.set_text(c, r), t.set_text(u, i), t.set_text(f, o), t.set_text(h, t.get(n).device_job_id);
			}, [
				() => g(t.get(n).started),
				() => t.get(n).ended ? g(t.get(n).ended) : "—",
				() => m(t.get(n).duration_seconds),
				() => o(t.get(n).outcome)
			]), t.append(e, r);
		}), t.reset(b), t.reset(n), t.template_effect((e, n, r, i, a) => {
			t.set_text(l, e), t.set_text(d, n), t.set_text(p, r), t.set_text(_, i), t.set_text(y, a);
		}, [
			() => i("history.started"),
			() => i("history.ended"),
			() => i("history.duration"),
			() => i("history.outcome"),
			() => i("history.job")
		]), t.append(e, n);
	};
	t.if(d, (e) => {
		t.get(a).length === 0 ? e(f) : e(p, -1);
	}), t.reset(c), t.append(e, c), t.pop();
}
// src/printable.ts
var H = (e, t, n) => {
	switch (t) {
		case "not-permitted": return e("reason.not_permitted");
		case "grant-missing": return e("reason.grant_missing");
		case "not-connected": return e("reason.not_connected");
		case "printer-not-ready": return e("reason.printer_busy", { state: n === "" ? e("reason.no_state") : n });
		case "not-a-print-job": return e("reason.not_a_job");
		default: return "";
	}
}, U = [
	"q",
	"material",
	"modified",
	"last",
	"duration",
	"count",
	"printer_filter",
	"sort",
	"dir",
	"page",
	"printer"
], W = [
	"q",
	"material",
	"modified",
	"last",
	"duration",
	"count",
	"printer_filter",
	"sort",
	"dir",
	"page"
], G = (e = globalThis.location?.hash ?? "") => {
	let t = e.replace(/^#/, ""), n = t.indexOf("?"), r = n < 0 ? t : t.slice(0, n), i = n < 0 ? "" : t.slice(n + 1);
	return {
		screen: r === "/details" ? "details" : "explorer",
		params: new URLSearchParams(i)
	};
}, te = (e) => {
	let t = e.toString();
	return t === "" ? "#/" : `#/?${t}`;
}, ne = (e, t) => `#/details?${new URLSearchParams({
	printer: e,
	path: t
}).toString()}`, re = (e, t) => {
	let n = new URLSearchParams();
	for (let r of t) {
		let t = e.get(r);
		t !== null && t !== "" && n.set(r, t);
	}
	return n;
}, ie = (e) => re(e, U), ae = (e) => re(e, W), oe = t.state(t.proxy(G())), se = () => t.get(oe), ce = (e, n = "push") => {
	e === globalThis.location.hash || (n === "replace" ? globalThis.history.replaceState(null, "", e) : globalThis.history.pushState(null, "", e)), t.set(oe, G(e), !0);
}, le = (e, t = "push") => {
	ce(te(e), t);
}, ue = () => {
	let e = () => {
		t.set(oe, G(), !0);
	};
	return globalThis.addEventListener("hashchange", e), globalThis.addEventListener("popstate", e), () => {
		globalThis.removeEventListener("hashchange", e), globalThis.removeEventListener("popstate", e);
	};
}, de = "prusa-connect-printer-explorer.grid", fe = (e) => {
	try {
		globalThis.sessionStorage?.setItem(de, e);
	} catch {}
}, pe = () => {
	try {
		return globalThis.sessionStorage?.getItem(de) ?? "#/";
	} catch {
		return "#/";
	}
}, me = t.from_html("<p class=\"body svelte-116nuv0\"> </p> <p class=\"body svelte-116nuv0\"> </p>", 1), he = t.from_html("<p class=\"body svelte-116nuv0\"> </p>"), ge = t.from_html("<span class=\"marker svelte-116nuv0\"> </span>"), _e = t.from_html("<tr><th scope=\"row\" class=\"pe-mono svelte-116nuv0\"> </th><td class=\"pe-mono svelte-116nuv0\"> <!></td></tr>"), ve = t.from_html("<details class=\"section svelte-116nuv0\"><summary class=\"svelte-116nuv0\"><span class=\"title svelte-116nuv0\"> </span> <span class=\"keys svelte-116nuv0\"> </span></summary> <table class=\"svelte-116nuv0\"><tbody></tbody></table></details>"), ye = t.from_html("<!> <!> <!>", 1), be = t.from_html("<section class=\"slicer svelte-116nuv0\"><header class=\"head svelte-116nuv0\"><h2 class=\"svelte-116nuv0\"> </h2> <span class=\"count svelte-116nuv0\"> </span></header> <!></section>"), xe = {
	hash: "svelte-116nuv0",
	code: ".slicer.svelte-116nuv0 {margin-top:16px;min-width:0;}.head.svelte-116nuv0 {display:flex;align-items:baseline;justify-content:space-between;gap:16px;padding-bottom:6px;border-bottom:1px solid var(--pe-line);}h2.svelte-116nuv0 {margin:0;font-size:13px;font-weight:600;letter-spacing:0.04em;text-transform:uppercase;color:var(--pe-quiet);}.count.svelte-116nuv0 {font-size:12px;color:var(--pe-quiet);text-align:right;}.body.svelte-116nuv0 {margin:10px 0 0;max-width:78ch;}.section.svelte-116nuv0 {border-bottom:1px solid var(--pe-line);}summary.svelte-116nuv0 {display:flex;align-items:baseline;justify-content:space-between;gap:16px;padding:8px 0;cursor:pointer;}summary.svelte-116nuv0:hover {background:var(--pe-hover);}.title.svelte-116nuv0 {font-weight:600;}.keys.svelte-116nuv0 {font-size:12px;color:var(--pe-quiet);}table.svelte-116nuv0 {width:100%;border-collapse:collapse;margin:0 0 8px;font-size:12px;table-layout:fixed;}th.svelte-116nuv0,\n	td.svelte-116nuv0 {padding:2px 8px 2px 0;border-top:1px solid var(--pe-line);text-align:left;vertical-align:top;overflow-wrap:anywhere;}th.svelte-116nuv0 {width:45%;font-weight:400;color:var(--pe-quiet);}.marker.svelte-116nuv0 {margin-left:8px;color:var(--pe-quiet);font-style:italic;}"
};
function K(e, n) {
	t.push(n, !0), t.append_styles(e, xe);
	let r = s().t, i = [
		"filament",
		"layers",
		"supports",
		"adhesion",
		"surface",
		"speed",
		"temperatures",
		"multi"
	], a = (e) => {
		switch (e) {
			case "filament": return r("slicer.section.filament");
			case "layers": return r("slicer.section.layers");
			case "supports": return r("slicer.section.supports");
			case "adhesion": return r("slicer.section.adhesion");
			case "surface": return r("slicer.section.surface");
			case "speed": return r("slicer.section.speed");
			case "temperatures": return r("slicer.section.temperatures");
			default: return r("slicer.section.multi");
		}
	}, o = t.derived(() => i.map((e) => {
		let t = n.slicer.sections?.[e] ?? {}, r = Object.entries(t).sort(([e], [t]) => e.localeCompare(t));
		return {
			name: e,
			title: a(e),
			rows: r
		};
	}).filter((e) => e.rows.length > 0)), c = t.derived(() => Object.entries(n.slicer.everything_else ?? {}).sort(([e], [t]) => e.localeCompare(t))), l = t.derived(() => {
		switch (n.slicer.state) {
			case "full": return n.slicer.read_at ? r("slicer.count_full", {
				count: n.slicer.keys,
				when: g(n.slicer.read_at)
			}) : r("slicer.count_full_unread", { count: n.slicer.keys });
			case "head": return r("slicer.count_head", { count: n.slicer.keys });
			case "failed": return r("slicer.failed");
			default: return r("slicer.not_read");
		}
	}), u = t.derived(() => r("slicer.cost", {
		size: b(n.file.size_bytes),
		time: T(r, w(n.file.size_bytes))
	})), d = (e) => {
		let t = n.slicer.duplicates?.[e];
		return t && t > 1 ? r("slicer.written_times", { count: x(t) }) : null;
	};
	var f = be(), p = t.child(f), m = t.child(p), h = t.only_child(m, !0), _ = t.sibling(m, 2), v = t.only_child(_, !0);
	t.reset(p);
	var y = t.sibling(p, 2), S = (e) => {
		var n = me(), i = t.first_child(n), a = t.only_child(i, !0), o = t.sibling(i, 2), s = t.only_child(o, !0);
		t.template_effect((e) => {
			t.set_text(a, t.get(u)), t.set_text(s, e);
		}, [() => r("slicer.none_note")]), t.append(e, n);
	}, C = (e) => {
		var n = me(), i = t.first_child(n), a = t.only_child(i, !0), o = t.sibling(i, 2), s = t.only_child(o, !0);
		t.template_effect((e) => {
			t.set_text(a, e), t.set_text(s, t.get(u));
		}, [() => r("slicer.failed_body")]), t.append(e, n);
	}, E = (e) => {
		var i = ye(), a = t.first_child(i), s = (e) => {
			var i = he(), a = t.only_child(i, !0);
			t.template_effect((e) => t.set_text(a, e), [() => r("slicer.head_note", { count: x(n.slicer.keys) })]), t.append(e, i);
		};
		t.if(a, (e) => {
			n.slicer.state === "head" && e(s);
		});
		var l = t.sibling(a, 2);
		t.each(l, 17, () => t.get(o), (e) => e.name, (e, n) => {
			var i = ve(), a = t.child(i), o = t.child(a), s = t.only_child(o, !0), c = t.sibling(o, 2), l = t.only_child(c, !0);
			t.reset(a);
			var u = t.sibling(a, 2), f = t.child(u);
			t.each(f, 21, () => t.get(n).rows, ([e, t]) => e, (e, n) => {
				var r = t.derived(() => t.to_array(t.get(n), 2));
				let i = () => t.get(r)[0], a = () => t.get(r)[1];
				var o = _e(), s = t.child(o), c = t.only_child(s, !0), l = t.sibling(s), u = t.child(l, !0), f = t.sibling(u), p = (e) => {
					var n = ge(), r = t.only_child(n, !0);
					t.template_effect((e) => t.set_text(r, e), [() => d(i())]), t.append(e, n);
				}, m = t.derived(() => d(i()));
				t.if(f, (e) => {
					t.get(m) && e(p);
				}), t.reset(l), t.reset(o), t.template_effect(() => {
					t.set_text(c, i()), t.set_text(u, a());
				}), t.append(e, o);
			}), t.reset(f), t.reset(u), t.reset(i), t.template_effect((e) => {
				t.set_text(s, t.get(n).title), t.set_text(l, e);
			}, [() => r("slicer.keys", { count: t.get(n).rows.length })]), t.append(e, i);
		});
		var u = t.sibling(l, 2), f = (e) => {
			var n = ve(), i = t.child(n), a = t.child(i), o = t.only_child(a, !0), s = t.sibling(a, 2), l = t.only_child(s, !0);
			t.reset(i);
			var u = t.sibling(i, 2), f = t.child(u);
			t.each(f, 21, () => t.get(c), ([e, t]) => e, (e, n) => {
				var r = t.derived(() => t.to_array(t.get(n), 2));
				let i = () => t.get(r)[0], a = () => t.get(r)[1];
				var o = _e(), s = t.child(o), c = t.only_child(s, !0), l = t.sibling(s), u = t.child(l, !0), f = t.sibling(u), p = (e) => {
					var n = ge(), r = t.only_child(n, !0);
					t.template_effect((e) => t.set_text(r, e), [() => d(i())]), t.append(e, n);
				}, m = t.derived(() => d(i()));
				t.if(f, (e) => {
					t.get(m) && e(p);
				}), t.reset(l), t.reset(o), t.template_effect(() => {
					t.set_text(c, i()), t.set_text(u, a());
				}), t.append(e, o);
			}), t.reset(f), t.reset(u), t.reset(n), t.template_effect((e, n) => {
				t.set_text(o, e), t.set_text(l, n);
			}, [() => r("slicer.section.everything"), () => r("slicer.keys", { count: t.get(c).length })]), t.append(e, n);
		};
		t.if(u, (e) => {
			t.get(c).length > 0 && e(f);
		}), t.append(e, i);
	};
	t.if(y, (e) => {
		n.slicer.state === "none" ? e(S) : n.slicer.state === "failed" ? e(C, 1) : e(E, -1);
	}), t.reset(f), t.template_effect((e) => {
		t.set_text(h, e), t.set_text(v, t.get(l));
	}, [() => r("slicer.heading")]), t.append(e, f), t.pop();
}
// src/start-print.svelte
var Se = t.from_html("<p class=\"quiet svelte-ll8om5\"> </p>"), q = t.from_html("<p class=\"svelte-ll8om5\"> </p>"), Ce = t.from_html("<p class=\"result svelte-ll8om5\"> </p>"), we = t.from_html("<p class=\"what svelte-ll8om5\"> </p>"), Te = t.from_html("<p class=\"name svelte-ll8om5\"> </p> <p class=\"on svelte-ll8om5\"> </p> <!>", 1), Ee = t.from_html("<button type=\"button\" class=\"primary svelte-ll8om5\"> </button>"), De = t.from_html("<button type=\"button\" class=\"svelte-ll8om5\"> </button> <button type=\"button\" class=\"primary svelte-ll8om5\"> </button>", 1), Oe = t.from_html("<dialog aria-labelledby=\"start-print-title\" class=\"svelte-ll8om5\"><h2 id=\"start-print-title\" class=\"svelte-ll8om5\"> </h2> <!> <div class=\"buttons svelte-ll8om5\"><!></div></dialog>"), ke = {
	hash: "svelte-ll8om5",
	code: "dialog.svelte-ll8om5 {width:min(460px, calc(100vw - 32px));padding:20px;border:1px solid var(--pe-line);border-radius:8px;background:var(--pe-panel);color:var(--pe-ink);font-family:var(--font-sans, ui-sans-serif, system-ui, sans-serif);font-size:14px;line-height:1.5;}dialog.svelte-ll8om5::backdrop {background:rgb(0 0 0 / 40%);}h2.svelte-ll8om5 {margin:0 0 12px;font-size:16px;}p.svelte-ll8om5 {margin:0 0 6px;}.name.svelte-ll8om5 {font-weight:600;overflow-wrap:anywhere;}.on.svelte-ll8om5 {color:var(--pe-quiet);}.what.svelte-ll8om5,\n	.result.svelte-ll8om5 {margin-top:12px;}.quiet.svelte-ll8om5 {color:var(--pe-quiet);}.buttons.svelte-ll8om5 {display:flex;justify-content:flex-end;gap:8px;margin-top:18px;}button.svelte-ll8om5 {padding:7px 14px;border:1px solid var(--pe-line-strong);border-radius:6px;background:var(--pe-panel);color:var(--pe-ink);font:inherit;cursor:pointer;}button.svelte-ll8om5:disabled {color:var(--pe-off);cursor:not-allowed;}.primary.svelte-ll8om5 {border-color:var(--pe-accent);background:var(--pe-accent);color:var(--pe-accent-ink);font-weight:600;}.primary.svelte-ll8om5:disabled {border-color:var(--pe-line);background:var(--pe-sunken);color:var(--pe-off);}"
};
function Ae(e, n) {
	t.push(n, !0), t.append_styles(e, ke);
	let a = t.prop(n, "stateWord", 3, ""), o = s(), c = u(o), l = o.t, d = t.state(null), p = t.state(null), h = t.state("loading"), g = t.state(null), _ = t.state(!1), v = t.state(""), y = t.state(!1);
	r(() => {
		t.get(d)?.showModal(), b();
	});
	let b = async () => {
		try {
			let e = await c.readFile(n.printer, n.path);
			if (t.set(g, e, !0), !e.printable.allowed || !e.printable.confirmation) {
				t.set(h, "ready");
				return;
			}
			t.set(h, "ready");
		} catch {
			t.set(_, !0), t.set(h, "ready");
		}
		t.get(p)?.focus();
	}, x = () => {
		let e = t.get(y) ? "sent" : "cancelled";
		t.get(d)?.close(), n.onclose(e);
	}, S = () => {
		t.get(h) !== "sending" && x();
	}, C = (e) => {
		e.preventDefault(), t.get(h) !== "sending" && x();
	}, w = (e) => {
		e.target === t.get(d) && S();
	}, T = async () => {
		let e = t.get(g)?.printable.confirmation;
		if (e && t.get(h) === "ready") {
			t.set(h, "sending");
			try {
				let r = await c.startPrint(n.printer, n.path, e.nonce);
				t.set(y, !0), t.set(v, r.printer_state ? l("dialog.sent_state", { state: r.printer_state }) : l("dialog.sent_unread"), !0);
			} catch (e) {
				let n = e instanceof i ? e : null;
				t.set(v, E(f(n?.code), n?.status ?? 0), !0);
			}
			t.set(h, "result");
		}
	}, E = (e, t) => {
		switch (e) {
			case "FILE_GONE": return l("dialog.not_sent_gone");
			case "NOT_PERMITTED": return l("dialog.not_sent_permitted");
			case "GRANT_MISSING": return l("dialog.not_sent_grant");
			case "PRINTER_UNREACHABLE": return l("dialog.not_sent_unreachable");
			case "CONFIRMATION_STALE": return l("dialog.not_sent_stale");
			case "PRINT_REFUSED": return l("dialog.not_sent_refused");
			default: return l(t === 0 ? "dialog.not_sent_offline" : "dialog.not_sent_refused");
		}
	}, D = t.derived(() => t.get(g)?.file.display_name ?? "—"), O = t.derived(() => t.get(g)?.file.printer_name ?? ""), k = t.derived(() => t.get(g)?.file.printer_model ?? ""), A = t.derived(() => t.get(g)?.file.estimated_seconds ?? null), j = t.derived(() => t.get(g)?.printable.allowed === !0 && t.get(g)?.printable.confirmation !== void 0);
	var M = Oe(), N = t.child(M), P = t.only_child(N, !0), F = t.sibling(N, 2), I = (e) => {
		var n = Se(), r = t.only_child(n, !0);
		t.template_effect((e) => t.set_text(r, e), [() => l("dialog.loading")]), t.append(e, n);
	}, L = (e) => {
		var n = q(), r = t.only_child(n, !0);
		t.template_effect((e) => t.set_text(r, e), [() => l("dialog.unreadable")]), t.append(e, n);
	}, R = (e) => {
		var n = Te(), r = t.first_child(n), i = t.only_child(r, !0), o = t.sibling(r, 2), s = t.only_child(o, !0), c = t.sibling(o, 2), u = (e) => {
			var n = Ce(), r = t.only_child(n, !0);
			t.template_effect(() => t.set_text(r, t.get(v))), t.append(e, n);
		}, d = (e) => {
			var n = Ce(), r = t.only_child(n, !0);
			t.template_effect((e) => t.set_text(r, e), [() => l("dialog.refused", { state: a() || l("dialog.no_state") })]), t.append(e, n);
		}, f = (e) => {
			var n = we(), r = t.only_child(n, !0);
			t.template_effect((e) => t.set_text(r, e), [() => l("dialog.estimate", { duration: m(t.get(A)) })]), t.append(e, n);
		}, p = (e) => {
			var n = we(), r = t.only_child(n, !0);
			t.template_effect((e) => t.set_text(r, e), [() => l("dialog.immediate")]), t.append(e, n);
		};
		t.if(c, (e) => {
			t.get(h) === "result" ? e(u) : t.get(j) ? t.get(A) === null ? e(p, -1) : e(f, 2) : e(d, 1);
		}), t.template_effect((e) => {
			t.set_text(i, t.get(D)), t.set_text(s, e);
		}, [() => t.get(k) ? l("dialog.on", {
			printer: t.get(O),
			model: t.get(k)
		}) : l("dialog.on_no_model", { printer: t.get(O) })]), t.append(e, n);
	};
	t.if(F, (e) => {
		t.get(h) === "loading" ? e(I) : t.get(_) ? e(L, 1) : e(R, -1);
	});
	var z = t.sibling(F, 2), B = t.child(z), ee = (e) => {
		var n = Ee(), r = t.only_child(n, !0);
		t.template_effect((e) => t.set_text(r, e), [() => l("dialog.close")]), t.delegated("click", n, x), t.append(e, n);
	}, V = (e) => {
		var n = De(), r = t.first_child(n), i = t.only_child(r, !0);
		t.bind_this(r, (e) => t.set(p, e), () => t.get(p));
		var a = t.sibling(r, 2), o = t.only_child(a, !0);
		t.template_effect((e, n) => {
			r.disabled = t.get(h) === "sending", t.set_text(i, e), a.disabled = t.get(h) === "sending" || t.get(h) === "loading" || t.get(_) || !t.get(j), t.set_text(o, n);
		}, [() => l("dialog.cancel"), () => t.get(h) === "sending" ? l("dialog.sending") : l("dialog.confirm")]), t.delegated("click", r, S), t.delegated("click", a, () => void T()), t.append(e, n);
	};
	t.if(B, (e) => {
		t.get(h) === "result" ? e(ee) : e(V, -1);
	}), t.reset(z), t.reset(M), t.bind_this(M, (e) => t.set(d, e), () => t.get(d)), t.template_effect((e) => t.set_text(P, e), [() => l("dialog.title")]), t.event("cancel", M, C), t.delegated("click", M, w), t.append(e, M), t.pop();
}
t.delegate(["click"]);
// src/thumbnail.svelte
var je = t.from_html("<img alt=\"\" decoding=\"async\" loading=\"lazy\" class=\"svelte-by6cmj\"/>"), Me = t.from_html("<span class=\"glyph svelte-by6cmj\" aria-hidden=\"true\">▭</span>"), Ne = t.from_html("<span class=\"pending\" aria-hidden=\"true\"></span>"), J = t.from_html("<span class=\"word svelte-by6cmj\"> </span>"), Pe = t.from_html("<p class=\"caption svelte-by6cmj\"> </p>"), Y = t.from_html("<div><!></div> <!>", 1), Fe = {
	hash: "svelte-by6cmj",
	code: ".thumb.svelte-by6cmj {display:flex;align-items:center;justify-content:center;overflow:hidden;border:1px solid var(--pe-line);border-radius:6px;background:var(--pe-sunken);color:var(--pe-quiet);}\n\n	/* The three sizes ui §3.6, §3.3 and §4.2 name, and no fourth. */.thumb--icon.svelte-by6cmj {width:48px;height:32px;border-radius:4px;}.thumb--live.svelte-by6cmj {width:240px;min-height:133px;}.thumb--wide.svelte-by6cmj {width:320px;min-height:177px;}img.svelte-by6cmj {display:block;width:100%;height:auto;}.thumb--icon.svelte-by6cmj img:where(.svelte-by6cmj) {width:100%;height:100%;object-fit:contain;}.glyph.svelte-by6cmj {font-size:16px;line-height:1;color:var(--pe-off);}.word.svelte-by6cmj {padding:8px 12px;text-align:center;font-size:12px;}.thumb--wide.svelte-by6cmj .word:where(.svelte-by6cmj) {font-size:13px;}.caption.svelte-by6cmj {margin:6px 0 0;color:var(--pe-quiet);font-size:12px;}"
};
function Ie(e, r) {
	t.push(r, !0), t.append_styles(e, Fe);
	let a = t.prop(r, "variant", 3, "wide"), o = t.prop(r, "hasThumbnail", 3, "unknown"), c = s(), l = u(c), d = c.t, p = t.state("pending"), m = t.state(""), h = 0, g = () => {
		t.get(m) !== "" && (URL.revokeObjectURL(t.get(m)), t.set(m, ""));
	}, _ = async (e) => URL.createObjectURL(await e.blob()), v = async (e, n) => {
		try {
			let r = await l.deviceThumbnail(n.printer, n.path);
			if (e !== h || (t.set(m, await _(r), !0), e !== h)) return;
			t.set(p, "shown");
		} catch (n) {
			if (e !== h) return;
			switch ((n instanceof i ? n : null)?.status) {
				case 404:
					t.set(p, "none");
					break;
				case 401:
				case 403:
					t.set(p, "needs");
					break;
				default: t.set(p, "failed");
			}
		}
	}, y = async (e, n) => {
		if (g(), t.set(p, "pending"), n.hasThumbnail === "absent") t.set(p, "none");
		else try {
			let r = await l.readThumbnail(n.printer, n.path);
			if (e !== h) return;
			let i = await _(r);
			if (e !== h) {
				URL.revokeObjectURL(i);
				return;
			}
			t.set(m, i, !0), t.set(p, "shown");
		} catch (r) {
			if (e !== h) return;
			let a = r instanceof i ? r : null, o = a?.status ?? 0, s = f(a?.code);
			if (o === 404 || s === "NO_THUMBNAIL") {
				t.set(p, "none");
				return;
			}
			if (o === 401 || o === 403) {
				t.set(p, "needs");
				return;
			}
			if (o === 503 || s === "PREVIEW_UNAVAILABLE") {
				await v(e, n);
				return;
			}
			t.set(p, "failed");
		}
	};
	t.user_effect(() => {
		let e = {
			printer: r.printer,
			path: r.path,
			hasThumbnail: o()
		}, t = h += 1;
		y(t, e);
	}), n(g);
	let b = t.derived(() => t.get(p) === "none" ? d("preview.none") : t.get(p) === "needs" ? d("preview.needs_operator") : t.get(p) === "failed" ? d("preview.failed") : ""), x = t.derived(() => t.get(p) === "none" ? d("preview.none_caption") : t.get(p) === "needs" ? d("preview.needs_operator") : t.get(p) === "failed" ? d("preview.failed") : d("preview.caption"));
	var S = Y(), C = t.first_child(S);
	let w;
	var T = t.child(C), E = (e) => {
		var n = je();
		t.template_effect(() => t.set_attribute(n, "src", t.get(m))), t.append(e, n);
	}, D = (e) => {
		var n = Me();
		t.append(e, n);
	}, O = (e) => {
		var n = Ne();
		t.append(e, n);
	}, k = (e) => {
		var n = J(), r = t.only_child(n, !0);
		t.template_effect(() => t.set_text(r, t.get(b))), t.append(e, n);
	};
	t.if(T, (e) => {
		t.get(p) === "shown" ? e(E) : a() === "icon" ? e(D, 1) : t.get(p) === "pending" ? e(O, 2) : e(k, -1);
	}), t.reset(C);
	var A = t.sibling(C, 2), j = (e) => {
		var n = Pe(), r = t.only_child(n, !0);
		t.template_effect(() => t.set_text(r, t.get(x))), t.append(e, n);
	};
	t.if(A, (e) => {
		a() === "wide" && t.get(p) !== "pending" && e(j);
	}), t.template_effect(() => w = t.set_class(C, 1, `thumb thumb--${a() ?? ""}`, "svelte-by6cmj", w, { "thumb--absent": t.get(p) === "none" })), t.append(e, S), t.pop();
}
// src/details.svelte
var X = t.from_html("<div class=\"block svelte-da7ea9\"><p class=\"lead svelte-da7ea9\"> </p> <p> </p></div>"), Le = t.from_html("<div class=\"block svelte-da7ea9\"><p class=\"lead svelte-da7ea9\"> </p> <button type=\"button\" class=\"retry svelte-da7ea9\"> </button></div>"), Re = t.from_html("<p class=\"quiet svelte-da7ea9\"> </p>"), ze = t.from_html("<p class=\"summary svelte-da7ea9\"> </p>"), Be = t.from_html("<p class=\"state svelte-da7ea9\"> </p>"), Ve = t.from_html("<span class=\"why svelte-da7ea9\"> </span>"), He = t.from_html("<section class=\"identity svelte-da7ea9\"><!> <div class=\"about svelte-da7ea9\"><h1 class=\"svelte-da7ea9\"> </h1> <p class=\"folder svelte-da7ea9\"> </p> <!> <!> <div class=\"start svelte-da7ea9\"><button type=\"button\" class=\"primary svelte-da7ea9\"> </button> <!></div></div></section> <!> <!> <!>", 1), Ue = t.from_html("<div class=\"details svelte-da7ea9\"><a class=\"back svelte-da7ea9\"> </a> <!></div> <!>", 1), We = {
	hash: "svelte-da7ea9",
	code: ".details.svelte-da7ea9 {display:flex;flex-direction:column;gap:14px;padding:4px 0 24px;max-width:1180px;}.back.svelte-da7ea9 {align-self:flex-start;color:var(--pe-accent);font-size:13px;text-decoration:none;}.back.svelte-da7ea9:hover {text-decoration:underline;}.identity.svelte-da7ea9 {display:flex;align-items:flex-start;gap:20px;flex-wrap:wrap;padding-bottom:12px;border-bottom:1px solid var(--pe-line);}.about.svelte-da7ea9 {flex:1 1 320px;min-width:0;}h1.svelte-da7ea9 {margin:0 0 4px;font-size:18px;line-height:1.3;overflow-wrap:anywhere;}.folder.svelte-da7ea9 {margin:0 0 6px;color:var(--pe-quiet);font-family:var(--pe-mono);font-size:12px;overflow-wrap:anywhere;}.summary.svelte-da7ea9 {margin:0 0 6px;}.state.svelte-da7ea9 {margin:0 0 12px;color:var(--pe-quiet);font-size:13px;}.start.svelte-da7ea9 {display:flex;align-items:center;gap:10px;flex-wrap:wrap;}.primary.svelte-da7ea9 {padding:6px 14px;border:1px solid var(--pe-accent);border-radius:6px;background:var(--pe-accent);color:var(--pe-accent-ink);font:inherit;font-weight:600;cursor:pointer;}.primary.svelte-da7ea9:disabled {border-color:var(--pe-line);background:var(--pe-sunken);color:var(--pe-off);cursor:not-allowed;}.why.svelte-da7ea9 {color:var(--pe-quiet);font-size:12px;}.block.svelte-da7ea9 {padding:32px 0;}.lead.svelte-da7ea9 {font-size:15px;font-weight:600;}.retry.svelte-da7ea9 {padding:6px 12px;border:1px solid var(--pe-line-strong);border-radius:6px;background:var(--pe-panel);color:var(--pe-ink);font:inherit;cursor:pointer;}.quiet.svelte-da7ea9 {color:var(--pe-quiet);}"
};
function Ge(e, n) {
	t.push(n, !0), t.append_styles(e, We);
	let r = s(), i = u(r), a = r.t, o = t.state(null), c = t.state(null), l = t.state(!1), d = t.state(!1), f = t.state(!1), p = t.state(!0), h = t.state(!1), g = t.state(""), v = t.derived(() => n.params.get("path") ?? ""), y = t.derived(pe), b = async () => {
		t.set(p, !0), t.set(d, !1), t.set(f, !1);
		try {
			if (t.set(g, await x(), !0), t.get(g) === "") {
				t.set(d, !0), t.set(p, !1);
				return;
			}
			let e = await i.readFile(t.get(g), t.get(v));
			t.set(o, e, !0), t.set(p, !1), C();
		} catch (e) {
			t.set(p, !1);
			let n = e?.status ?? 0;
			n === 404 || n === 409 || n === 0 ? t.set(d, !0) : t.set(f, !0);
		}
	}, x = async () => {
		let e = n.params.get("printer") ?? "";
		if (e !== "") return e;
		let t = await i.listPrinters();
		return t.count === 1 ? t.printers[0].id : "";
	}, C = async () => {
		t.set(l, !1);
		try {
			t.set(c, await i.readPrinterState(t.get(g), t.get(v)), !0);
		} catch {
			t.set(c, null), t.set(l, !0);
		}
	};
	t.user_effect(() => {
		`${n.params.get("printer") ?? ""}|${t.get(v)}`.endsWith("|") || b();
	});
	let w = t.derived(() => t.get(l) ? a("details.state_unknown") : t.get(c) !== null && t.get(c).state !== "" ? a("details.state_line", {
		state: t.get(c).state,
		when: _(t.get(c).read_at)
	}) : ""), T = t.derived(() => t.get(o) ? O([
		t.get(o).file.material,
		t.get(o).file.nozzle_mm === null ? null : a("details.nozzle", { value: S(t.get(o).file.nozzle_mm) }),
		t.get(o).file.layer_height_mm === null ? null : a("details.layers", { value: S(t.get(o).file.layer_height_mm) }),
		t.get(o).file.printer_model,
		t.get(o).file.estimated_seconds === null ? null : m(t.get(o).file.estimated_seconds)
	]) : ""), E = t.derived(() => t.get(o) === null ? "" : H(a, t.get(o).printable.reason, t.get(o).file.printer_model ?? "")), D = (e) => {
		t.set(h, !1), e === "sent" && (C(), b());
	};
	var k = Ue(), A = t.first_child(k), j = t.child(A), M = t.only_child(j, !0), N = t.sibling(j, 2), F = (e) => {
		var n = X(), r = t.child(n), i = t.only_child(r, !0), o = t.sibling(r, 2), s = t.only_child(o, !0);
		t.reset(n), t.template_effect((e, n) => {
			t.set_text(i, e), t.set_text(s, n);
		}, [() => a("details.not_found"), () => a("details.not_found_note")]), t.append(e, n);
	}, I = (e) => {
		var n = Le(), r = t.child(n), i = t.only_child(r, !0), o = t.sibling(r, 2), s = t.only_child(o, !0);
		t.reset(n), t.template_effect((e, n) => {
			t.set_text(i, e), t.set_text(s, n);
		}, [() => a("details.unreadable"), () => a("state.error.retry")]), t.delegated("click", o, () => void b()), t.append(e, n);
	}, L = (e) => {
		var n = Re(), r = t.only_child(n, !0);
		t.template_effect((e) => t.set_text(r, e), [() => a("details.loading")]), t.append(e, n);
	}, R = (e) => {
		var n = He(), r = t.first_child(n), i = t.child(r);
		Ie(i, {
			variant: "wide",
			get printer() {
				return t.get(o).file.printer_id;
			},
			get path() {
				return t.get(o).file.path;
			},
			get hasThumbnail() {
				return t.get(o).file.has_thumbnail;
			}
		});
		var s = t.sibling(i, 2), c = t.child(s), l = t.only_child(c, !0), u = t.sibling(c, 2), d = t.only_child(u, !0), f = t.sibling(u, 2), p = (e) => {
			var n = ze(), r = t.only_child(n, !0);
			t.template_effect(() => t.set_text(r, t.get(T))), t.append(e, n);
		};
		t.if(f, (e) => {
			t.get(T) !== "" && e(p);
		});
		var m = t.sibling(f, 2), g = (e) => {
			var n = Be(), r = t.only_child(n, !0);
			t.template_effect(() => t.set_text(r, t.get(w))), t.append(e, n);
		};
		t.if(m, (e) => {
			t.get(w) !== "" && e(g);
		});
		var _ = t.sibling(m, 2), v = t.child(_), y = t.only_child(v, !0), b = t.sibling(v, 2), x = (e) => {
			var n = Ve(), r = t.only_child(n, !0);
			t.template_effect(() => t.set_text(r, t.get(E))), t.append(e, n);
		};
		t.if(b, (e) => {
			!t.get(o).printable.allowed && t.get(E) !== "" && e(x);
		}), t.reset(_), t.reset(s), t.reset(r);
		var S = t.sibling(r, 2);
		P(S, { get file() {
			return t.get(o).file;
		} });
		var C = t.sibling(S, 2);
		K(C, {
			get file() {
				return t.get(o).file;
			},
			get slicer() {
				return t.get(o).slicer;
			}
		}), V(t.sibling(C, 2), { get history() {
			return t.get(o).history;
		} }), t.template_effect((e) => {
			t.set_text(l, t.get(o).file.display_name), t.set_text(d, t.get(o).file.folder), v.disabled = !t.get(o).printable.allowed, t.set_attribute(v, "title", t.get(E)), t.set_text(y, e);
		}, [() => a("row.start_print")]), t.delegated("click", v, () => {
			t.set(h, !0);
		}), t.append(e, n);
	};
	t.if(N, (e) => {
		t.get(d) ? e(F) : t.get(f) ? e(I, 1) : t.get(p) && t.get(o) === null ? e(L, 2) : t.get(o) !== null && e(R, 3);
	}), t.reset(A);
	var z = t.sibling(A, 2), B = (e) => {
		{
			let n = t.derived(() => t.get(c)?.state ?? "");
			Ae(e, {
				get printer() {
					return t.get(o).file.printer_id;
				},
				get path() {
					return t.get(o).file.path;
				},
				get stateWord() {
					return t.get(n);
				},
				onclose: D
			});
		}
	};
	t.if(z, (e) => {
		t.get(h) && t.get(o) !== null && e(B);
	}), t.template_effect((e) => {
		t.set_attribute(j, "href", t.get(y)), t.set_text(M, e);
	}, [() => a("details.back")]), t.append(e, k), t.pop();
}
t.delegate(["click"]);
// src/pager.svelte
var Z = t.from_html("<span class=\"gap svelte-1xm0qze\" aria-hidden=\"true\">…</span>"), Ke = t.from_html("<span class=\"current svelte-1xm0qze\" aria-current=\"page\"> </span>"), qe = t.from_html("<a class=\"page svelte-1xm0qze\"> </a>"), Je = t.from_html("<div class=\"pager svelte-1xm0qze\"><button type=\"button\" class=\"step svelte-1xm0qze\"><span aria-hidden=\"true\">‹</span></button> <!> <button type=\"button\" class=\"step svelte-1xm0qze\"><span aria-hidden=\"true\">›</span></button></div>"), Ye = {
	hash: "svelte-1xm0qze",
	code: ".pager.svelte-1xm0qze {display:flex;align-items:center;justify-content:flex-end;gap:4px;padding:10px 0 2px;}.step.svelte-1xm0qze,\n	.page.svelte-1xm0qze,\n	.current.svelte-1xm0qze {display:inline-flex;align-items:center;justify-content:center;min-width:30px;height:30px;padding:0 6px;border:1px solid var(--pe-line);border-radius:4px;background:var(--pe-panel);color:var(--pe-ink);font:inherit;font-variant-numeric:tabular-nums;}.step.svelte-1xm0qze {cursor:pointer;}.step.svelte-1xm0qze:disabled {color:var(--pe-off);cursor:not-allowed;}.page.svelte-1xm0qze {text-decoration:none;}.page.svelte-1xm0qze:hover {background:var(--pe-hover);}.current.svelte-1xm0qze {border-color:var(--pe-accent);background:var(--pe-accent);color:var(--pe-accent-ink);font-weight:600;}.gap.svelte-1xm0qze {padding:0 2px;color:var(--pe-quiet);}"
};
function Xe(e, n) {
	t.push(n, !0), t.append_styles(e, Ye);
	let r = s().t, i = t.derived(() => {
		if (n.pages <= 1) return [];
		let e = /* @__PURE__ */ new Set([
			1,
			n.pages,
			n.page
		]);
		for (let t = n.page - 2; t <= n.page + 2; t += 1) t >= 1 && t <= n.pages && e.add(t);
		let t = [...e].sort((e, t) => e - t), r = [];
		for (let [e, n] of t.entries()) n - (e === 0 ? n : t[e - 1]) > 1 && r.push("gap"), r.push(n);
		return r;
	});
	var a = t.comment(), o = t.first_child(a), c = (e) => {
		var a = Je(), o = t.child(a), s = t.sibling(o, 2);
		t.each(s, 19, () => t.get(i), (e, t) => String(e) + String(t), (e, i) => {
			var a = t.comment(), o = t.first_child(a), s = (e) => {
				var n = Z();
				t.append(e, n);
			}, c = (e) => {
				var n = Ke(), r = t.only_child(n, !0);
				t.template_effect(() => t.set_text(r, t.get(i))), t.append(e, n);
			}, l = (e) => {
				var a = qe(), o = t.only_child(a, !0);
				t.template_effect((e, n) => {
					t.set_attribute(a, "href", e), t.set_attribute(a, "aria-label", n), t.set_text(o, t.get(i));
				}, [() => n.href(t.get(i)), () => r("pager.page", { page: t.get(i) })]), t.delegated("click", a, (e) => {
					e.preventDefault(), n.onpage(t.get(i));
				}), t.append(e, a);
			};
			t.if(o, (e) => {
				t.get(i) === "gap" ? e(s) : t.get(i) === n.page ? e(c, 1) : e(l, -1);
			}), t.append(e, a);
		});
		var c = t.sibling(s, 2);
		t.reset(a), t.template_effect((e, r) => {
			o.disabled = n.page <= 1, t.set_attribute(o, "aria-label", e), c.disabled = n.page >= n.pages, t.set_attribute(c, "aria-label", r);
		}, [() => r("pager.previous"), () => r("pager.next")]), t.delegated("click", o, () => n.onpage(n.page - 1)), t.delegated("click", c, () => n.onpage(n.page + 1)), t.append(e, a);
	};
	t.if(o, (e) => {
		n.pages > 1 && e(c);
	}), t.append(e, a), t.pop();
}
t.delegate(["click"]);
// src/files-grid.svelte
var Ze = t.from_html("<button type=\"button\" class=\"clear svelte-w5nxb1\">✕</button>"), Qe = t.from_html("<label class=\"svelte-w5nxb1\"><input type=\"checkbox\"/> <span> </span> <span class=\"tally svelte-w5nxb1\"> </span></label>"), $e = t.from_html("<details class=\"menu svelte-w5nxb1\"><summary> <span class=\"caret svelte-w5nxb1\" aria-hidden=\"true\">▾</span></summary> <div class=\"panel svelte-w5nxb1\"><button type=\"button\" class=\"any svelte-w5nxb1\"> </button> <!></div></details>"), et = t.from_html("<span class=\"unmatched svelte-w5nxb1\"> </span>"), tt = t.from_html("<p class=\"pe-note\"> </p>"), nt = t.from_html("<div class=\"block svelte-w5nxb1\"><p class=\"lead svelte-w5nxb1\"> </p> <button type=\"button\" class=\"retry svelte-w5nxb1\"> </button></div>"), rt = t.from_html("<div class=\"block svelte-w5nxb1\"><p class=\"lead svelte-w5nxb1\"> </p></div>"), it = t.from_html("<div class=\"block svelte-w5nxb1\"><p class=\"lead svelte-w5nxb1\"> </p> <p class=\"svelte-w5nxb1\"> </p></div>"), at = t.from_html("<div class=\"block svelte-w5nxb1\"><p class=\"lead svelte-w5nxb1\"> </p> <p class=\"svelte-w5nxb1\"> </p> <div class=\"bar svelte-w5nxb1\" role=\"progressbar\"><span class=\"svelte-w5nxb1\"></span></div></div>"), ot = t.from_html("<p class=\"quiet svelte-w5nxb1\"> </p>"), st = t.from_html("<div class=\"block svelte-w5nxb1\"><p class=\"lead svelte-w5nxb1\"> </p> <p class=\"svelte-w5nxb1\"> </p> <!></div>"), ct = t.from_html("<label class=\"svelte-w5nxb1\"><input type=\"checkbox\"/> <span> </span></label>"), lt = t.from_html("<tr class=\"placeholder svelte-w5nxb1\"><td colspan=\"8\" class=\"svelte-w5nxb1\"></td></tr>"), ut = t.from_html("<span class=\"why svelte-w5nxb1\"> </span>"), dt = t.from_html("<tr><td class=\"icon svelte-w5nxb1\"><!></td><td class=\"filename svelte-w5nxb1\"><span class=\"name svelte-w5nxb1\"> </span> <span class=\"folder svelte-w5nxb1\"> </span></td><td class=\"svelte-w5nxb1\"> </td><td class=\"svelte-w5nxb1\"> </td><td class=\"svelte-w5nxb1\"> </td><td class=\"right svelte-w5nxb1\"> </td><td class=\"right svelte-w5nxb1\"> </td><td class=\"actions svelte-w5nxb1\"><button type=\"button\" class=\"start svelte-w5nxb1\"> </button> <a class=\"details svelte-w5nxb1\"> </a> <!></td></tr>"), ft = t.from_html("<span class=\"pe-visually-hidden\"> </span>"), pt = t.from_html("<div class=\"scroll svelte-w5nxb1\"><table class=\"svelte-w5nxb1\"><colgroup><col class=\"col-icon svelte-w5nxb1\"/><col class=\"col-name\"/><col class=\"col-material svelte-w5nxb1\"/><col class=\"col-modified svelte-w5nxb1\"/><col class=\"col-last svelte-w5nxb1\"/><col class=\"col-duration svelte-w5nxb1\"/><col class=\"col-count svelte-w5nxb1\"/><col class=\"col-actions svelte-w5nxb1\"/></colgroup><thead class=\"svelte-w5nxb1\"><tr class=\"headers\"><th scope=\"col\" class=\"svelte-w5nxb1\"><span class=\"pe-visually-hidden\"> </span></th><th scope=\"col\" class=\"svelte-w5nxb1\"><button type=\"button\" class=\"head svelte-w5nxb1\"> <span class=\"mark svelte-w5nxb1\" aria-hidden=\"true\"> </span></button></th><th scope=\"col\" class=\"svelte-w5nxb1\"><button type=\"button\" class=\"head svelte-w5nxb1\"> <span class=\"mark svelte-w5nxb1\" aria-hidden=\"true\"> </span></button></th><th scope=\"col\" class=\"svelte-w5nxb1\"><button type=\"button\" class=\"head svelte-w5nxb1\"> <span class=\"mark svelte-w5nxb1\" aria-hidden=\"true\"> </span></button></th><th scope=\"col\" class=\"svelte-w5nxb1\"><button type=\"button\" class=\"head svelte-w5nxb1\"> <span class=\"mark svelte-w5nxb1\" aria-hidden=\"true\"> </span></button></th><th scope=\"col\" class=\"svelte-w5nxb1\"><button type=\"button\" class=\"head svelte-w5nxb1\"> <span class=\"mark svelte-w5nxb1\" aria-hidden=\"true\"> </span></button></th><th scope=\"col\" class=\"svelte-w5nxb1\"><button type=\"button\" class=\"head svelte-w5nxb1\"> <span class=\"mark svelte-w5nxb1\" aria-hidden=\"true\"> </span></button></th><th scope=\"col\" class=\"svelte-w5nxb1\"><span class=\"plain svelte-w5nxb1\"> </span></th></tr><tr class=\"filters svelte-w5nxb1\"><td class=\"svelte-w5nxb1\"></td><td class=\"svelte-w5nxb1\"></td><td class=\"svelte-w5nxb1\"><details class=\"menu svelte-w5nxb1\"><summary> <span class=\"caret svelte-w5nxb1\" aria-hidden=\"true\">▾</span></summary> <div class=\"panel svelte-w5nxb1\"><button type=\"button\" class=\"any svelte-w5nxb1\"> </button> <!> <label class=\"svelte-w5nxb1\"><input type=\"checkbox\"/> <span> </span></label></div></details></td><td class=\"svelte-w5nxb1\"><select><option> </option><option> </option><option> </option><option> </option><option> </option></select></td><td class=\"svelte-w5nxb1\"><select><option> </option><option> </option><option> </option><option> </option><option> </option><option> </option></select></td><td class=\"svelte-w5nxb1\"><select><option> </option><option> </option><option> </option><option> </option><option> </option><option> </option></select></td><td class=\"svelte-w5nxb1\"><select><option> </option><option> </option><option> </option><option> </option></select></td><td class=\"svelte-w5nxb1\"></td></tr></thead><tbody class=\"svelte-w5nxb1\"><!></tbody></table></div> <!>", 1), Q = t.from_html("<pre class=\"svelte-w5nxb1\"> </pre> <button type=\"button\" class=\"retry svelte-w5nxb1\"> </button>", 1), mt = t.from_html("<div class=\"grant svelte-w5nxb1\"><p class=\"lead svelte-w5nxb1\"> </p> <p> </p> <!></div>"), ht = t.from_html("<section class=\"grid svelte-w5nxb1\"><div class=\"toprow svelte-w5nxb1\"><div class=\"search svelte-w5nxb1\"><label class=\"pe-visually-hidden\" for=\"file-search\"> </label> <input id=\"file-search\" type=\"search\" class=\"svelte-w5nxb1\"/> <!></div> <!> <p class=\"counts svelte-w5nxb1\" aria-live=\"polite\"> <!></p></div> <!> <!> <!> <!> <!></section> <!>", 1), gt = {
	hash: "svelte-w5nxb1",
	code: ".grid.svelte-w5nxb1 {display:flex;flex-direction:column;min-height:0;min-width:0;}.toprow.svelte-w5nxb1 {display:flex;align-items:center;gap:12px;padding-bottom:10px;}.search.svelte-w5nxb1 {position:relative;display:flex;align-items:center;flex:0 1 420px;min-width:240px;max-width:420px;}.search.svelte-w5nxb1 input:where(.svelte-w5nxb1) {width:100%;height:32px;padding:0 30px 0 10px;border:1px solid var(--pe-line-strong);border-radius:6px;background:var(--pe-panel);color:var(--pe-ink);font:inherit;}.search.svelte-w5nxb1 input:where(.svelte-w5nxb1):disabled {background:var(--pe-sunken);color:var(--pe-off);}.clear.svelte-w5nxb1 {position:absolute;right:4px;width:24px;height:24px;border:0;border-radius:4px;background:none;color:var(--pe-quiet);font-size:13px;cursor:pointer;}.clear.svelte-w5nxb1:hover {background:var(--pe-hover);}.counts.svelte-w5nxb1 {margin:0 0 0 auto;white-space:nowrap;font-variant-numeric:tabular-nums;}.unmatched.svelte-w5nxb1 {display:block;font-size:12px;color:var(--pe-quiet);}.menu.svelte-w5nxb1 {position:relative;}.menu.svelte-w5nxb1 summary:where(.svelte-w5nxb1) {display:inline-flex;align-items:center;gap:4px;white-space:nowrap;height:28px;padding:0 8px;border:1px solid var(--pe-line);border-radius:4px;background:var(--pe-panel);cursor:pointer;list-style:none;font-size:12px;}.menu.svelte-w5nxb1 summary:where(.svelte-w5nxb1)::-webkit-details-marker {display:none;}.menu.svelte-w5nxb1 summary.active:where(.svelte-w5nxb1) {border-color:var(--pe-accent);color:var(--pe-accent);font-weight:600;}.caret.svelte-w5nxb1 {font-size:10px;color:var(--pe-quiet);}.panel.svelte-w5nxb1 {position:absolute;top:calc(100% + 4px);left:0;z-index:20;display:flex;flex-direction:column;gap:2px;min-width:190px;max-height:260px;overflow:auto;padding:8px;border:1px solid var(--pe-line);border-radius:6px;background:var(--pe-panel);box-shadow:0 6px 18px rgb(0 0 0 / 12%);}.panel.svelte-w5nxb1 label:where(.svelte-w5nxb1) {display:flex;align-items:center;gap:6px;padding:3px 4px;border-radius:4px;cursor:pointer;}.panel.svelte-w5nxb1 label:where(.svelte-w5nxb1):hover {background:var(--pe-hover);}.tally.svelte-w5nxb1 {margin-left:auto;color:var(--pe-quiet);font-size:12px;}.any.svelte-w5nxb1 {padding:3px 4px;border:0;background:none;color:var(--pe-ink);font:inherit;text-align:left;cursor:pointer;}.any.svelte-w5nxb1:hover {background:var(--pe-hover);}.scroll.svelte-w5nxb1 {overflow-x:auto;min-width:0;}table.svelte-w5nxb1 {width:100%;\n		/* The eight columns' fixed widths plus the filename's 260 px minimum: below this the\n		   grid scrolls sideways, and above it the filename takes the remainder (ui §3.6). */min-width:1074px;border-collapse:collapse;table-layout:fixed;font-size:13px;}.col-icon.svelte-w5nxb1 {width:64px;}.col-material.svelte-w5nxb1 {width:110px;}.col-modified.svelte-w5nxb1 {width:120px;}.col-last.svelte-w5nxb1 {width:140px;}.col-duration.svelte-w5nxb1 {width:110px;}.col-count.svelte-w5nxb1 {width:80px;}.col-actions.svelte-w5nxb1 {width:190px;}thead.svelte-w5nxb1 th:where(.svelte-w5nxb1) {padding:0;border-bottom:1px solid var(--pe-line);text-align:left;font-weight:600;vertical-align:bottom;}.head.svelte-w5nxb1 {display:inline-flex;align-items:center;gap:4px;width:100%;padding:6px 4px;border:0;background:none;color:inherit;font:inherit;font-weight:600;text-align:left;cursor:pointer;}.head.svelte-w5nxb1:hover {background:var(--pe-hover);}.mark.svelte-w5nxb1 {color:var(--pe-quiet);font-size:11px;}.plain.svelte-w5nxb1 {display:block;padding:6px 4px;}.filters.svelte-w5nxb1 td:where(.svelte-w5nxb1) {padding:4px;border-bottom:1px solid var(--pe-line);}.filters.svelte-w5nxb1 select:where(.svelte-w5nxb1) {width:100%;height:28px;padding:0 4px;border:1px solid var(--pe-line);border-radius:4px;background:var(--pe-panel);color:var(--pe-ink);font:inherit;font-size:12px;}.filters.svelte-w5nxb1 select.active:where(.svelte-w5nxb1) {border-color:var(--pe-accent);color:var(--pe-accent);font-weight:600;}tbody.svelte-w5nxb1 td:where(.svelte-w5nxb1) {\n		/* Fixed at 56 px, and a cell never wraps, so the paging band does not move as rows\n		   change (ui §3.6). */height:56px;padding:4px;border-bottom:1px solid var(--pe-line);vertical-align:middle;overflow:hidden;white-space:nowrap;}tr.printing.svelte-w5nxb1 td:where(.svelte-w5nxb1) {background:var(--pe-sunken);}.icon.svelte-w5nxb1 {text-align:center;}.filename.svelte-w5nxb1 {min-width:260px;}.name.svelte-w5nxb1,\n	.folder.svelte-w5nxb1 {display:block;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;}.name.svelte-w5nxb1 {font-weight:500;}.folder.svelte-w5nxb1 {color:var(--pe-quiet);font-size:12px;}.right.svelte-w5nxb1 {text-align:right;font-variant-numeric:tabular-nums;}.actions.svelte-w5nxb1 {text-align:right;white-space:normal;}.start.svelte-w5nxb1 {padding:4px 8px;border:1px solid var(--pe-accent);border-radius:4px;background:var(--pe-accent);color:var(--pe-accent-ink);font:inherit;font-size:12px;font-weight:600;cursor:pointer;}.start.svelte-w5nxb1:disabled {border-color:var(--pe-line);background:var(--pe-sunken);color:var(--pe-off);cursor:not-allowed;}.details.svelte-w5nxb1 {margin-left:8px;color:var(--pe-accent);font-size:12px;}.why.svelte-w5nxb1 {display:block;margin-top:2px;color:var(--pe-quiet);font-size:11px;line-height:1.3;}.placeholder.svelte-w5nxb1 td:where(.svelte-w5nxb1) {background:var(--pe-sunken);opacity:0.5;}.block.svelte-w5nxb1 {padding:40px 8px;text-align:center;color:var(--pe-ink);}.block.svelte-w5nxb1 p:where(.svelte-w5nxb1) {margin:0 0 8px;}.lead.svelte-w5nxb1 {font-size:15px;font-weight:600;}.bar.svelte-w5nxb1 {width:min(320px, 60%);height:6px;margin:16px auto 0;border-radius:3px;background:var(--pe-sunken);overflow:hidden;}.bar.svelte-w5nxb1 span:where(.svelte-w5nxb1) {display:block;width:40%;height:100%;background:var(--pe-accent);\n		animation: svelte-w5nxb1-slide 1.4s ease-in-out infinite;}\n\n	@keyframes svelte-w5nxb1-slide {\n		from {\n			transform: translateX(-100%);\n		}\n\n		to {\n			transform: translateX(250%);\n		}\n	}.retry.svelte-w5nxb1 {padding:6px 12px;border:1px solid var(--pe-line-strong);border-radius:6px;background:var(--pe-panel);color:var(--pe-ink);font:inherit;cursor:pointer;}.grant.svelte-w5nxb1 {margin-top:12px;padding:12px;border:1px solid var(--pe-line);border-radius:6px;background:var(--pe-sunken);}.grant.svelte-w5nxb1 pre:where(.svelte-w5nxb1) {margin:8px 0;padding:8px;overflow-x:auto;border:1px solid var(--pe-line);border-radius:4px;background:var(--pe-panel);font-family:var(--pe-mono);font-size:12px;}.quiet.svelte-w5nxb1 {color:var(--pe-quiet);}"
};
function _t(e, n) {
	t.push(n, !0), t.append_styles(e, gt);
	let i = s(), a = u(i), o = i.t, c = t.state(null), l = t.state(!0), d = t.state(!1), f = !0, p = 0, _ = t.state(null), v = t.state(null), b = t.state(""), S;
	t.user_effect(() => {
		let e = n.params.get("q") ?? "";
		S === void 0 && e !== t.get(b) && t.set(b, e, !0);
	});
	let C = t.derived(() => ae(n.params).toString()), w = t.derived(() => [
		"material",
		"modified",
		"last",
		"duration",
		"count"
	].some((e) => (n.params.get(e) ?? "") !== "")), T = t.derived(() => (n.params.get("q") ?? "") !== ""), E = t.derived(() => (n.params.get("material") ?? "").split(",").map((e) => e.trim()).filter((e) => e !== "")), O = t.derived(() => (n.params.get("printer_filter") ?? "").split(",").map((e) => e.trim()).filter((e) => e !== "" && e !== "all")), k = t.derived(() => n.params.get("sort") ?? "filename"), A = t.derived(() => n.params.get("dir") === "desc" ? "desc" : "asc");
	t.derived(() => Number.parseInt(n.params.get("page") ?? "1", 10) || 1);
	let j = t.derived(() => n.printers.filter((e) => e.enabled).length), M = (e, t = "push") => {
		let r = ie(n.params);
		for (let [t, n] of Object.entries(e)) n === null || n === "" ? r.delete(t) : r.set(t, n);
		"page" in e || r.delete("page"), le(r, t);
	}, N = async (e) => {
		let n = p += 1;
		f && t.set(l, !0);
		try {
			let r = await a.listFiles(Object.fromEntries(new URLSearchParams(e)));
			if (n !== p) return;
			t.set(c, r, !0), t.set(d, !1);
		} catch {
			if (n !== p) return;
			t.set(c, null), t.set(d, !0);
		}
		t.set(l, !1), f = !1;
	};
	t.user_effect(() => {
		let e = t.get(C);
		N(e);
	}), r(() => (t.get(T) || t.get(v)?.focus(), () => clearTimeout(S)));
	let P = (e) => {
		M({ q: e.trim() === "" ? null : e }, "replace");
	}, F = (e) => {
		t.set(b, e.currentTarget instanceof HTMLInputElement ? e.currentTarget.value : t.get(b), !0), clearTimeout(S), S = setTimeout(() => {
			S = void 0, P(t.get(b));
		}, 250);
	}, I = (e) => {
		e.key === "Enter" ? (e.preventDefault(), clearTimeout(S), S = void 0, P(t.get(b))) : e.key === "Escape" && (e.preventDefault(), clearTimeout(S), S = void 0, t.set(b, ""), M({ q: null }));
	}, L = () => {
		clearTimeout(S), S = void 0, t.set(b, ""), M({ q: null }), t.get(v)?.focus();
	}, R = t.derived(() => {
		if (t.get(d)) return "error";
		if (n.printers.length === 0) return "no-printers";
		if (t.get(j) === 0) return "no-enabled";
		if (t.get(c) === null) return "grid";
		let e = t.get(c).index;
		return e.building && e.files === 0 ? "building" : !e.building && e.files === 0 ? e.connection === "not answering" ? "read-failed" : "empty" : t.get(c).matched === 0 ? "no-match" : "grid";
	}), z = t.derived(() => n.printers.reduce((e, t) => e + t.index.folders, 0)), B = t.derived(() => n.printers.filter((e) => !e.grant.held)), ee = t.derived(() => {
		if (n.printers.length === 0) return o("count.none_visible");
		if (t.get(j) === 0) return o("count.none_enabled");
		if (t.get(d)) return o("count.unknown");
		let e = t.get(c);
		if (e === null) return "…";
		let r = e.index, i = e.printers.length > 1;
		if (r.building) return o("count.building", { files: r.files });
		if (t.get(B).length > 0) return o("count.grant_missing", { files: r.files });
		let a = r.completed_at ? y(o, r.completed_at) : null;
		return r.storage === "absent" && a !== null ? o("count.stick_out", {
			files: r.files,
			when: a
		}) : r.connection === "not answering" && a !== null ? o("count.not_answering", {
			files: r.files,
			when: a
		}) : r.files === 0 && r.connection === "not answering" ? o("count.first_failed") : t.get(T) || t.get(w) || t.get(O).length > 0 ? i ? o("count.matched_fleet", {
			matched: e.matched,
			files: r.files,
			printers: e.printers.length
		}) : o("count.matched", {
			matched: e.matched,
			files: r.files
		}) : a === null ? i ? o("count.files_fleet", {
			files: r.files,
			printers: e.printers.length
		}) : o("count.files", { files: r.files }) : i ? o("count.read_fleet", {
			files: r.files,
			printers: e.printers.length,
			when: a
		}) : o("count.read", {
			files: r.files,
			when: a
		});
	}), V = t.derived(() => t.get(c) !== null && t.get(c).index.unmatched_history > 0 ? o("count.unmatched", { count: t.get(c).index.unmatched_history }) : ""), U = (e) => {
		let n = e === t.get(k) && t.get(A) === "asc" ? "desc" : "asc";
		M(e === "filename" && n === "asc" ? {
			sort: null,
			dir: null
		} : {
			sort: e,
			dir: n
		});
	}, W = (e) => e === t.get(k) ? t.get(A) === "asc" ? "ascending" : "descending" : "none", G = (e) => e === t.get(k) ? t.get(A) === "asc" ? "▲" : "▼" : "↕", te = (e, n) => {
		let r = n ? [.../* @__PURE__ */ new Set([...t.get(E), e])] : t.get(E).filter((t) => t !== e);
		M({ material: r.length > 0 ? r.join(",") : null });
	}, re = (e) => t.get(O).length === 0 || t.get(O).includes(e), oe = (e, n) => {
		let r = (t.get(c)?.printers ?? []).map((e) => e.id), i = t.get(O).length === 0 ? r : t.get(O), a = n ? [.../* @__PURE__ */ new Set([...i, e])] : i.filter((t) => t !== e);
		a.length === 0 || a.length >= r.length ? M({ printer_filter: null }) : M({ printer_filter: a.join(",") });
	}, se = t.derived(() => t.get(E).length === 0 ? o("filter.any") : t.get(E).length === 1 ? t.get(E)[0] === "none" ? o("filter.material.none") : t.get(E)[0] : o("filter.material.chosen", { count: t.get(E).length })), ce = t.derived(() => t.get(O).length === 0 ? o("filter.printers.all") : o("filter.printers.chosen", { count: t.get(O).length })), ue = (e) => H(o, e.printable.reason, de(e.printer_id)), de = (e) => n.printers.find((t) => t.id === e)?.state ?? "", pe = (e) => n.printers.length > 1 ? o("row.folder_with_printer", {
		printer: e.printer_name,
		folder: e.folder
	}) : e.folder, me = (e) => {
		t.set(_, {
			printer: e.printer_id,
			path: e.path,
			state: de(e.printer_id)
		}, !0);
	}, he = (e) => {
		let r = e === "sent" ? t.get(_)?.printer : void 0;
		t.set(_, null), r && n.onstarted(r);
	}, ge = (e) => {
		let t = ie(n.params);
		return e <= 1 ? t.delete("page") : t.set("page", String(e)), `#/?${t.toString()}`;
	}, _e = () => {
		le(new URLSearchParams(), "push"), t.set(b, "");
	};
	var ve = ht(), ye = t.first_child(ve), be = t.child(ye), xe = t.child(be), K = t.child(xe), Se = t.only_child(K, !0), q = t.sibling(K, 2);
	t.remove_input_defaults(q), t.bind_this(q, (e) => t.set(v, e), () => t.get(v));
	var Ce = t.sibling(q, 2), we = (e) => {
		var n = Ze();
		t.template_effect((e) => t.set_attribute(n, "aria-label", e), [() => o("search.clear")]), t.delegated("click", n, L), t.append(e, n);
	};
	t.if(Ce, (e) => {
		t.get(b) !== "" && e(we);
	}), t.reset(xe);
	var Te = t.sibling(xe, 2), Ee = (e) => {
		var n = $e(), r = t.child(n);
		let i;
		var a = t.child(r, !0);
		t.next(), t.reset(r);
		var s = t.sibling(r, 2), l = t.child(s), u = t.only_child(l, !0), d = t.sibling(l, 2);
		t.each(d, 17, () => t.get(c)?.printers ?? [], (e) => e.id, (e, n) => {
			var r = Qe(), i = t.child(r);
			t.remove_input_defaults(i);
			var a = t.sibling(i, 2), s = t.only_child(a, !0), c = t.sibling(a, 2), l = t.only_child(c, !0);
			t.reset(r), t.template_effect((e, r) => {
				t.set_checked(i, e), t.set_text(s, t.get(n).name), t.set_text(l, r);
			}, [() => re(t.get(n).id), () => o("filter.printers.files", { count: t.get(n).files })]), t.delegated("change", i, (e) => oe(t.get(n).id, e.currentTarget.checked)), t.append(e, r);
		}), t.reset(s), t.reset(n), t.template_effect((e, n) => {
			t.set_attribute(r, "aria-label", e), i = t.set_class(r, 1, "svelte-w5nxb1", null, i, { active: t.get(O).length > 0 }), t.set_text(a, t.get(ce)), t.set_text(u, n);
		}, [() => o("filter.printers.label"), () => o("filter.printers.all")]), t.delegated("click", l, () => M({ printer_filter: null })), t.append(e, n);
	};
	t.if(Te, (e) => {
		n.printers.length > 1 && e(Ee);
	});
	var De = t.sibling(Te, 2), Oe = t.child(De), ke = t.sibling(Oe), je = (e) => {
		var n = et(), r = t.only_child(n, !0);
		t.template_effect(() => t.set_text(r, t.get(V))), t.append(e, n);
	};
	t.if(ke, (e) => {
		t.get(V) !== "" && e(je);
	}), t.reset(De), t.reset(be);
	var Me = t.sibling(be, 2), Ne = (e) => {
		var n = tt(), r = t.only_child(n, !0);
		t.template_effect((e) => t.set_text(r, e), [() => o("state.building.note")]), t.append(e, n);
	};
	t.if(Me, (e) => {
		t.get(R) === "grid" && t.get(c) !== null && t.get(c).index.building && e(Ne);
	});
	var J = t.sibling(Me, 2), Pe = (e) => {
		var n = tt(), r = t.only_child(n, !0);
		t.template_effect((e) => t.set_text(r, e), [() => o("state.stick_out.note")]), t.append(e, n);
	};
	t.if(J, (e) => {
		t.get(R) === "grid" && t.get(c) !== null && t.get(c).index.storage === "absent" && e(Pe);
	});
	var Y = t.sibling(J, 2), Fe = (e) => {
		var n = tt(), r = t.only_child(n, !0);
		t.template_effect((e) => t.set_text(r, e), [() => o("state.not_answering.note")]), t.append(e, n);
	};
	t.if(Y, (e) => {
		t.get(R) === "grid" && t.get(c) !== null && t.get(c).index.storage !== "absent" && t.get(c).index.connection === "not answering" && e(Fe);
	});
	var X = t.sibling(Y, 2), Le = (e) => {
		var n = nt(), r = t.child(n), i = t.only_child(r, !0), a = t.sibling(r, 2), s = t.only_child(a, !0);
		t.reset(n), t.template_effect((e, n) => {
			t.set_text(i, e), t.set_text(s, n);
		}, [() => o("state.error.title"), () => o("state.error.retry")]), t.delegated("click", a, () => void N(t.get(C))), t.append(e, n);
	}, Re = (e) => {
		var n = rt(), r = t.child(n), i = t.only_child(r, !0);
		t.reset(n), t.template_effect((e) => t.set_text(i, e), [() => o("state.none_visible")]), t.append(e, n);
	}, ze = (e) => {
		var n = it(), r = t.child(n), i = t.only_child(r, !0), a = t.sibling(r, 2), s = t.only_child(a, !0);
		t.reset(n), t.template_effect((e, n) => {
			t.set_text(i, e), t.set_text(s, n);
		}, [() => o("state.none_enabled.title"), () => o("state.none_enabled.note")]), t.append(e, n);
	}, Be = (e) => {
		var n = at(), r = t.child(n), i = t.only_child(r, !0), a = t.sibling(r, 2), s = t.only_child(a, !0), l = t.sibling(a, 2);
		t.reset(n), t.template_effect((e, n, r, a) => {
			t.set_text(i, e), t.set_text(s, n), t.set_attribute(l, "aria-label", r), t.set_attribute(l, "aria-valuetext", a);
		}, [
			() => o("state.building.title"),
			() => o("state.building.count", {
				files: x(t.get(c)?.index.files ?? 0),
				folders: x(t.get(z))
			}),
			() => o("state.building.title"),
			() => o("state.building.bar")
		]), t.append(e, n);
	}, Ve = (e) => {
		var n = it(), r = t.child(n), i = t.only_child(r, !0), a = t.sibling(r, 2), s = t.only_child(a, !0);
		t.reset(n), t.template_effect((e, n) => {
			t.set_text(i, e), t.set_text(s, n);
		}, [() => o("state.empty.title"), () => o("state.empty.note")]), t.append(e, n);
	}, He = (e) => {
		var n = st(), r = t.child(n), i = t.only_child(r, !0), a = t.sibling(r, 2), s = t.only_child(a, !0), l = t.sibling(a, 2), u = (e) => {
			var n = ot(), r = t.only_child(n, !0);
			t.template_effect((e) => t.set_text(r, e), [() => o("state.failed.last_attempt", { when: y(o, t.get(c).index.completed_at) })]), t.append(e, n);
		};
		t.if(l, (e) => {
			t.get(c)?.index.completed_at && e(u);
		}), t.reset(n), t.template_effect((e, n) => {
			t.set_text(i, e), t.set_text(s, n);
		}, [() => o("state.failed.title"), () => o("state.failed.note")]), t.append(e, n);
	}, Ue = (e) => {
		var r = nt(), i = t.child(r), a = t.only_child(i, !0), s = t.sibling(i, 2), c = t.only_child(s, !0);
		t.reset(r), t.template_effect((e, n) => {
			t.set_text(a, e), t.set_text(c, n);
		}, [() => t.get(T) ? o("state.no_match.query", { query: n.params.get("q") ?? "" }) : o("state.no_match.filters"), () => o("state.no_match.clear")]), t.delegated("click", s, _e), t.append(e, r);
	}, We = (e) => {
		var r = pt(), i = t.first_child(r), a = t.child(i), s = t.sibling(t.child(a)), u = t.child(s), d = t.child(u), f = t.child(d), p = t.only_child(f, !0);
		t.reset(d);
		var _ = t.sibling(d), v = t.child(_), b = t.child(v, !0), x = t.sibling(b), S = t.only_child(x, !0);
		t.reset(v), t.reset(_);
		var C = t.sibling(_), w = t.child(C), T = t.child(w, !0), O = t.sibling(T), k = t.only_child(O, !0);
		t.reset(w), t.reset(C);
		var A = t.sibling(C), j = t.child(A), N = t.child(j, !0), P = t.sibling(N), F = t.only_child(P, !0);
		t.reset(j), t.reset(A);
		var I = t.sibling(A), L = t.child(I), z = t.child(L, !0), B = t.sibling(z), ee = t.only_child(B, !0);
		t.reset(L), t.reset(I);
		var V = t.sibling(I), H = t.child(V), re = t.child(H, !0), ae = t.sibling(re), oe = t.only_child(ae, !0);
		t.reset(H), t.reset(V);
		var ce = t.sibling(V), le = t.child(ce), de = t.child(le, !0), he = t.sibling(de), _e = t.only_child(he, !0);
		t.reset(le), t.reset(ce);
		var ve = t.sibling(ce), ye = t.child(ve), be = t.only_child(ye, !0);
		t.reset(ve), t.reset(u);
		var xe = t.sibling(u), K = t.sibling(t.child(xe), 2), Se = t.child(K), q = t.child(Se);
		let Ce;
		var we = t.child(q, !0);
		t.next(), t.reset(q);
		var Te = t.sibling(q, 2), Ee = t.child(Te), De = t.only_child(Ee, !0), Oe = t.sibling(Ee, 2);
		t.each(Oe, 16, () => t.get(c)?.materials ?? [], (e) => e, (e, n) => {
			var r = ct(), i = t.child(r);
			t.remove_input_defaults(i);
			var a = t.sibling(i, 2), o = t.only_child(a, !0);
			t.reset(r), t.template_effect((e) => {
				t.set_checked(i, e), t.set_text(o, n);
			}, [() => t.get(E).includes(n)]), t.delegated("change", i, (e) => te(n, e.currentTarget.checked)), t.append(e, r);
		});
		var ke = t.sibling(Oe, 2), Ae = t.child(ke);
		t.remove_input_defaults(Ae);
		var je = t.sibling(Ae, 2), Me = t.only_child(je, !0);
		t.reset(ke), t.reset(Te), t.reset(Se), t.reset(K);
		var Ne = t.sibling(K), J = t.child(Ne);
		let Pe;
		var Y = t.child(J), Fe = t.only_child(Y, !0);
		Y.value = Y.__value = "";
		var X = t.sibling(Y), Le = t.only_child(X, !0);
		X.value = X.__value = "7d";
		var Re = t.sibling(X), ze = t.only_child(Re, !0);
		Re.value = Re.__value = "30d";
		var Be = t.sibling(Re), Ve = t.only_child(Be, !0);
		Be.value = Be.__value = "12m";
		var He = t.sibling(Be), Ue = t.only_child(He, !0);
		He.value = He.__value = "older", t.reset(J);
		var We;
		t.init_select(J), t.reset(Ne);
		var Ge = t.sibling(Ne), Z = t.child(Ge);
		let Ke;
		var qe = t.child(Z), Je = t.only_child(qe, !0);
		qe.value = qe.__value = "";
		var Ye = t.sibling(qe), Ze = t.only_child(Ye, !0);
		Ye.value = Ye.__value = "never";
		var Qe = t.sibling(Ye), $e = t.only_child(Qe, !0);
		Qe.value = Qe.__value = "printed";
		var et = t.sibling(Qe), tt = t.only_child(et, !0);
		et.value = et.__value = "7d";
		var nt = t.sibling(et), rt = t.only_child(nt, !0);
		nt.value = nt.__value = "30d";
		var it = t.sibling(nt), at = t.only_child(it, !0);
		it.value = it.__value = "12m", t.reset(Z);
		var ot;
		t.init_select(Z), t.reset(Ge);
		var st = t.sibling(Ge), Q = t.child(st);
		let mt;
		var ht = t.child(Q), gt = t.only_child(ht, !0);
		ht.value = ht.__value = "";
		var _t = t.sibling(ht), vt = t.only_child(_t, !0);
		_t.value = _t.__value = "none";
		var yt = t.sibling(_t), bt = t.only_child(yt, !0);
		yt.value = yt.__value = "lt30";
		var xt = t.sibling(yt), St = t.only_child(xt, !0);
		xt.value = xt.__value = "30to120";
		var Ct = t.sibling(xt), wt = t.only_child(Ct, !0);
		Ct.value = Ct.__value = "120to360";
		var Tt = t.sibling(Ct), Et = t.only_child(Tt, !0);
		Tt.value = Tt.__value = "gt360", t.reset(Q);
		var Dt;
		t.init_select(Q), t.reset(st);
		var Ot = t.sibling(st), $ = t.child(Ot);
		let kt;
		var At = t.child($), jt = t.only_child(At, !0);
		At.value = At.__value = "";
		var Mt = t.sibling(At), Nt = t.only_child(Mt, !0);
		Mt.value = Mt.__value = "never";
		var Pt = t.sibling(Mt), Ft = t.only_child(Pt, !0);
		Pt.value = Pt.__value = "once";
		var It = t.sibling(Pt), Lt = t.only_child(It, !0);
		It.value = It.__value = "2plus", t.reset($);
		var Rt;
		t.init_select($), t.reset(Ot), t.next(), t.reset(xe), t.reset(s);
		var zt = t.sibling(s), Bt = t.child(zt), Vt = (e) => {
			var n = t.comment(), r = t.first_child(n);
			t.each(r, 16, () => Array.from({ length: 25 }, (e, t) => t), (e) => e, (e, n) => {
				var r = lt();
				t.append(e, r);
			}), t.append(e, n);
		}, Ht = (e) => {
			var r = t.comment(), i = t.first_child(r);
			t.each(i, 17, () => t.get(c).files, (e) => e.printer_id + "|" + e.path, (e, r) => {
				var i = dt();
				let a;
				var s = t.child(i);
				Ie(t.child(s), {
					variant: "icon",
					get printer() {
						return t.get(r).printer_id;
					},
					get path() {
						return t.get(r).path;
					}
				}), t.reset(s);
				var c = t.sibling(s), l = t.child(c), u = t.only_child(l, !0), d = t.sibling(l, 2), f = t.only_child(d, !0);
				t.reset(c);
				var p = t.sibling(c), _ = t.only_child(p, !0), v = t.sibling(p), b = t.only_child(v, !0), x = t.sibling(v), S = t.only_child(x, !0), C = t.sibling(x), w = t.only_child(C, !0), T = t.sibling(C), E = t.only_child(T, !0), O = t.sibling(T), k = t.child(O), A = t.only_child(k, !0), j = t.sibling(k, 2), M = t.only_child(j, !0), N = t.sibling(j, 2), P = (e) => {
					var n = ut(), i = t.only_child(n, !0);
					t.template_effect((e) => t.set_text(i, e), [() => ue(t.get(r))]), t.append(e, n);
				}, F = t.derived(() => !t.get(r).printable.allowed && ue(t.get(r)) !== "");
				t.if(N, (e) => {
					t.get(F) && e(P);
				}), t.reset(O), t.reset(i), t.template_effect((e, n, o, s, c, p, m, h, g, y, C, T) => {
					a = t.set_class(i, 1, "svelte-w5nxb1", null, a, { printing: t.get(r).printing_now }), t.set_attribute(l, "title", t.get(r).display_name), t.set_text(u, e), t.set_attribute(d, "title", n), t.set_text(f, o), t.set_text(_, t.get(r).material ?? "—"), t.set_attribute(v, "title", s), t.set_text(b, c), t.set_attribute(x, "title", p), t.set_text(S, m), t.set_text(w, h), t.set_text(E, t.get(r).times_printed), k.disabled = !t.get(r).printable.allowed, t.set_attribute(k, "title", g), t.set_text(A, y), t.set_attribute(j, "href", C), t.set_text(M, T);
				}, [
					() => D(t.get(r).display_name),
					() => pe(t.get(r)),
					() => D(pe(t.get(r))),
					() => g(t.get(r).modified),
					() => h(t.get(r).modified),
					() => t.get(r).last_printed_at ? g(t.get(r).last_printed_at) : "",
					() => t.get(r).last_printed_at ? y(o, t.get(r).last_printed_at) : o("row.never"),
					() => t.get(r).duration_seconds === null ? "—" : `${m(t.get(r).duration_seconds)}${t.get(r).duration_source === "printed" ? ` ${o("row.printed")}` : ""}`,
					() => ue(t.get(r)),
					() => o("row.start_print"),
					() => ne(t.get(r).printer_id, t.get(r).path),
					() => o("row.view_details")
				]), t.delegated("click", k, () => me(t.get(r))), t.delegated("click", j, () => fe(`#/?${ie(n.params).toString()}`)), t.append(e, i);
			}), t.append(e, r);
		};
		t.if(Bt, (e) => {
			t.get(c) === null ? e(Vt) : e(Ht, -1);
		}), t.reset(zt), t.reset(a), t.reset(i);
		var Ut = t.sibling(i, 2), Wt = (e) => {
			Xe(e, {
				get page() {
					return t.get(c).page;
				},
				get pages() {
					return t.get(c).pages;
				},
				href: ge,
				onpage: (e) => M({ page: e <= 1 ? null : String(e) })
			});
		}, Gt = (e) => {
			var n = ft(), r = t.only_child(n, !0);
			t.template_effect((e) => t.set_text(r, e), [() => o("state.loading")]), t.append(e, n);
		};
		t.if(Ut, (e) => {
			t.get(R) === "grid" && t.get(c) !== null ? e(Wt) : t.get(l) && e(Gt, 1);
		}), t.template_effect((e, n, r, i, a, o, s, c, l, u, d, f, m, h, g, v, y, x, w, D, O, j, M, P, L, R, B, H, U, W, G, te, ne, ie, ae, le, ue, fe, pe, me, he, ge, ve, ye, xe, K, Se, Te, Ee, Oe, ke, je, Ne, Y, Ie, X, Re) => {
			t.set_text(p, e), t.set_attribute(_, "aria-sort", n), t.set_text(b, r), t.set_text(S, i), t.set_attribute(C, "aria-sort", a), t.set_text(T, o), t.set_text(k, s), t.set_attribute(A, "aria-sort", c), t.set_text(N, l), t.set_text(F, u), t.set_attribute(I, "aria-sort", d), t.set_text(z, f), t.set_text(ee, m), t.set_attribute(V, "aria-sort", h), t.set_text(re, g), t.set_text(oe, v), t.set_attribute(ce, "aria-sort", y), t.set_text(de, x), t.set_text(_e, w), t.set_text(be, D), t.set_attribute(q, "aria-label", O), Ce = t.set_class(q, 1, "svelte-w5nxb1", null, Ce, { active: t.get(E).length > 0 }), t.set_text(we, t.get(se)), t.set_text(De, j), t.set_checked(Ae, M), t.set_text(Me, P), t.set_attribute(J, "aria-label", L), Pe = t.set_class(J, 1, "svelte-w5nxb1", null, Pe, { active: R }), t.set_text(Fe, B), t.set_text(Le, H), t.set_text(ze, U), t.set_text(Ve, W), t.set_text(Ue, G), We !== (We = te) && (J.value = (J.__value = We) ?? "", t.select_option(J, We)), t.set_attribute(Z, "aria-label", ne), Ke = t.set_class(Z, 1, "svelte-w5nxb1", null, Ke, { active: ie }), t.set_text(Je, ae), t.set_text(Ze, le), t.set_text($e, ue), t.set_text(tt, fe), t.set_text(rt, pe), t.set_text(at, me), ot !== (ot = he) && (Z.value = (Z.__value = ot) ?? "", t.select_option(Z, ot)), t.set_attribute(Q, "aria-label", ge), mt = t.set_class(Q, 1, "svelte-w5nxb1", null, mt, { active: ve }), t.set_text(gt, ye), t.set_text(vt, xe), t.set_text(bt, K), t.set_text(St, Se), t.set_text(wt, Te), t.set_text(Et, Ee), Dt !== (Dt = Oe) && (Q.value = (Q.__value = Dt) ?? "", t.select_option(Q, Dt)), t.set_attribute($, "aria-label", ke), kt = t.set_class($, 1, "svelte-w5nxb1", null, kt, { active: je }), t.set_text(jt, Ne), t.set_text(Nt, Y), t.set_text(Ft, Ie), t.set_text(Lt, X), Rt !== (Rt = Re) && ($.value = ($.__value = Rt) ?? "", t.select_option($, Rt));
		}, [
			() => o("column.icon"),
			() => W("filename"),
			() => o("column.filename"),
			() => G("filename"),
			() => W("material"),
			() => o("column.material"),
			() => G("material"),
			() => W("modified"),
			() => o("column.modified"),
			() => G("modified"),
			() => W("last"),
			() => o("column.last_printed"),
			() => G("last"),
			() => W("duration"),
			() => o("column.duration"),
			() => G("duration"),
			() => W("count"),
			() => o("column.count"),
			() => G("count"),
			() => o("column.actions"),
			() => o("filter.material.label"),
			() => o("filter.any"),
			() => t.get(E).includes("none"),
			() => o("filter.material.none"),
			() => o("filter.modified.label"),
			() => n.params.get("modified"),
			() => o("filter.any"),
			() => o("filter.modified.7d"),
			() => o("filter.modified.30d"),
			() => o("filter.modified.12m"),
			() => o("filter.modified.older"),
			() => n.params.get("modified") ?? "",
			() => o("filter.last.label"),
			() => n.params.get("last"),
			() => o("filter.any"),
			() => o("filter.last.never"),
			() => o("filter.last.printed"),
			() => o("filter.modified.7d"),
			() => o("filter.modified.30d"),
			() => o("filter.modified.12m"),
			() => n.params.get("last") ?? "",
			() => o("filter.duration.label"),
			() => n.params.get("duration"),
			() => o("filter.any"),
			() => o("filter.duration.none"),
			() => o("filter.duration.lt30"),
			() => o("filter.duration.30to120"),
			() => o("filter.duration.120to360"),
			() => o("filter.duration.gt360"),
			() => n.params.get("duration") ?? "",
			() => o("filter.count.label"),
			() => n.params.get("count"),
			() => o("filter.any"),
			() => o("filter.count.never"),
			() => o("filter.count.once"),
			() => o("filter.count.2plus"),
			() => n.params.get("count") ?? ""
		]), t.delegated("click", v, () => U("filename")), t.delegated("click", w, () => U("material")), t.delegated("click", j, () => U("modified")), t.delegated("click", L, () => U("last")), t.delegated("click", H, () => U("duration")), t.delegated("click", le, () => U("count")), t.delegated("click", Ee, () => M({ material: null })), t.delegated("change", Ae, (e) => te("none", e.currentTarget.checked)), t.delegated("change", J, (e) => M({ modified: e.currentTarget.value || null })), t.delegated("change", Z, (e) => M({ last: e.currentTarget.value || null })), t.delegated("change", Q, (e) => M({ duration: e.currentTarget.value || null })), t.delegated("change", $, (e) => M({ count: e.currentTarget.value || null })), t.append(e, r);
	};
	t.if(X, (e) => {
		t.get(R) === "error" ? e(Le) : t.get(R) === "no-printers" ? e(Re, 1) : t.get(R) === "no-enabled" ? e(ze, 2) : t.get(R) === "building" ? e(Be, 3) : t.get(R) === "empty" ? e(Ve, 4) : t.get(R) === "read-failed" ? e(He, 5) : t.get(R) === "no-match" ? e(Ue, 6) : e(We, -1);
	});
	var Ge = t.sibling(X, 2), Z = (e) => {
		var n = t.comment(), r = t.first_child(n);
		t.each(r, 17, () => t.get(B), (e) => e.id, (e, n) => {
			var r = mt(), i = t.child(r), a = t.only_child(i, !0), s = t.sibling(i, 2), c = t.only_child(s, !0), l = t.sibling(s, 2), u = (e) => {
				var r = Q(), i = t.first_child(r), a = t.only_child(i, !0), s = t.sibling(i, 2), c = t.only_child(s, !0);
				t.template_effect((e) => {
					t.set_text(a, t.get(n).grant.request), t.set_text(c, e);
				}, [() => o("state.grant.copy")]), t.delegated("click", s, () => {
					t.get(n).grant.request && navigator.clipboard?.writeText(t.get(n).grant.request);
				}), t.append(e, r);
			};
			t.if(l, (e) => {
				t.get(n).grant.request && e(u);
			}), t.reset(r), t.template_effect((e, n) => {
				t.set_text(a, e), t.set_text(c, n);
			}, [() => o("state.grant.title"), () => o("state.grant.note")]), t.append(e, r);
		}), t.append(e, n);
	};
	t.if(Ge, (e) => {
		t.get(B).length > 0 && t.get(R) !== "no-printers" && e(Z);
	}), t.reset(ye);
	var Ke = t.sibling(ye, 2), qe = (e) => {
		Ae(e, {
			get printer() {
				return t.get(_).printer;
			},
			get path() {
				return t.get(_).path;
			},
			get stateWord() {
				return t.get(_).state;
			},
			onclose: he
		});
	};
	t.if(Ke, (e) => {
		t.get(_) && e(qe);
	}), t.template_effect((e, n, r) => {
		t.set_text(Se, e), t.set_attribute(q, "placeholder", n), t.set_value(q, t.get(b)), q.disabled = t.get(R) === "building", t.set_attribute(q, "title", r), t.set_text(Oe, `${t.get(ee) ?? ""} `);
	}, [
		() => o("search.label"),
		() => o("search.placeholder"),
		() => t.get(R) === "building" ? o("search.disabled_building") : void 0
	]), t.delegated("input", q, F), t.delegated("keydown", q, I), t.append(e, ve), t.pop();
}
t.delegate([
	"input",
	"keydown",
	"click",
	"change"
]);
// src/printer-line.ts
var vt = (e, t, n = Date.now()) => t === null ? "" : t.enabled ? t.grant.held ? t.storage === "absent" ? e("printers.index.stick_out") : t.index.building || t.index.state === "walking" ? e("printers.index.indexing", { count: t.index.files }) : t.connected ? t.index.completed_at ? e("printers.index.complete", {
	files: x(t.index.files),
	when: y(e, t.index.completed_at, n)
}) : e("printers.index.not_read") : e("printers.index.not_answering") : e("printers.index.needs_grant") : t.not_enabled_reason === "setting" ? e("printers.index.off_by_setting") : e("printers.index.off_by_operator"), yt = t.from_html("<p class=\"one svelte-1mv25hy\"> </p>"), bt = t.from_html("<p class=\"gone svelte-1mv25hy\"> </p>"), xt = t.from_html("<p class=\"slicer pe-quiet svelte-1mv25hy\"> </p>"), St = t.from_html("<div class=\"bandc svelte-1mv25hy\"><!> <div class=\"identity svelte-1mv25hy\"><p class=\"display svelte-1mv25hy\"> </p> <p class=\"folder pe-quiet svelte-1mv25hy\"> </p> <!></div> <!> <!> <!></div>"), Ct = t.from_html("<header class=\"bandb svelte-1mv25hy\"><h2 class=\"svelte-1mv25hy\"> </h2> <p class=\"jobname svelte-1mv25hy\"> </p> <div class=\"row svelte-1mv25hy\"><span> </span> <span class=\"left svelte-1mv25hy\"> </span></div> <div class=\"bar svelte-1mv25hy\" role=\"progressbar\"><span class=\"svelte-1mv25hy\"></span></div> <p class=\"jobline pe-mono svelte-1mv25hy\"> </p></header> <!>", 1), wt = t.from_html("<header class=\"bandb svelte-1mv25hy\"><h2 class=\"svelte-1mv25hy\"> </h2> <p class=\"pe-quiet\"> </p> <p class=\"row svelte-1mv25hy\"><span class=\"word pe-mono svelte-1mv25hy\"> </span> <span class=\"connection svelte-1mv25hy\"><span aria-hidden=\"true\"></span> </span></p> <p class=\"index pe-quiet svelte-1mv25hy\"> </p></header>"), Tt = t.from_html("<span class=\"pe-quiet\"> </span>"), Et = t.from_html("<header class=\"bandb svelte-1mv25hy\"><h2 class=\"svelte-1mv25hy\"> </h2> <p class=\"row svelte-1mv25hy\"><span class=\"word pe-mono svelte-1mv25hy\"> </span> <!></p> <p> </p> <p class=\"index pe-quiet svelte-1mv25hy\"> </p></header>"), Dt = t.from_html("<header class=\"bandb svelte-1mv25hy\"><h2 class=\"svelte-1mv25hy\"> </h2> <p class=\"row svelte-1mv25hy\"><span class=\"word pe-mono svelte-1mv25hy\"> </span></p> <p> </p> <p class=\"index pe-quiet svelte-1mv25hy\"> </p></header>"), Ot = t.from_html("<section class=\"live svelte-1mv25hy\"><!></section>"), $ = {
	hash: "svelte-1mv25hy",
	code: ".live.svelte-1mv25hy {min-height:0;padding-top:10px;border-top:1px solid var(--pe-line);}.one.svelte-1mv25hy {margin:8px 0;color:var(--pe-quiet);}.bandb.svelte-1mv25hy {margin-bottom:10px;}h2.svelte-1mv25hy {margin:0 0 4px;font-size:13px;font-weight:600;letter-spacing:0.04em;text-transform:uppercase;color:var(--pe-quiet);}.jobname.svelte-1mv25hy,\n	.display.svelte-1mv25hy {margin:0 0 2px;font-weight:600;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;}.row.svelte-1mv25hy {display:flex;align-items:baseline;justify-content:space-between;gap:8px;margin:2px 0;}.left.svelte-1mv25hy {color:var(--pe-quiet);}.bar.svelte-1mv25hy {height:6px;margin:6px 0;border-radius:3px;background:var(--pe-sunken);overflow:hidden;}.bar.svelte-1mv25hy span:where(.svelte-1mv25hy) {display:block;height:100%;background:var(--pe-accent);}.jobline.svelte-1mv25hy {margin:4px 0 0;font-size:12px;}.word.svelte-1mv25hy {font-size:12px;}.connection.svelte-1mv25hy {display:inline-flex;align-items:center;gap:4px;font-size:12px;color:var(--pe-quiet);}.dot.svelte-1mv25hy {width:8px;height:8px;border-radius:50%;border:1px solid var(--pe-quiet);}.dot.filled.svelte-1mv25hy {background:var(--pe-ink);border-color:var(--pe-ink);}.index.svelte-1mv25hy {margin:4px 0 0;font-size:12px;}.bandc.svelte-1mv25hy {display:flex;flex-direction:column;gap:10px;min-width:0;}.identity.svelte-1mv25hy {min-width:0;}.folder.svelte-1mv25hy,\n	.slicer.svelte-1mv25hy {margin:0;font-size:12px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;}.gone.svelte-1mv25hy {margin:8px 0;color:var(--pe-quiet);}"
};
function kt(e, n) {
	t.push(n, !0), t.append_styles(e, $);
	let i = t.prop(n, "printer", 3, null), a = t.prop(n, "live", 3, null), o = t.prop(n, "unreadable", 3, !1), c = s(), l = u(c), d = c.t, f = t.state(null), p = t.state(""), h = 0, g = t.state(!1), _ = t.derived(() => a()?.file && a().file.present ? `${a().file.printer_id}|${a().file.path}|${a().file.version}` : ""), v = async (e, n, r) => {
		let i = h += 1;
		try {
			let a = await l.readFile(n, r);
			if (i !== h) return;
			t.set(f, a, !0), t.set(p, e, !0), t.set(g, !1);
		} catch {
			if (i !== h) return;
			t.set(f, null), t.set(p, e, !0), t.set(g, !0);
		}
	};
	t.user_effect(() => {
		let e = t.get(_);
		if (e === "") {
			t.get(p) !== "" && (t.set(f, null), t.set(p, ""));
			return;
		}
		if (e === t.get(p)) return;
		let n = a()?.file;
		n && v(e, n.printer_id, n.path);
	}), r(() => () => {
		h += 1;
	});
	let b = t.derived(() => i() === null ? "none" : o() ? "silent" : a() === null ? "waiting" : a().job === null ? a().printer.storage === "absent" ? "out" : a().printer.connected ? "idle" : "silent" : "printing"), x = t.derived(() => a()?.job ?? null), C = t.derived(() => t.get(f)?.file.path.includes("/") ? `/${t.get(f).file.path.split("/").slice(1, -1).join("/")}` : "/"), w = t.derived(() => t.get(f) ? O([
		t.get(f).file.material,
		t.get(f).file.nozzle_mm === null ? null : d("details.nozzle", { value: S(t.get(f).file.nozzle_mm) }),
		t.get(f).file.layer_height_mm === null ? null : d("details.layers", { value: S(t.get(f).file.layer_height_mm) }),
		t.get(f).file.printer_model
	]) : ""), T = t.derived(() => a()?.printer.state || i()?.state || "");
	var E = Ot(), D = t.child(E), k = (e) => {
		var n = yt(), r = t.only_child(n, !0);
		t.template_effect((e) => t.set_text(r, e), [() => d("live.nothing_selected")]), t.append(e, n);
	}, A = (e) => {
		var n = yt(), r = t.only_child(n, !0);
		t.template_effect((e) => t.set_text(r, e), [() => d("live.waiting")]), t.append(e, n);
	}, j = (e) => {
		var n = Ct(), r = t.first_child(n), i = t.child(r), o = t.only_child(i, !0), s = t.sibling(i, 2), c = t.only_child(s, !0), l = t.sibling(s, 2), u = t.child(l), p = t.only_child(u, !0), h = t.sibling(u, 2), v = t.only_child(h, !0);
		t.reset(l);
		var y = t.sibling(l, 2);
		t.set_attribute(y, "aria-valuemin", 0), t.set_attribute(y, "aria-valuemax", 100);
		var b = t.only_child(y), S = t.sibling(y, 2), T = t.only_child(S);
		t.reset(r);
		var E = t.sibling(r, 2), D = (e) => {
			var n = bt(), r = t.only_child(n, !0);
			t.template_effect((e) => t.set_text(r, e), [() => d("live.file_gone")]), t.append(e, n);
		}, k = (e) => {
			var n = St(), r = t.child(n);
			Ie(r, {
				variant: "live",
				get printer() {
					return t.get(f).file.printer_id;
				},
				get path() {
					return t.get(f).file.path;
				},
				get hasThumbnail() {
					return t.get(f).file.has_thumbnail;
				}
			});
			var i = t.sibling(r, 2), a = t.child(i), o = t.only_child(a, !0), s = t.sibling(a, 2), c = t.only_child(s, !0), l = t.sibling(s, 2), u = (e) => {
				var n = xt(), r = t.only_child(n, !0);
				t.template_effect(() => t.set_text(r, t.get(w))), t.append(e, n);
			};
			t.if(l, (e) => {
				t.get(w) !== "" && e(u);
			}), t.reset(i);
			var d = t.sibling(i, 2);
			P(d, {
				get file() {
					return t.get(f).file;
				},
				stacked: !0
			});
			var p = t.sibling(d, 2);
			K(p, {
				get file() {
					return t.get(f).file;
				},
				get slicer() {
					return t.get(f).slicer;
				}
			}), V(t.sibling(p, 2), { get history() {
				return t.get(f).history;
			} }), t.reset(n), t.template_effect(() => {
				t.set_attribute(a, "title", t.get(f).file.display_name), t.set_text(o, t.get(f).file.display_name), t.set_text(c, t.get(C));
			}), t.append(e, n);
		}, A = (e) => {
			var n = bt(), r = t.only_child(n, !0);
			t.template_effect((e) => t.set_text(r, e), [() => d("live.bandc_failed")]), t.append(e, n);
		}, j = (e) => {
			var n = bt(), r = t.only_child(n, !0);
			t.template_effect((e) => t.set_text(r, e), [() => d("live.bandc_loading")]), t.append(e, n);
		};
		t.if(E, (e) => {
			t.get(_) === "" || !a()?.file?.present ? e(D) : t.get(f) === null ? t.get(g) ? e(A, 2) : e(j, -1) : e(k, 1);
		}), t.template_effect((e, n, r, i, a, l, u) => {
			t.set_text(o, e), t.set_attribute(s, "title", t.get(x).display_name), t.set_text(c, t.get(x).display_name), t.set_text(p, n), t.set_text(v, r), t.set_attribute(y, "aria-label", i), t.set_attribute(y, "aria-valuenow", a), t.set_style(b, `width: ${l ?? ""}%`), t.set_text(T, `${u ?? ""} · ${t.get(x).state ?? ""}`);
		}, [
			() => d("live.now_printing"),
			() => O([a()?.printer.model, d("live.progress", { percent: Math.round(t.get(x).progress) })]),
			() => d("live.left", { duration: m(t.get(x).time_remaining_seconds) }),
			() => d("live.progress_label"),
			() => Math.round(t.get(x).progress),
			() => Math.min(100, Math.max(0, Math.round(t.get(x).progress))),
			() => d("live.job", { number: t.get(x).device_job_id })
		]), t.append(e, n);
	}, M = (e) => {
		var n = wt(), r = t.child(n), o = t.only_child(r, !0), s = t.sibling(r, 2), c = t.only_child(s, !0), l = t.sibling(s, 2), u = t.child(l), f = t.only_child(u, !0), p = t.sibling(u, 2), m = t.child(p);
		let h;
		var g = t.sibling(m);
		t.reset(p), t.reset(l);
		var _ = t.sibling(l, 2), v = t.only_child(_, !0);
		t.reset(n), t.template_effect((e, n, r) => {
			t.set_text(o, a()?.printer.name ?? i()?.name), t.set_text(c, e), t.set_text(f, t.get(T)), h = t.set_class(m, 1, "dot svelte-1mv25hy", null, h, { filled: a()?.printer.connected === !0 }), t.set_text(g, ` ${n ?? ""}`), t.set_text(v, r);
		}, [
			() => O([a()?.printer.model, a()?.printer.firmware]),
			() => a()?.printer.connected === !0 ? d("printers.connected") : d("printers.not_answering"),
			() => vt(d, i())
		]), t.append(e, n);
	}, N = (e) => {
		var n = Et(), r = t.child(n), a = t.only_child(r, !0), o = t.sibling(r, 2), s = t.child(o), c = t.only_child(s, !0), l = t.sibling(s, 2), u = (e) => {
			var n = Tt(), r = t.only_child(n, !0);
			t.template_effect((e) => t.set_text(r, e), [() => d("live.last_reported", { when: y(d, i().index.completed_at) })]), t.append(e, n);
		};
		t.if(l, (e) => {
			i()?.index.completed_at && e(u);
		}), t.reset(o);
		var f = t.sibling(o, 2), p = t.only_child(f, !0), m = t.sibling(f, 2), h = t.only_child(m, !0);
		t.reset(n), t.template_effect((e, n) => {
			t.set_text(a, i()?.name), t.set_text(c, t.get(T)), t.set_text(p, e), t.set_text(h, n);
		}, [() => d("live.not_answering"), () => vt(d, i())]), t.append(e, n);
	}, F = (e) => {
		var n = Dt(), r = t.child(n), a = t.only_child(r, !0), o = t.sibling(r, 2), s = t.child(o), c = t.only_child(s, !0);
		t.reset(o);
		var l = t.sibling(o, 2), u = t.only_child(l, !0), f = t.sibling(l, 2), p = t.only_child(f, !0);
		t.reset(n), t.template_effect((e, n) => {
			t.set_text(a, i()?.name), t.set_text(c, t.get(T)), t.set_text(u, e), t.set_text(p, n);
		}, [() => d("live.stick_out"), () => vt(d, i())]), t.append(e, n);
	};
	t.if(D, (e) => {
		t.get(b) === "none" ? e(k) : t.get(b) === "waiting" ? e(A, 1) : t.get(b) === "printing" && t.get(x) ? e(j, 2) : t.get(b) === "idle" ? e(M, 3) : t.get(b) === "silent" ? e(N, 4) : e(F, -1);
	}), t.reset(E), t.append(e, E), t.pop();
}
// src/printer-list.svelte
var At = t.from_html("<p class=\"empty svelte-dp5kqg\"> </p>"), jt = t.from_html("<li><input class=\"switch svelte-dp5kqg\" type=\"checkbox\"/> <button type=\"button\" class=\"pick svelte-dp5kqg\"><span class=\"top svelte-dp5kqg\"><span class=\"name svelte-dp5kqg\"> </span> <span class=\"state pe-mono svelte-dp5kqg\"> </span> <span class=\"connection svelte-dp5kqg\"><span aria-hidden=\"true\"></span> </span></span> <span class=\"index svelte-dp5kqg\"> </span></button></li>"), Mt = t.from_html("<ul class=\"list svelte-dp5kqg\"></ul>"), Nt = t.from_html("<nav class=\"pane svelte-dp5kqg\"><h2 class=\"heading svelte-dp5kqg\"> </h2> <!></nav>"), Pt = {
	hash: "svelte-dp5kqg",
	code: ".pane.svelte-dp5kqg {display:flex;flex-direction:column;min-height:0;width:100%;overflow-y:auto;}.heading.svelte-dp5kqg {margin:0 0 8px;font-size:13px;font-weight:600;letter-spacing:0.04em;text-transform:uppercase;color:var(--pe-quiet);}.empty.svelte-dp5kqg {margin:0;padding:12px 0;color:var(--pe-quiet);}.list.svelte-dp5kqg {margin:0;padding:0;list-style:none;}.item.svelte-dp5kqg {display:flex;align-items:flex-start;gap:8px;border-left:3px solid transparent;padding:6px 4px 6px 5px;}.item.current.svelte-dp5kqg {border-left-color:var(--pe-accent);background:var(--pe-hover);}.switch.svelte-dp5kqg {margin-top:4px;width:16px;height:16px;accent-color:var(--pe-accent);}.switch.svelte-dp5kqg:disabled {cursor:not-allowed;}.pick.svelte-dp5kqg {flex:1;min-width:0;padding:0;border:0;background:none;color:inherit;font:inherit;text-align:left;cursor:pointer;}.pick.svelte-dp5kqg:hover {background:var(--pe-hover);}.top.svelte-dp5kqg {display:flex;align-items:baseline;gap:6px;flex-wrap:wrap;}.name.svelte-dp5kqg {font-weight:600;overflow-wrap:anywhere;}.state.svelte-dp5kqg {font-size:11px;letter-spacing:0.02em;color:var(--pe-ink);}.connection.svelte-dp5kqg {display:inline-flex;align-items:center;gap:4px;font-size:12px;color:var(--pe-quiet);}\n\n	/* A filled dot and a hollow one, each beside its word: colour is never the only signal. */.dot.svelte-dp5kqg {width:8px;height:8px;border-radius:50%;border:1px solid var(--pe-quiet);}.dot.filled.svelte-dp5kqg {background:var(--pe-ink);border-color:var(--pe-ink);}.index.svelte-dp5kqg {display:block;margin-top:2px;font-size:12px;color:var(--pe-quiet);}"
};
function Ft(e, n) {
	t.push(n, !0), t.append_styles(e, Pt);
	let r = s().t, i = t.derived(() => [...n.printers].sort((e, t) => e.name.toLowerCase().localeCompare(t.name.toLowerCase()))), a = (e) => e.can_toggle ? void 0 : r("printers.toggle_disabled");
	var o = Nt(), c = t.child(o), l = t.only_child(c, !0), u = t.sibling(c, 2), d = (e) => {
		var n = At(), i = t.only_child(n, !0);
		t.template_effect((e) => t.set_text(i, e), [() => r("printers.empty")]), t.append(e, n);
	}, f = (e) => {
		var o = Mt();
		t.each(o, 21, () => t.get(i), (e) => e.id, (e, i) => {
			let o = t.derived(() => t.get(i).id === n.selectedId);
			var s = jt();
			let c;
			var l = t.child(s);
			t.remove_input_defaults(l);
			var u = t.sibling(l, 2), d = t.child(u), f = t.child(d), p = t.only_child(f, !0), m = t.sibling(f, 2), h = t.only_child(m, !0), g = t.sibling(m, 2), _ = t.child(g);
			let v;
			var y = t.sibling(_);
			t.reset(g), t.reset(d);
			var b = t.sibling(d, 2), x = t.only_child(b, !0);
			t.reset(u), t.reset(s), t.template_effect((e, r, a, d) => {
				c = t.set_class(s, 1, "item svelte-dp5kqg", null, c, { current: t.get(o) }), t.set_checked(l, t.get(i).enabled), l.disabled = !t.get(i).can_toggle || n.toggling === t.get(i).id, t.set_attribute(l, "title", e), t.set_attribute(l, "aria-label", r), t.set_attribute(u, "aria-current", t.get(o) ? "true" : void 0), t.set_text(p, t.get(i).name), t.set_text(h, t.get(i).state), v = t.set_class(_, 1, "dot svelte-dp5kqg", null, v, { filled: t.get(i).connected }), t.set_text(y, ` ${a ?? ""}`), t.set_text(x, d);
			}, [
				() => a(t.get(i)),
				() => r("printers.toggle_label", { name: t.get(i).name }),
				() => t.get(i).connected ? r("printers.connected") : r("printers.not_answering"),
				() => vt(r, t.get(i), Date.now())
			]), t.delegated("change", l, (e) => n.ontoggle(t.get(i).id, e.currentTarget.checked)), t.delegated("click", u, () => n.onselect(t.get(i).id)), t.append(e, s);
		}), t.reset(o), t.append(e, o);
	};
	t.if(u, (e) => {
		n.printers.length === 0 ? e(d) : e(f, -1);
	}), t.reset(o), t.template_effect((e, n) => {
		t.set_attribute(o, "aria-label", e), t.set_text(l, n);
	}, [() => r("printers.heading"), () => n.printers.length > 1 ? `${r("printers.heading")} · ${n.printers.length}` : r("printers.heading")]), t.append(e, o), t.pop();
}
t.delegate(["change", "click"]);
// src/explorer.svelte
var It = t.from_html("<div class=\"failed svelte-yn6sw0\"><p class=\"svelte-yn6sw0\"> </p> <button type=\"button\" class=\"svelte-yn6sw0\"> </button></div>"), Lt = t.from_html("<p class=\"failure svelte-yn6sw0\"> </p>"), Rt = t.from_html("<!> <!> <!>", 1), zt = t.from_html("<div class=\"explorer svelte-yn6sw0\"><aside class=\"left svelte-yn6sw0\"><!></aside> <section class=\"right svelte-yn6sw0\"><!></section></div>"), Bt = {
	hash: "svelte-yn6sw0",
	code: ".explorer.svelte-yn6sw0 {display:grid;grid-template-columns:minmax(300px, 360px) minmax(0, 1fr);gap:0;height:100%;min-height:0;}\n\n	/* The pane scrolls on its own, and a refresh in it never moves the grid (FR-105). */.left.svelte-yn6sw0 {display:flex;flex-direction:column;min-height:0;min-width:0;padding-right:16px;border-right:1px solid var(--pe-line);overflow-y:auto;}.right.svelte-yn6sw0 {display:flex;flex-direction:column;min-height:0;min-width:0;padding-left:16px;}.failed.svelte-yn6sw0 {padding:12px 0;}.failed.svelte-yn6sw0 p:where(.svelte-yn6sw0) {margin:0 0 8px;}.failed.svelte-yn6sw0 button:where(.svelte-yn6sw0) {padding:6px 12px;border:1px solid var(--pe-line-strong);border-radius:6px;background:var(--pe-panel);color:var(--pe-ink);font:inherit;cursor:pointer;}.failure.svelte-yn6sw0 {margin:8px 0 0;color:var(--pe-quiet);font-size:12px;}"
};
function Vt(e, n) {
	t.push(n, !0), t.append_styles(e, Bt);
	let i = s(), a = u(i), o = i.t, c = t.state(t.proxy([])), l = t.state(0), d = t.state("loading"), f = 0, p = t.state(null), m = t.state(!1), h = 0, g = t.state(""), _ = t.state(!1), v, y = t.derived(() => n.params.get("printer") ?? (t.get(c).length === 1 ? t.get(c)[0].id : "")), b = t.derived(() => t.get(c).find((e) => e.id === t.get(y)) ?? null), x = async () => {
		let e = f += 1;
		try {
			let n = await a.listPrinters();
			if (e !== f) return;
			t.set(c, n.printers, !0), t.set(l, n.enabled_count, !0), t.set(d, "ready");
		} catch {
			if (e !== f) return;
			t.set(d, "error");
		}
	}, S = async (e) => {
		let n = h += 1;
		try {
			let r = await a.readLive(e);
			if (n !== h) return;
			t.set(p, r, !0), t.set(m, !1);
		} catch {
			if (n !== h) return;
			t.set(m, !0);
		}
	}, C = async () => {
		await x();
		let e = t.get(y);
		e === "" ? (t.set(p, null), t.set(m, !1)) : await S(e);
	}, w = () => {
		v === void 0 && (v = setInterval(() => {
			document.hidden || C();
		}, 2500));
	}, T = () => {
		v !== void 0 && (clearInterval(v), v = void 0);
	};
	r(() => {
		C(), w();
		let e = () => {
			document.hidden ? T() : (w(), C());
		};
		document.addEventListener("visibilitychange", e);
		let t = () => {
			T();
		};
		return i.signal.addEventListener("abort", t, { once: !0 }), () => {
			T(), document.removeEventListener("visibilitychange", e), i.signal.removeEventListener("abort", t), h += 1, f += 1;
		};
	}), t.user_effect(() => {
		let e = t.get(y);
		e !== "" && S(e);
	});
	let E = (e) => {
		let t = ie(n.params);
		t.set("printer", e), le(t);
	}, D = async (e, n) => {
		t.set(g, e, !0), t.set(_, !1);
		try {
			let r = await a.setPrinterEnabled({
				id: e,
				enabled: n
			});
			t.set(c, r.printers, !0), t.set(l, r.enabled_count, !0);
		} catch {
			t.set(_, !0);
		}
		t.set(g, "");
	}, O = (e) => {
		E(e), C();
	};
	var k = zt(), A = t.child(k), j = t.child(A), M = (e) => {
		var n = It(), r = t.child(n), i = t.only_child(r, !0), a = t.sibling(r, 2), s = t.only_child(a, !0);
		t.reset(n), t.template_effect((e, n) => {
			t.set_text(i, e), t.set_text(s, n);
		}, [() => o("state.error.title"), () => o("state.error.retry")]), t.delegated("click", a, () => void x()), t.append(e, n);
	}, N = (e) => {
		var n = Rt(), r = t.first_child(n);
		Ft(r, {
			get printers() {
				return t.get(c);
			},
			get selectedId() {
				return t.get(y);
			},
			get toggling() {
				return t.get(g);
			},
			onselect: E,
			ontoggle: (e, t) => void D(e, t)
		});
		var i = t.sibling(r, 2), a = (e) => {
			var n = Lt(), r = t.only_child(n, !0);
			t.template_effect((e) => t.set_text(r, e), [() => o("printers.toggle_failed")]), t.append(e, n);
		};
		t.if(i, (e) => {
			t.get(_) && e(a);
		}), kt(t.sibling(i, 2), {
			get printer() {
				return t.get(b);
			},
			get live() {
				return t.get(p);
			},
			get unreadable() {
				return t.get(m);
			}
		}), t.append(e, n);
	};
	t.if(j, (e) => {
		t.get(d) === "error" ? e(M) : e(N, -1);
	}), t.reset(A);
	var P = t.sibling(A, 2);
	_t(t.child(P), {
		get params() {
			return n.params;
		},
		get printers() {
			return t.get(c);
		},
		onstarted: O
	}), t.reset(P), t.reset(k), t.append(e, k), t.pop();
}
t.delegate(["click"]);
// src/shell.svelte
var Ht = t.from_html("<div class=\"prusa-explorer\"><!></div>");
function Ut(e, n) {
	t.push(n, !0), r(() => ue());
	let i = t.derived(se);
	var a = Ht(), o = t.child(a), s = (e) => {
		Ge(e, { get params() {
			return t.get(i).params;
		} });
	}, c = (e) => {
		Vt(e, { get params() {
			return t.get(i).params;
		} });
	};
	t.if(o, (e) => {
		t.get(i).screen === "details" ? e(s) : e(c, -1);
	}), t.reset(a), t.append(e, a), t.pop();
}
// src/index.ts
var Wt = e((e) => {
	o(e), e.register.page("files", Ut);
});
export { Wt as default };
