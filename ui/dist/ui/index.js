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
		listBridges: c("list-bridges", "GET", `${t}/bridges`, "json"),
		setBridge: c("set-bridge", "POST", `${t}/bridges`, "json", "application/json"),
		listFiles: c("list-files", "GET", `${t}/files`, "json"),
		readFile: c("read-file", "GET", `${t}/file`, "json"),
		readLive: c("read-live", "GET", `${t}/live`, "json"),
		readPrinterState: c("read-printer-state", "GET", `${t}/printer-state`, "json"),
		readStatus: c("read-status", "GET", `${t}/status`, "json"),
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
		listBridges: () => n.call(t.listBridges, {}, e.signal),
		setBridge: (r) => n.call(t.setBridge, { body: r }, e.signal),
		readStatus: () => n.call(t.readStatus, {}, e.signal),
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
}, E = (e) => e.length <= 14 ? e : `${e.slice(0, 8)}…${e.slice(-4)}`, D = (e, t = 34, n = 20) => e.length <= t + n + 1 ? e : `${e.slice(0, t)}…${e.slice(-n)}`, O = (e) => e.filter((e) => typeof e == "string" && e.trim() !== "").join(" · "), k = [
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
], A = [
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
], j = (e = globalThis.location?.hash ?? "") => {
	let t = e.replace(/^#/, ""), n = t.indexOf("?"), r = n < 0 ? t : t.slice(0, n), i = n < 0 ? "" : t.slice(n + 1);
	return {
		screen: r === "/details" ? "details" : r === "/bridges" ? "bridges" : "explorer",
		params: new URLSearchParams(i)
	};
}, M = (e) => {
	let t = e.toString();
	return t === "" ? "#/" : `#/?${t}`;
}, N = (e, t) => `#/details?${new URLSearchParams({
	printer: e,
	path: t
}).toString()}`, P = "#/bridges", F = (e, t) => {
	let n = new URLSearchParams();
	for (let r of t) {
		let t = e.get(r);
		t !== null && t !== "" && n.set(r, t);
	}
	return n;
}, I = (e) => F(e, k), L = (e) => F(e, A), R = t.state(t.proxy(j())), z = () => t.get(R), B = (e, n = "push") => {
	e === globalThis.location.hash || (n === "replace" ? globalThis.history.replaceState(null, "", e) : globalThis.history.pushState(null, "", e)), t.set(R, j(e), !0);
}, V = (e, t = "push") => {
	B(M(e), t);
}, ee = () => {
	let e = () => {
		t.set(R, j(), !0);
	};
	return globalThis.addEventListener("hashchange", e), globalThis.addEventListener("popstate", e), () => {
		globalThis.removeEventListener("hashchange", e), globalThis.removeEventListener("popstate", e);
	};
}, H = "prusa-connect-printer-explorer.grid", te = (e) => {
	try {
		globalThis.sessionStorage?.setItem(H, e);
	} catch {}
}, U = () => {
	try {
		return globalThis.sessionStorage?.getItem(H) ?? "#/";
	} catch {
		return "#/";
	}
}, W = t.from_html("<p class=\"tally svelte-1btdcgt\"> </p>"), G = t.from_html("<div class=\"block svelte-1btdcgt\"><p class=\"lead svelte-1btdcgt\"> </p> <button type=\"button\" class=\"retry svelte-1btdcgt\"> </button></div>"), ne = t.from_html("<p class=\"pe-quiet\"> </p>"), re = t.from_html("<p class=\"pe-note\"> </p>"), ie = t.from_html("<p class=\"why svelte-1btdcgt\"> </p>"), ae = t.from_html("<span class=\"suggested svelte-1btdcgt\"> </span> <button type=\"button\" class=\"copy svelte-1btdcgt\"> </button>", 1), oe = t.from_html("<p class=\"hint svelte-1btdcgt\"><!> <span class=\"quiet svelte-1btdcgt\"> </span></p>"), se = t.from_html("<p class=\"failure svelte-1btdcgt\"> </p>"), ce = t.from_html("<li class=\"slot svelte-1btdcgt\"><div class=\"line svelte-1btdcgt\"><span class=\"number svelte-1btdcgt\"> </span> <span> </span> <span class=\"credential svelte-1btdcgt\"> </span> <span class=\"state svelte-1btdcgt\"> </span></div> <div class=\"prefs svelte-1btdcgt\"><label class=\"svelte-1btdcgt\"><input type=\"checkbox\"/> <span> </span></label> <label class=\"svelte-1btdcgt\"><input type=\"checkbox\"/> <span> </span></label> <label class=\"svelte-1btdcgt\"><input type=\"checkbox\"/> <span> </span> <span class=\"quiet svelte-1btdcgt\"> </span></label> <label class=\"budget svelte-1btdcgt\"><span> </span> <input type=\"number\" min=\"1\" max=\"10240\" step=\"1\" class=\"svelte-1btdcgt\"/></label></div> <!> <!> <!></li>"), K = t.from_html("<!> <ul class=\"slots svelte-1btdcgt\"></ul> <p class=\"footnote svelte-1btdcgt\"> </p>", 1), le = t.from_html("<section class=\"bridges svelte-1btdcgt\"><header class=\"head svelte-1btdcgt\"><a class=\"back svelte-1btdcgt\"> </a> <h1 class=\"svelte-1btdcgt\"> </h1> <!></header> <!></section>"), ue = {
	hash: "svelte-1btdcgt",
	code: ".bridges.svelte-1btdcgt {display:flex;flex-direction:column;min-height:0;padding:0 4px;}.head.svelte-1btdcgt {display:flex;align-items:baseline;gap:12px;padding-bottom:10px;border-bottom:1px solid var(--pe-line);}.head.svelte-1btdcgt h1:where(.svelte-1btdcgt) {margin:0;font-size:16px;font-weight:600;}.back.svelte-1btdcgt {color:var(--pe-accent);font-size:12px;text-decoration:none;white-space:nowrap;}.tally.svelte-1btdcgt {margin:0 0 0 auto;color:var(--pe-quiet);font-size:12px;white-space:nowrap;font-variant-numeric:tabular-nums;}.slots.svelte-1btdcgt {margin:0;padding:0;list-style:none;}.slot.svelte-1btdcgt {padding:12px 0;border-bottom:1px solid var(--pe-line);}.line.svelte-1btdcgt {display:flex;align-items:baseline;gap:14px;flex-wrap:wrap;}.number.svelte-1btdcgt {min-width:14px;color:var(--pe-quiet);font-variant-numeric:tabular-nums;}.host.svelte-1btdcgt {min-width:150px;font-family:var(--pe-mono);font-weight:500;}.host.struck.svelte-1btdcgt {text-decoration:line-through;}.credential.svelte-1btdcgt {color:var(--pe-quiet);font-size:12px;}.state.svelte-1btdcgt {font-size:12px;}.prefs.svelte-1btdcgt {display:flex;align-items:center;gap:18px;flex-wrap:wrap;margin-top:8px;}.prefs.svelte-1btdcgt label:where(.svelte-1btdcgt) {display:inline-flex;align-items:center;gap:6px;font-size:12px;}.budget.svelte-1btdcgt input:where(.svelte-1btdcgt) {width:84px;height:26px;padding:0 6px;border:1px solid var(--pe-line-strong);border-radius:4px;background:var(--pe-panel);color:var(--pe-ink);font:inherit;font-size:12px;}.quiet.svelte-1btdcgt,\n	.why.svelte-1btdcgt,\n	.hint.svelte-1btdcgt,\n	.failure.svelte-1btdcgt {color:var(--pe-quiet);font-size:12px;}.why.svelte-1btdcgt,\n	.hint.svelte-1btdcgt,\n	.failure.svelte-1btdcgt {margin:6px 0 0;}.failure.svelte-1btdcgt {color:var(--pe-accent);}.suggested.svelte-1btdcgt {margin-right:8px;font-family:var(--pe-mono);}.copy.svelte-1btdcgt {margin-right:8px;padding:2px 8px;border:1px solid var(--pe-line);border-radius:4px;background:var(--pe-panel);color:var(--pe-ink);font:inherit;font-size:11px;cursor:pointer;}.footnote.svelte-1btdcgt {margin:14px 0 0;color:var(--pe-quiet);font-size:12px;}.block.svelte-1btdcgt {padding:40px 8px;text-align:center;}.lead.svelte-1btdcgt {margin:0 0 8px;font-size:15px;font-weight:600;}.retry.svelte-1btdcgt {padding:6px 12px;border:1px solid var(--pe-line-strong);border-radius:6px;background:var(--pe-panel);color:var(--pe-ink);font:inherit;cursor:pointer;}"
};
function de(e, n) {
	t.push(n, !0), t.append_styles(e, ue);
	let a = s(), o = u(a), c = a.t, l = t.state(null), d = t.state(!0), p = t.state(!1), m = 0, h = t.state(0), g = t.state(t.proxy({})), _ = t.state(0), v, y = async () => {
		let e = m += 1;
		try {
			let n = await o.listBridges();
			if (e !== m) return;
			t.set(l, n, !0), t.set(p, !1);
		} catch {
			if (e !== m) return;
			t.set(l, null), t.set(p, !0);
		}
		t.set(d, !1);
	};
	r(() => (y(), () => {
		m += 1, clearTimeout(v);
	}));
	let b = (e) => f((e instanceof i ? e : null)?.code) === "NOT_PERMITTED" ? c("bridges.refused_printer") : c("bridges.change_failed"), x = async (e, n) => {
		t.set(h, e.slot, !0);
		let r = { ...t.get(g) };
		delete r[e.slot], t.set(g, r, !0);
		try {
			let r = await o.setBridge({
				slot: e.slot,
				...n
			});
			t.set(l, r, !0);
		} catch (n) {
			t.set(g, {
				...t.get(g),
				[e.slot]: b(n)
			}, !0);
		}
		t.set(h, 0);
	}, S = (e) => t.get(l) !== null && !t.get(l).can_change ? c("bridges.refused_module") : e.state === "refused" ? e.reason?.sentence ?? e.status : "", C = (e) => {
		let t = S(e);
		return t === "" ? e.state === "empty" ? c("bridges.empty_reason") : "" : t;
	}, w = (e) => {
		let t = e.password_set ? c("bridges.password_set") : c("bridges.no_password");
		return e.user ? `${e.user} · ${t}` : t;
	}, T = (e) => {
		switch (e.state) {
			case "bound": return e.printer ? c("bridges.bound_to", { printer: e.printer.name }) : e.status;
			case "refused": return e.reason?.sentence ?? e.status;
			case "unbound": return e.status;
			default: return "";
		}
	}, E = async (e) => {
		if (e.suggested_host) {
			try {
				await navigator.clipboard?.writeText(e.suggested_host);
			} catch {}
			t.set(_, e.slot, !0), clearTimeout(v), v = setTimeout(() => {
				t.set(_, 0);
			}, 2e3);
		}
	}, D = (e, t) => {
		let n = t.currentTarget;
		if (!(n instanceof HTMLInputElement)) return;
		let r = Number.parseInt(n.value, 10);
		Number.isNaN(r) ? n.value = String(e.prefs.daily_mb) : x(e, { daily_mb: r });
	}, O = t.derived(() => t.get(l) === null ? "" : c("bridges.heading_line", {
		configured: t.get(l).configured,
		slots: t.get(l).count,
		bound: t.get(l).bound
	})), k = t.derived(() => t.get(l) !== null && t.get(l).slots.some((e) => e.configured));
	var A = le(), j = t.child(A), M = t.child(j), N = t.only_child(M, !0), P = t.sibling(M, 2), F = t.only_child(P, !0), I = t.sibling(P, 2), L = (e) => {
		var n = W(), r = t.only_child(n, !0);
		t.template_effect(() => t.set_text(r, t.get(O))), t.append(e, n);
	};
	t.if(I, (e) => {
		t.get(l) !== null && e(L);
	}), t.reset(j);
	var R = t.sibling(j, 2), z = (e) => {
		var n = G(), r = t.child(n), i = t.only_child(r, !0), a = t.sibling(r, 2), o = t.only_child(a, !0);
		t.reset(n), t.template_effect((e, n) => {
			t.set_text(i, e), t.set_text(o, n);
		}, [() => c("bridges.failed"), () => c("state.error.retry")]), t.delegated("click", a, () => void y()), t.append(e, n);
	}, B = (e) => {
		var n = ne(), r = t.only_child(n, !0);
		t.template_effect((e) => t.set_text(r, e), [() => c("bridges.loading")]), t.append(e, n);
	}, V = (e) => {
		var n = K(), r = t.first_child(n), i = (e) => {
			var n = re(), r = t.only_child(n, !0);
			t.template_effect((e) => t.set_text(r, e), [() => c("bridges.none")]), t.append(e, n);
		};
		t.if(r, (e) => {
			t.get(k) || e(i);
		});
		var a = t.sibling(r, 2);
		t.each(a, 21, () => t.get(l).slots, (e) => e.slot, (e, n) => {
			let r = t.derived(() => S(t.get(n))), i = t.derived(() => C(t.get(n))), a = t.derived(() => t.get(h) === t.get(n).slot);
			var o = ce(), s = t.child(o), l = t.child(s), u = t.only_child(l, !0), d = t.sibling(l, 2);
			let f;
			var p = t.only_child(d, !0), m = t.sibling(d, 2), v = t.only_child(m, !0), y = t.sibling(m, 2), b = t.only_child(y, !0);
			t.reset(s);
			var O = t.sibling(s, 2), k = t.child(O), A = t.child(k);
			t.remove_input_defaults(A);
			var j = t.sibling(A, 2), M = t.only_child(j, !0);
			t.reset(k);
			var N = t.sibling(k, 2), P = t.child(N);
			t.remove_input_defaults(P);
			var F = t.sibling(P, 2), I = t.only_child(F, !0);
			t.reset(N);
			var L = t.sibling(N, 2), R = t.child(L);
			t.remove_input_defaults(R);
			var z = t.sibling(R, 2), B = t.only_child(z, !0), V = t.sibling(z, 2), ee = t.only_child(V, !0);
			t.reset(L);
			var H = t.sibling(L, 2), te = t.child(H), U = t.only_child(te, !0), W = t.sibling(te, 2);
			t.remove_input_defaults(W), t.reset(H), t.reset(O);
			var G = t.sibling(O, 2), ne = (e) => {
				var n = ie(), r = t.only_child(n, !0);
				t.template_effect(() => t.set_text(r, t.get(i))), t.append(e, n);
			}, re = (e) => {
				var n = ie(), i = t.only_child(n, !0);
				t.template_effect(() => t.set_text(i, t.get(r))), t.append(e, n);
			};
			t.if(G, (e) => {
				t.get(i) !== "" && t.get(r) === "" ? e(ne) : t.get(r) !== "" && e(re, 1);
			});
			var K = t.sibling(G, 2), le = (e) => {
				var r = oe(), i = t.child(r), a = (e) => {
					var r = ae(), i = t.first_child(r), a = t.only_child(i, !0), o = t.sibling(i, 2), s = t.only_child(o, !0);
					t.template_effect((e, n) => {
						t.set_text(a, e), t.set_text(s, n);
					}, [() => c("bridges.suggested", { host: t.get(n).suggested_host }), () => t.get(_) === t.get(n).slot ? c("bridges.copied") : c("bridges.copy")]), t.delegated("click", o, () => void E(t.get(n))), t.append(e, r);
				};
				t.if(i, (e) => {
					t.get(n).suggested_host && e(a);
				});
				var o = t.sibling(i, 2), s = t.only_child(o, !0);
				t.reset(r), t.template_effect((e) => t.set_text(s, e), [() => c("bridges.settings_hint")]), t.append(e, r);
			};
			t.if(K, (e) => {
				t.get(n).state === "empty" && e(le);
			});
			var ue = t.sibling(K, 2), de = (e) => {
				var r = se(), i = t.only_child(r, !0);
				t.template_effect(() => t.set_text(i, t.get(g)[t.get(n).slot])), t.append(e, r);
			};
			t.if(ue, (e) => {
				t.get(g)[t.get(n).slot] && e(de);
			}), t.reset(o), t.template_effect((e, o, s, c, l, m, h, g) => {
				t.set_text(u, t.get(n).slot), f = t.set_class(d, 1, "host svelte-1btdcgt", null, f, { struck: t.get(n).state === "refused" }), t.set_text(p, e), t.set_text(v, o), t.set_text(b, s), t.set_attribute(k, "title", t.get(i)), t.set_checked(A, t.get(n).prefs.enabled), A.disabled = t.get(i) !== "" || t.get(a), t.set_text(M, c), t.set_attribute(N, "title", t.get(r)), t.set_checked(P, t.get(n).prefs.head_read), P.disabled = t.get(r) !== "" || t.get(a), t.set_text(I, l), t.set_attribute(L, "title", t.get(r)), t.set_checked(R, t.get(n).prefs.full_read), R.disabled = t.get(r) !== "" || t.get(a), t.set_text(B, m), t.set_text(ee, h), t.set_attribute(H, "title", t.get(r)), t.set_text(U, g), t.set_value(W, t.get(n).prefs.daily_mb), W.disabled = t.get(r) !== "" || t.get(a);
			}, [
				() => t.get(n).host ?? c("bridges.no_address"),
				() => t.get(n).configured ? w(t.get(n)) : "",
				() => T(t.get(n)),
				() => c("bridges.enabled"),
				() => c("bridges.head_read"),
				() => c("bridges.full_read"),
				() => c("bridges.full_read_hint"),
				() => c("bridges.daily_mb")
			]), t.delegated("change", A, (e) => void x(t.get(n), { enabled: e.currentTarget.checked })), t.delegated("change", P, (e) => void x(t.get(n), { head_read: e.currentTarget.checked })), t.delegated("change", R, (e) => void x(t.get(n), { full_read: e.currentTarget.checked })), t.delegated("change", W, (e) => D(t.get(n), e)), t.append(e, o);
		}), t.reset(a);
		var o = t.sibling(a, 2), s = t.only_child(o, !0);
		t.template_effect((e) => t.set_text(s, e), [() => c("bridges.footnote")]), t.append(e, n);
	}, ee = (e) => {
		var n = ne(), r = t.only_child(n, !0);
		t.template_effect(() => t.set_text(r, "—")), t.append(e, n);
	};
	t.if(R, (e) => {
		t.get(p) ? e(z) : t.get(d) ? e(B, 1) : t.get(l) === null ? e(ee, -1) : e(V, 2);
	}), t.reset(A), t.template_effect((e, n, r) => {
		t.set_attribute(M, "href", e), t.set_text(N, n), t.set_text(F, r);
	}, [
		() => U(),
		() => c("details.back"),
		() => c("bridges.title")
	]), t.append(e, A), t.pop();
}
t.delegate(["click", "change"]);
// src/file-groups.svelte
var fe = t.from_html("<div class=\"pair svelte-od3xcs\"><dt class=\"svelte-od3xcs\"> </dt> <dd> </dd></div>"), pe = t.from_html("<span class=\"note svelte-od3xcs\"> </span>"), me = t.from_html("<div class=\"pair svelte-od3xcs\"><dt class=\"svelte-od3xcs\"> </dt> <dd> <!></dd></div>"), he = t.from_html("<div><section class=\"svelte-od3xcs\"><h3 class=\"svelte-od3xcs\"> </h3> <dl class=\"svelte-od3xcs\"></dl></section> <section class=\"svelte-od3xcs\"><h3 class=\"svelte-od3xcs\"> </h3> <dl class=\"svelte-od3xcs\"></dl></section> <section class=\"svelte-od3xcs\"><h3 class=\"svelte-od3xcs\"> </h3> <dl class=\"svelte-od3xcs\"></dl></section> <section class=\"svelte-od3xcs\"><h3 class=\"svelte-od3xcs\"> </h3> <dl class=\"svelte-od3xcs\"></dl></section></div>"), ge = {
	hash: "svelte-od3xcs",
	code: ".groups.svelte-od3xcs {display:grid;grid-template-columns:minmax(0, 1fr) minmax(0, 1fr);gap:16px 24px;min-width:0;}\n\n	/* Band C stacks the same four groups in a single column. */.groups.stacked.svelte-od3xcs {grid-template-columns:minmax(0, 1fr);gap:12px;}section.svelte-od3xcs {min-width:0;}h3.svelte-od3xcs {margin:0 0 6px;font-size:12px;font-weight:600;letter-spacing:0.04em;text-transform:uppercase;color:var(--pe-quiet);}dl.svelte-od3xcs {margin:0;}.pair.svelte-od3xcs {display:grid;grid-template-columns:minmax(96px, 34%) minmax(0, 1fr);gap:8px;padding:3px 0;border-bottom:1px solid var(--pe-line);font-size:13px;}dt.svelte-od3xcs {color:var(--pe-quiet);}dd.svelte-od3xcs {margin:0;min-width:0;overflow-wrap:anywhere;}.mono.svelte-od3xcs {font-family:var(--pe-mono);font-size:12px;}.selectable.svelte-od3xcs {user-select:text;}.absent.svelte-od3xcs {color:var(--pe-quiet);font-style:italic;}.note.svelte-od3xcs {display:block;color:var(--pe-quiet);font-size:12px;}"
};
function _e(e, n) {
	t.push(n, !0), t.append_styles(e, ge);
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
	var v = he();
	let w;
	var T = t.child(v), D = t.child(T), O = t.only_child(D, !0), k = t.sibling(D, 2);
	t.each(k, 21, () => t.get(c), (e) => e.label, (e, n) => {
		var r = fe(), i = t.child(r), a = t.only_child(i, !0), o = t.sibling(i, 2);
		let s;
		var c = t.only_child(o, !0);
		t.reset(r), t.template_effect(() => {
			t.set_text(a, t.get(n).label), t.set_attribute(o, "title", t.get(n).title ?? ""), s = t.set_class(o, 1, "svelte-od3xcs", null, s, {
				mono: t.get(n).mono,
				selectable: t.get(n).selectable,
				absent: t.get(n).absent
			}), t.set_text(c, t.get(n).value);
		}), t.append(e, r);
	}), t.reset(k), t.reset(T);
	var A = t.sibling(T, 2), j = t.child(A), M = t.only_child(j, !0), N = t.sibling(j, 2);
	t.each(N, 21, () => t.get(l), (e) => e.label, (e, n) => {
		var r = fe(), i = t.child(r), a = t.only_child(i, !0), o = t.sibling(i, 2);
		let s;
		var c = t.only_child(o, !0);
		t.reset(r), t.template_effect(() => {
			t.set_text(a, t.get(n).label), t.set_attribute(o, "title", t.get(n).title ?? ""), s = t.set_class(o, 1, "svelte-od3xcs", null, s, { absent: t.get(n).absent }), t.set_text(c, t.get(n).value);
		}), t.append(e, r);
	}), t.reset(N), t.reset(A);
	var P = t.sibling(A, 2), F = t.child(P), I = t.only_child(F, !0), L = t.sibling(F, 2);
	t.each(L, 21, () => t.get(u), (e) => e.label, (e, n) => {
		var r = me(), i = t.child(r), a = t.only_child(i, !0), o = t.sibling(i, 2);
		let s;
		var c = t.child(o), l = t.sibling(c), u = (e) => {
			var r = pe(), i = t.only_child(r, !0);
			t.template_effect(() => t.set_text(i, t.get(n).note)), t.append(e, r);
		};
		t.if(l, (e) => {
			t.get(n).note && e(u);
		}), t.reset(o), t.reset(r), t.template_effect(() => {
			t.set_text(a, t.get(n).label), t.set_attribute(o, "title", t.get(n).title ?? ""), s = t.set_class(o, 1, "svelte-od3xcs", null, s, { absent: t.get(n).absent }), t.set_text(c, `${t.get(n).value ?? ""} `);
		}), t.append(e, r);
	}), t.reset(L), t.reset(P);
	var R = t.sibling(P, 2), z = t.child(R), B = t.only_child(z, !0), V = t.sibling(z, 2);
	t.each(V, 21, () => t.get(h), (e) => e.label, (e, n) => {
		var r = fe(), i = t.child(r), a = t.only_child(i, !0), o = t.sibling(i, 2);
		let s;
		var c = t.only_child(o, !0);
		t.reset(r), t.template_effect(() => {
			t.set_text(a, t.get(n).label), t.set_attribute(o, "title", t.get(n).title ?? ""), s = t.set_class(o, 1, "svelte-od3xcs", null, s, {
				mono: t.get(n).mono,
				selectable: t.get(n).selectable,
				absent: t.get(n).absent
			}), t.set_text(c, t.get(n).value);
		}), t.append(e, r);
	}), t.reset(V), t.reset(R), t.reset(v), t.template_effect((e, n, i, a) => {
		w = t.set_class(v, 1, "groups svelte-od3xcs", null, w, { stacked: r() }), t.set_text(O, e), t.set_text(M, n), t.set_text(I, i), t.set_text(B, a);
	}, [
		() => i("group.file"),
		() => i("group.slicer"),
		() => i("group.summary"),
		() => i("group.enrichment")
	]), t.append(e, v), t.pop();
}
// src/history-grid.svelte
var ve = t.from_html("<span class=\"count svelte-c22e38\"> </span>"), ye = t.from_html("<header class=\"head svelte-c22e38\"><h2 class=\"svelte-c22e38\"> </h2> <!></header>"), be = t.from_html("<p class=\"empty svelte-c22e38\"> </p>"), xe = t.from_html("<tr><td class=\"pe-mono svelte-c22e38\"> </td><td class=\"pe-mono svelte-c22e38\"> </td><td class=\"svelte-c22e38\"> </td><td class=\"svelte-c22e38\"> </td><td class=\"pe-mono selectable svelte-c22e38\"> </td></tr>"), Se = t.from_html("<table class=\"svelte-c22e38\"><thead><tr><th scope=\"col\" class=\"svelte-c22e38\"> </th><th scope=\"col\" class=\"svelte-c22e38\"> </th><th scope=\"col\" class=\"svelte-c22e38\"> </th><th scope=\"col\" class=\"svelte-c22e38\"> </th><th scope=\"col\" class=\"svelte-c22e38\"> </th></tr></thead><tbody></tbody></table>"), q = t.from_html("<section class=\"history svelte-c22e38\"><!> <!></section>"), Ce = {
	hash: "svelte-c22e38",
	code: ".history.svelte-c22e38 {margin-top:16px;min-width:0;}.head.svelte-c22e38 {display:flex;align-items:baseline;justify-content:space-between;gap:12px;margin-bottom:6px;}h2.svelte-c22e38 {margin:0;font-size:13px;font-weight:600;letter-spacing:0.04em;text-transform:uppercase;color:var(--pe-quiet);}.count.svelte-c22e38 {font-size:12px;color:var(--pe-quiet);}.empty.svelte-c22e38 {margin:0;color:var(--pe-quiet);}table.svelte-c22e38 {width:100%;border-collapse:collapse;table-layout:fixed;font-size:13px;}th.svelte-c22e38 {padding:4px 8px 4px 0;border-bottom:1px solid var(--pe-line);color:var(--pe-quiet);font-weight:500;text-align:left;}td.svelte-c22e38 {padding:4px 8px 4px 0;border-bottom:1px solid var(--pe-line);\n		/* At the live pane's width the columns truncate rather than introducing a scrollbar. */overflow:hidden;text-overflow:ellipsis;white-space:nowrap;}.selectable.svelte-c22e38 {user-select:text;}"
};
function we(e, n) {
	t.push(n, !0), t.append_styles(e, Ce);
	let r = t.prop(n, "heading", 3, !0), i = s().t, a = t.derived(() => [...n.history].sort((e, t) => Date.parse(t.started) - Date.parse(e.started))), o = (e) => {
		switch (e) {
			case "finished": return i("outcome.finished");
			case "failed": return i("outcome.failed");
			case "cancelled": return i("outcome.cancelled");
			default: return i("outcome.unknown");
		}
	};
	var c = q(), l = t.child(c), u = (e) => {
		var n = ye(), r = t.child(n), o = t.only_child(r, !0), s = t.sibling(r, 2), c = (e) => {
			var n = ve(), r = t.only_child(n, !0);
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
		var n = be(), r = t.only_child(n, !0);
		t.template_effect((e) => t.set_text(r, e), [() => i("history.empty")]), t.append(e, n);
	}, p = (e) => {
		var n = Se(), r = t.child(n), s = t.child(r), c = t.child(s), l = t.only_child(c, !0), u = t.sibling(c), d = t.only_child(u, !0), f = t.sibling(u), p = t.only_child(f, !0), h = t.sibling(f), _ = t.only_child(h, !0), v = t.sibling(h), y = t.only_child(v, !0);
		t.reset(s), t.reset(r);
		var b = t.sibling(r);
		t.each(b, 21, () => t.get(a), (e) => e.job_id, (e, n) => {
			var r = xe(), i = t.child(r), a = t.only_child(i, !0), s = t.sibling(i), c = t.only_child(s, !0), l = t.sibling(s), u = t.only_child(l, !0), d = t.sibling(l), f = t.only_child(d, !0), p = t.sibling(d), h = t.only_child(p, !0);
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
var Te = (e, t, n) => {
	switch (t) {
		case "not-permitted": return e("reason.not_permitted");
		case "grant-missing": return e("reason.grant_missing");
		case "not-connected": return e("reason.not_connected");
		case "printer-not-ready": return e("reason.printer_busy", { state: n === "" ? e("reason.no_state") : n });
		case "not-a-print-job": return e("reason.not_a_job");
		default: return "";
	}
}, J = t.from_html("<p class=\"body svelte-116nuv0\"> </p> <p class=\"body svelte-116nuv0\"> </p>", 1), Ee = t.from_html("<p class=\"body svelte-116nuv0\"> </p>"), De = t.from_html("<span class=\"marker svelte-116nuv0\"> </span>"), Y = t.from_html("<tr><th scope=\"row\" class=\"pe-mono svelte-116nuv0\"> </th><td class=\"pe-mono svelte-116nuv0\"> <!></td></tr>"), Oe = t.from_html("<details class=\"section svelte-116nuv0\"><summary class=\"svelte-116nuv0\"><span class=\"title svelte-116nuv0\"> </span> <span class=\"keys svelte-116nuv0\"> </span></summary> <table class=\"svelte-116nuv0\"><tbody></tbody></table></details>"), ke = t.from_html("<!> <!> <!>", 1), Ae = t.from_html("<section class=\"slicer svelte-116nuv0\"><header class=\"head svelte-116nuv0\"><h2 class=\"svelte-116nuv0\"> </h2> <span class=\"count svelte-116nuv0\"> </span></header> <!></section>"), je = {
	hash: "svelte-116nuv0",
	code: ".slicer.svelte-116nuv0 {margin-top:16px;min-width:0;}.head.svelte-116nuv0 {display:flex;align-items:baseline;justify-content:space-between;gap:16px;padding-bottom:6px;border-bottom:1px solid var(--pe-line);}h2.svelte-116nuv0 {margin:0;font-size:13px;font-weight:600;letter-spacing:0.04em;text-transform:uppercase;color:var(--pe-quiet);}.count.svelte-116nuv0 {font-size:12px;color:var(--pe-quiet);text-align:right;}.body.svelte-116nuv0 {margin:10px 0 0;max-width:78ch;}.section.svelte-116nuv0 {border-bottom:1px solid var(--pe-line);}summary.svelte-116nuv0 {display:flex;align-items:baseline;justify-content:space-between;gap:16px;padding:8px 0;cursor:pointer;}summary.svelte-116nuv0:hover {background:var(--pe-hover);}.title.svelte-116nuv0 {font-weight:600;}.keys.svelte-116nuv0 {font-size:12px;color:var(--pe-quiet);}table.svelte-116nuv0 {width:100%;border-collapse:collapse;margin:0 0 8px;font-size:12px;table-layout:fixed;}th.svelte-116nuv0,\n	td.svelte-116nuv0 {padding:2px 8px 2px 0;border-top:1px solid var(--pe-line);text-align:left;vertical-align:top;overflow-wrap:anywhere;}th.svelte-116nuv0 {width:45%;font-weight:400;color:var(--pe-quiet);}.marker.svelte-116nuv0 {margin-left:8px;color:var(--pe-quiet);font-style:italic;}"
};
function X(e, n) {
	t.push(n, !0), t.append_styles(e, je);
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
	var f = Ae(), p = t.child(f), m = t.child(p), h = t.only_child(m, !0), _ = t.sibling(m, 2), v = t.only_child(_, !0);
	t.reset(p);
	var y = t.sibling(p, 2), S = (e) => {
		var n = J(), i = t.first_child(n), a = t.only_child(i, !0), o = t.sibling(i, 2), s = t.only_child(o, !0);
		t.template_effect((e) => {
			t.set_text(a, t.get(u)), t.set_text(s, e);
		}, [() => r("slicer.none_note")]), t.append(e, n);
	}, C = (e) => {
		var n = J(), i = t.first_child(n), a = t.only_child(i, !0), o = t.sibling(i, 2), s = t.only_child(o, !0);
		t.template_effect((e) => {
			t.set_text(a, e), t.set_text(s, t.get(u));
		}, [() => r("slicer.failed_body")]), t.append(e, n);
	}, E = (e) => {
		var i = ke(), a = t.first_child(i), s = (e) => {
			var i = Ee(), a = t.only_child(i, !0);
			t.template_effect((e) => t.set_text(a, e), [() => r("slicer.head_note", { count: x(n.slicer.keys) })]), t.append(e, i);
		};
		t.if(a, (e) => {
			n.slicer.state === "head" && e(s);
		});
		var l = t.sibling(a, 2);
		t.each(l, 17, () => t.get(o), (e) => e.name, (e, n) => {
			var i = Oe(), a = t.child(i), o = t.child(a), s = t.only_child(o, !0), c = t.sibling(o, 2), l = t.only_child(c, !0);
			t.reset(a);
			var u = t.sibling(a, 2), f = t.child(u);
			t.each(f, 21, () => t.get(n).rows, ([e, t]) => e, (e, n) => {
				var r = t.derived(() => t.to_array(t.get(n), 2));
				let i = () => t.get(r)[0], a = () => t.get(r)[1];
				var o = Y(), s = t.child(o), c = t.only_child(s, !0), l = t.sibling(s), u = t.child(l, !0), f = t.sibling(u), p = (e) => {
					var n = De(), r = t.only_child(n, !0);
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
			var n = Oe(), i = t.child(n), a = t.child(i), o = t.only_child(a, !0), s = t.sibling(a, 2), l = t.only_child(s, !0);
			t.reset(i);
			var u = t.sibling(i, 2), f = t.child(u);
			t.each(f, 21, () => t.get(c), ([e, t]) => e, (e, n) => {
				var r = t.derived(() => t.to_array(t.get(n), 2));
				let i = () => t.get(r)[0], a = () => t.get(r)[1];
				var o = Y(), s = t.child(o), c = t.only_child(s, !0), l = t.sibling(s), u = t.child(l, !0), f = t.sibling(u), p = (e) => {
					var n = De(), r = t.only_child(n, !0);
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
var Me = t.from_html("<p class=\"quiet svelte-ll8om5\"> </p>"), Ne = t.from_html("<p class=\"svelte-ll8om5\"> </p>"), Pe = t.from_html("<p class=\"result svelte-ll8om5\"> </p>"), Fe = t.from_html("<p class=\"what svelte-ll8om5\"> </p>"), Ie = t.from_html("<p class=\"name svelte-ll8om5\"> </p> <p class=\"on svelte-ll8om5\"> </p> <!>", 1), Le = t.from_html("<button type=\"button\" class=\"primary svelte-ll8om5\"> </button>"), Re = t.from_html("<button type=\"button\" class=\"svelte-ll8om5\"> </button> <button type=\"button\" class=\"primary svelte-ll8om5\"> </button>", 1), ze = t.from_html("<dialog aria-labelledby=\"start-print-title\" class=\"svelte-ll8om5\"><h2 id=\"start-print-title\" class=\"svelte-ll8om5\"> </h2> <!> <div class=\"buttons svelte-ll8om5\"><!></div></dialog>"), Be = {
	hash: "svelte-ll8om5",
	code: "dialog.svelte-ll8om5 {width:min(460px, calc(100vw - 32px));padding:20px;border:1px solid var(--pe-line);border-radius:8px;background:var(--pe-panel);color:var(--pe-ink);font-family:var(--font-sans, ui-sans-serif, system-ui, sans-serif);font-size:14px;line-height:1.5;}dialog.svelte-ll8om5::backdrop {background:rgb(0 0 0 / 40%);}h2.svelte-ll8om5 {margin:0 0 12px;font-size:16px;}p.svelte-ll8om5 {margin:0 0 6px;}.name.svelte-ll8om5 {font-weight:600;overflow-wrap:anywhere;}.on.svelte-ll8om5 {color:var(--pe-quiet);}.what.svelte-ll8om5,\n	.result.svelte-ll8om5 {margin-top:12px;}.quiet.svelte-ll8om5 {color:var(--pe-quiet);}.buttons.svelte-ll8om5 {display:flex;justify-content:flex-end;gap:8px;margin-top:18px;}button.svelte-ll8om5 {padding:7px 14px;border:1px solid var(--pe-line-strong);border-radius:6px;background:var(--pe-panel);color:var(--pe-ink);font:inherit;cursor:pointer;}button.svelte-ll8om5:disabled {color:var(--pe-off);cursor:not-allowed;}.primary.svelte-ll8om5 {border-color:var(--pe-accent);background:var(--pe-accent);color:var(--pe-accent-ink);font-weight:600;}.primary.svelte-ll8om5:disabled {border-color:var(--pe-line);background:var(--pe-sunken);color:var(--pe-off);}"
};
function Ve(e, n) {
	t.push(n, !0), t.append_styles(e, Be);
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
	var M = ze(), N = t.child(M), P = t.only_child(N, !0), F = t.sibling(N, 2), I = (e) => {
		var n = Me(), r = t.only_child(n, !0);
		t.template_effect((e) => t.set_text(r, e), [() => l("dialog.loading")]), t.append(e, n);
	}, L = (e) => {
		var n = Ne(), r = t.only_child(n, !0);
		t.template_effect((e) => t.set_text(r, e), [() => l("dialog.unreadable")]), t.append(e, n);
	}, R = (e) => {
		var n = Ie(), r = t.first_child(n), i = t.only_child(r, !0), o = t.sibling(r, 2), s = t.only_child(o, !0), c = t.sibling(o, 2), u = (e) => {
			var n = Pe(), r = t.only_child(n, !0);
			t.template_effect(() => t.set_text(r, t.get(v))), t.append(e, n);
		}, d = (e) => {
			var n = Pe(), r = t.only_child(n, !0);
			t.template_effect((e) => t.set_text(r, e), [() => l("dialog.refused", { state: a() || l("dialog.no_state") })]), t.append(e, n);
		}, f = (e) => {
			var n = Fe(), r = t.only_child(n, !0);
			t.template_effect((e) => t.set_text(r, e), [() => l("dialog.estimate", { duration: m(t.get(A)) })]), t.append(e, n);
		}, p = (e) => {
			var n = Fe(), r = t.only_child(n, !0);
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
	var z = t.sibling(F, 2), B = t.child(z), V = (e) => {
		var n = Le(), r = t.only_child(n, !0);
		t.template_effect((e) => t.set_text(r, e), [() => l("dialog.close")]), t.delegated("click", n, x), t.append(e, n);
	}, ee = (e) => {
		var n = Re(), r = t.first_child(n), i = t.only_child(r, !0);
		t.bind_this(r, (e) => t.set(p, e), () => t.get(p));
		var a = t.sibling(r, 2), o = t.only_child(a, !0);
		t.template_effect((e, n) => {
			r.disabled = t.get(h) === "sending", t.set_text(i, e), a.disabled = t.get(h) === "sending" || t.get(h) === "loading" || t.get(_) || !t.get(j), t.set_text(o, n);
		}, [() => l("dialog.cancel"), () => t.get(h) === "sending" ? l("dialog.sending") : l("dialog.confirm")]), t.delegated("click", r, S), t.delegated("click", a, () => void T()), t.append(e, n);
	};
	t.if(B, (e) => {
		t.get(h) === "result" ? e(V) : e(ee, -1);
	}), t.reset(z), t.reset(M), t.bind_this(M, (e) => t.set(d, e), () => t.get(d)), t.template_effect((e) => t.set_text(P, e), [() => l("dialog.title")]), t.event("cancel", M, C), t.delegated("click", M, w), t.append(e, M), t.pop();
}
t.delegate(["click"]);
// src/thumbnail.svelte
var He = t.from_html("<img alt=\"\" decoding=\"async\" loading=\"lazy\" class=\"svelte-by6cmj\"/>"), Ue = t.from_html("<span class=\"glyph svelte-by6cmj\" aria-hidden=\"true\">▭</span>"), We = t.from_html("<span class=\"pending\" aria-hidden=\"true\"></span>"), Z = t.from_html("<span class=\"word svelte-by6cmj\"> </span>"), Ge = t.from_html("<p class=\"caption svelte-by6cmj\"> </p>"), Ke = t.from_html("<div><!></div> <!>", 1), qe = {
	hash: "svelte-by6cmj",
	code: ".thumb.svelte-by6cmj {display:flex;align-items:center;justify-content:center;overflow:hidden;border:1px solid var(--pe-line);border-radius:6px;background:var(--pe-sunken);color:var(--pe-quiet);}\n\n	/* The three sizes ui §3.6, §3.3 and §4.2 name, and no fourth. */.thumb--icon.svelte-by6cmj {width:48px;height:32px;border-radius:4px;}.thumb--live.svelte-by6cmj {width:240px;min-height:133px;}.thumb--wide.svelte-by6cmj {width:320px;min-height:177px;}img.svelte-by6cmj {display:block;width:100%;height:auto;}.thumb--icon.svelte-by6cmj img:where(.svelte-by6cmj) {width:100%;height:100%;object-fit:contain;}.glyph.svelte-by6cmj {font-size:16px;line-height:1;color:var(--pe-off);}.word.svelte-by6cmj {padding:8px 12px;text-align:center;font-size:12px;}.thumb--wide.svelte-by6cmj .word:where(.svelte-by6cmj) {font-size:13px;}.caption.svelte-by6cmj {margin:6px 0 0;color:var(--pe-quiet);font-size:12px;}"
};
function Je(e, r) {
	t.push(r, !0), t.append_styles(e, qe);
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
	var S = Ke(), C = t.first_child(S);
	let w;
	var T = t.child(C), E = (e) => {
		var n = He();
		t.template_effect(() => t.set_attribute(n, "src", t.get(m))), t.append(e, n);
	}, D = (e) => {
		var n = Ue();
		t.append(e, n);
	}, O = (e) => {
		var n = We();
		t.append(e, n);
	}, k = (e) => {
		var n = Z(), r = t.only_child(n, !0);
		t.template_effect(() => t.set_text(r, t.get(b))), t.append(e, n);
	};
	t.if(T, (e) => {
		t.get(p) === "shown" ? e(E) : a() === "icon" ? e(D, 1) : t.get(p) === "pending" ? e(O, 2) : e(k, -1);
	}), t.reset(C);
	var A = t.sibling(C, 2), j = (e) => {
		var n = Ge(), r = t.only_child(n, !0);
		t.template_effect(() => t.set_text(r, t.get(x))), t.append(e, n);
	};
	t.if(A, (e) => {
		a() === "wide" && t.get(p) !== "pending" && e(j);
	}), t.template_effect(() => w = t.set_class(C, 1, `thumb thumb--${a() ?? ""}`, "svelte-by6cmj", w, { "thumb--absent": t.get(p) === "none" })), t.append(e, S), t.pop();
}
// src/details.svelte
var Ye = t.from_html("<div class=\"block svelte-da7ea9\"><p class=\"lead svelte-da7ea9\"> </p> <p> </p></div>"), Xe = t.from_html("<div class=\"block svelte-da7ea9\"><p class=\"lead svelte-da7ea9\"> </p> <button type=\"button\" class=\"retry svelte-da7ea9\"> </button></div>"), Ze = t.from_html("<p class=\"quiet svelte-da7ea9\"> </p>"), Qe = t.from_html("<p class=\"summary svelte-da7ea9\"> </p>"), $e = t.from_html("<p class=\"state svelte-da7ea9\"> </p>"), et = t.from_html("<span class=\"why svelte-da7ea9\"> </span>"), tt = t.from_html("<section class=\"identity svelte-da7ea9\"><!> <div class=\"about svelte-da7ea9\"><h1 class=\"svelte-da7ea9\"> </h1> <p class=\"folder svelte-da7ea9\"> </p> <!> <!> <div class=\"start svelte-da7ea9\"><button type=\"button\" class=\"primary svelte-da7ea9\"> </button> <!></div></div></section> <!> <!> <!>", 1), nt = t.from_html("<div class=\"details svelte-da7ea9\"><a class=\"back svelte-da7ea9\"> </a> <!></div> <!>", 1), rt = {
	hash: "svelte-da7ea9",
	code: ".details.svelte-da7ea9 {display:flex;flex-direction:column;gap:14px;padding:4px 0 24px;max-width:1180px;}.back.svelte-da7ea9 {align-self:flex-start;color:var(--pe-accent);font-size:13px;text-decoration:none;}.back.svelte-da7ea9:hover {text-decoration:underline;}.identity.svelte-da7ea9 {display:flex;align-items:flex-start;gap:20px;flex-wrap:wrap;padding-bottom:12px;border-bottom:1px solid var(--pe-line);}.about.svelte-da7ea9 {flex:1 1 320px;min-width:0;}h1.svelte-da7ea9 {margin:0 0 4px;font-size:18px;line-height:1.3;overflow-wrap:anywhere;}.folder.svelte-da7ea9 {margin:0 0 6px;color:var(--pe-quiet);font-family:var(--pe-mono);font-size:12px;overflow-wrap:anywhere;}.summary.svelte-da7ea9 {margin:0 0 6px;}.state.svelte-da7ea9 {margin:0 0 12px;color:var(--pe-quiet);font-size:13px;}.start.svelte-da7ea9 {display:flex;align-items:center;gap:10px;flex-wrap:wrap;}.primary.svelte-da7ea9 {padding:6px 14px;border:1px solid var(--pe-accent);border-radius:6px;background:var(--pe-accent);color:var(--pe-accent-ink);font:inherit;font-weight:600;cursor:pointer;}.primary.svelte-da7ea9:disabled {border-color:var(--pe-line);background:var(--pe-sunken);color:var(--pe-off);cursor:not-allowed;}.why.svelte-da7ea9 {color:var(--pe-quiet);font-size:12px;}.block.svelte-da7ea9 {padding:32px 0;}.lead.svelte-da7ea9 {font-size:15px;font-weight:600;}.retry.svelte-da7ea9 {padding:6px 12px;border:1px solid var(--pe-line-strong);border-radius:6px;background:var(--pe-panel);color:var(--pe-ink);font:inherit;cursor:pointer;}.quiet.svelte-da7ea9 {color:var(--pe-quiet);}"
};
function it(e, n) {
	t.push(n, !0), t.append_styles(e, rt);
	let r = s(), i = u(r), a = r.t, o = t.state(null), c = t.state(null), l = t.state(!1), d = t.state(!1), f = t.state(!1), p = t.state(!0), h = t.state(!1), g = t.state(""), v = t.derived(() => n.params.get("path") ?? ""), y = t.derived(U), b = async () => {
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
	]) : ""), E = t.derived(() => t.get(o) === null ? "" : Te(a, t.get(o).printable.reason, t.get(o).file.printer_model ?? "")), D = (e) => {
		t.set(h, !1), e === "sent" && (C(), b());
	};
	var k = nt(), A = t.first_child(k), j = t.child(A), M = t.only_child(j, !0), N = t.sibling(j, 2), P = (e) => {
		var n = Ye(), r = t.child(n), i = t.only_child(r, !0), o = t.sibling(r, 2), s = t.only_child(o, !0);
		t.reset(n), t.template_effect((e, n) => {
			t.set_text(i, e), t.set_text(s, n);
		}, [() => a("details.not_found"), () => a("details.not_found_note")]), t.append(e, n);
	}, F = (e) => {
		var n = Xe(), r = t.child(n), i = t.only_child(r, !0), o = t.sibling(r, 2), s = t.only_child(o, !0);
		t.reset(n), t.template_effect((e, n) => {
			t.set_text(i, e), t.set_text(s, n);
		}, [() => a("details.unreadable"), () => a("state.error.retry")]), t.delegated("click", o, () => void b()), t.append(e, n);
	}, I = (e) => {
		var n = Ze(), r = t.only_child(n, !0);
		t.template_effect((e) => t.set_text(r, e), [() => a("details.loading")]), t.append(e, n);
	}, L = (e) => {
		var n = tt(), r = t.first_child(n), i = t.child(r);
		Je(i, {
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
			var n = Qe(), r = t.only_child(n, !0);
			t.template_effect(() => t.set_text(r, t.get(T))), t.append(e, n);
		};
		t.if(f, (e) => {
			t.get(T) !== "" && e(p);
		});
		var m = t.sibling(f, 2), g = (e) => {
			var n = $e(), r = t.only_child(n, !0);
			t.template_effect(() => t.set_text(r, t.get(w))), t.append(e, n);
		};
		t.if(m, (e) => {
			t.get(w) !== "" && e(g);
		});
		var _ = t.sibling(m, 2), v = t.child(_), y = t.only_child(v, !0), b = t.sibling(v, 2), x = (e) => {
			var n = et(), r = t.only_child(n, !0);
			t.template_effect(() => t.set_text(r, t.get(E))), t.append(e, n);
		};
		t.if(b, (e) => {
			!t.get(o).printable.allowed && t.get(E) !== "" && e(x);
		}), t.reset(_), t.reset(s), t.reset(r);
		var S = t.sibling(r, 2);
		_e(S, { get file() {
			return t.get(o).file;
		} });
		var C = t.sibling(S, 2);
		X(C, {
			get file() {
				return t.get(o).file;
			},
			get slicer() {
				return t.get(o).slicer;
			}
		}), we(t.sibling(C, 2), { get history() {
			return t.get(o).history;
		} }), t.template_effect((e) => {
			t.set_text(l, t.get(o).file.display_name), t.set_text(d, t.get(o).file.folder), v.disabled = !t.get(o).printable.allowed, t.set_attribute(v, "title", t.get(E)), t.set_text(y, e);
		}, [() => a("row.start_print")]), t.delegated("click", v, () => {
			t.set(h, !0);
		}), t.append(e, n);
	};
	t.if(N, (e) => {
		t.get(d) ? e(P) : t.get(f) ? e(F, 1) : t.get(p) && t.get(o) === null ? e(I, 2) : t.get(o) !== null && e(L, 3);
	}), t.reset(A);
	var R = t.sibling(A, 2), z = (e) => {
		{
			let n = t.derived(() => t.get(c)?.state ?? "");
			Ve(e, {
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
	t.if(R, (e) => {
		t.get(h) && t.get(o) !== null && e(z);
	}), t.template_effect((e) => {
		t.set_attribute(j, "href", t.get(y)), t.set_text(M, e);
	}, [() => a("details.back")]), t.append(e, k), t.pop();
}
t.delegate(["click"]);
// src/pager.svelte
var at = t.from_html("<span class=\"gap svelte-1xm0qze\" aria-hidden=\"true\">…</span>"), ot = t.from_html("<span class=\"current svelte-1xm0qze\" aria-current=\"page\"> </span>"), Q = t.from_html("<a class=\"page svelte-1xm0qze\"> </a>"), st = t.from_html("<div class=\"pager svelte-1xm0qze\"><button type=\"button\" class=\"step svelte-1xm0qze\"><span aria-hidden=\"true\">‹</span></button> <!> <button type=\"button\" class=\"step svelte-1xm0qze\"><span aria-hidden=\"true\">›</span></button></div>"), ct = {
	hash: "svelte-1xm0qze",
	code: ".pager.svelte-1xm0qze {display:flex;align-items:center;justify-content:flex-end;gap:4px;padding:10px 0 2px;}.step.svelte-1xm0qze,\n	.page.svelte-1xm0qze,\n	.current.svelte-1xm0qze {display:inline-flex;align-items:center;justify-content:center;min-width:30px;height:30px;padding:0 6px;border:1px solid var(--pe-line);border-radius:4px;background:var(--pe-panel);color:var(--pe-ink);font:inherit;font-variant-numeric:tabular-nums;}.step.svelte-1xm0qze {cursor:pointer;}.step.svelte-1xm0qze:disabled {color:var(--pe-off);cursor:not-allowed;}.page.svelte-1xm0qze {text-decoration:none;}.page.svelte-1xm0qze:hover {background:var(--pe-hover);}.current.svelte-1xm0qze {border-color:var(--pe-accent);background:var(--pe-accent);color:var(--pe-accent-ink);font-weight:600;}.gap.svelte-1xm0qze {padding:0 2px;color:var(--pe-quiet);}"
};
function lt(e, n) {
	t.push(n, !0), t.append_styles(e, ct);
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
		var a = st(), o = t.child(a), s = t.sibling(o, 2);
		t.each(s, 19, () => t.get(i), (e, t) => String(e) + String(t), (e, i) => {
			var a = t.comment(), o = t.first_child(a), s = (e) => {
				var n = at();
				t.append(e, n);
			}, c = (e) => {
				var n = ot(), r = t.only_child(n, !0);
				t.template_effect(() => t.set_text(r, t.get(i))), t.append(e, n);
			}, l = (e) => {
				var a = Q(), o = t.only_child(a, !0);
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
var ut = t.from_html("<button type=\"button\" class=\"clear svelte-w5nxb1\">✕</button>"), dt = t.from_html("<label class=\"svelte-w5nxb1\"><input type=\"checkbox\"/> <span> </span> <span class=\"tally svelte-w5nxb1\"> </span></label>"), ft = t.from_html("<details class=\"menu svelte-w5nxb1\"><summary> <span class=\"caret svelte-w5nxb1\" aria-hidden=\"true\">▾</span></summary> <div class=\"panel svelte-w5nxb1\"><button type=\"button\" class=\"any svelte-w5nxb1\"> </button> <!></div></details>"), pt = t.from_html("<span class=\"unmatched svelte-w5nxb1\"> </span>"), mt = t.from_html("<span class=\"tier svelte-w5nxb1\"> </span>"), ht = t.from_html("<p class=\"pe-note\"> </p>"), gt = t.from_html("<div class=\"block svelte-w5nxb1\"><p class=\"lead svelte-w5nxb1\"> </p> <button type=\"button\" class=\"retry svelte-w5nxb1\"> </button></div>"), _t = t.from_html("<div class=\"block svelte-w5nxb1\"><p class=\"lead svelte-w5nxb1\"> </p></div>"), vt = t.from_html("<div class=\"block svelte-w5nxb1\"><p class=\"lead svelte-w5nxb1\"> </p> <p class=\"svelte-w5nxb1\"> </p></div>"), yt = t.from_html("<div class=\"block svelte-w5nxb1\"><p class=\"lead svelte-w5nxb1\"> </p> <p class=\"svelte-w5nxb1\"> </p> <div class=\"bar svelte-w5nxb1\" role=\"progressbar\"><span class=\"svelte-w5nxb1\"></span></div></div>"), bt = t.from_html("<p class=\"quiet svelte-w5nxb1\"> </p>"), xt = t.from_html("<div class=\"block svelte-w5nxb1\"><p class=\"lead svelte-w5nxb1\"> </p> <p class=\"svelte-w5nxb1\"> </p> <!></div>"), St = t.from_html("<label class=\"svelte-w5nxb1\"><input type=\"checkbox\"/> <span> </span></label>"), Ct = t.from_html("<tr class=\"placeholder svelte-w5nxb1\"><td colspan=\"8\" class=\"svelte-w5nxb1\"></td></tr>"), wt = t.from_html("<span class=\"why svelte-w5nxb1\"> </span>"), Tt = t.from_html("<tr><td class=\"icon svelte-w5nxb1\"><!></td><td class=\"filename svelte-w5nxb1\"><span class=\"name svelte-w5nxb1\"> </span> <span class=\"folder svelte-w5nxb1\"> </span></td><td class=\"svelte-w5nxb1\"> </td><td class=\"svelte-w5nxb1\"> </td><td class=\"svelte-w5nxb1\"> </td><td class=\"right svelte-w5nxb1\"> </td><td class=\"right svelte-w5nxb1\"> </td><td class=\"actions svelte-w5nxb1\"><button type=\"button\" class=\"start svelte-w5nxb1\"> </button> <a class=\"details svelte-w5nxb1\"> </a> <!></td></tr>"), Et = t.from_html("<span class=\"pe-visually-hidden\"> </span>"), Dt = t.from_html("<div class=\"scroll svelte-w5nxb1\"><table class=\"svelte-w5nxb1\"><colgroup><col class=\"col-icon svelte-w5nxb1\"/><col class=\"col-name\"/><col class=\"col-material svelte-w5nxb1\"/><col class=\"col-modified svelte-w5nxb1\"/><col class=\"col-last svelte-w5nxb1\"/><col class=\"col-duration svelte-w5nxb1\"/><col class=\"col-count svelte-w5nxb1\"/><col class=\"col-actions svelte-w5nxb1\"/></colgroup><thead class=\"svelte-w5nxb1\"><tr class=\"headers\"><th scope=\"col\" class=\"svelte-w5nxb1\"><span class=\"pe-visually-hidden\"> </span></th><th scope=\"col\" class=\"svelte-w5nxb1\"><button type=\"button\" class=\"head svelte-w5nxb1\"> <span class=\"mark svelte-w5nxb1\" aria-hidden=\"true\"> </span></button></th><th scope=\"col\" class=\"svelte-w5nxb1\"><button type=\"button\" class=\"head svelte-w5nxb1\"> <span class=\"mark svelte-w5nxb1\" aria-hidden=\"true\"> </span></button></th><th scope=\"col\" class=\"svelte-w5nxb1\"><button type=\"button\" class=\"head svelte-w5nxb1\"> <span class=\"mark svelte-w5nxb1\" aria-hidden=\"true\"> </span></button></th><th scope=\"col\" class=\"svelte-w5nxb1\"><button type=\"button\" class=\"head svelte-w5nxb1\"> <span class=\"mark svelte-w5nxb1\" aria-hidden=\"true\"> </span></button></th><th scope=\"col\" class=\"svelte-w5nxb1\"><button type=\"button\" class=\"head svelte-w5nxb1\"> <span class=\"mark svelte-w5nxb1\" aria-hidden=\"true\"> </span></button></th><th scope=\"col\" class=\"svelte-w5nxb1\"><button type=\"button\" class=\"head svelte-w5nxb1\"> <span class=\"mark svelte-w5nxb1\" aria-hidden=\"true\"> </span></button></th><th scope=\"col\" class=\"svelte-w5nxb1\"><span class=\"plain svelte-w5nxb1\"> </span></th></tr><tr class=\"filters svelte-w5nxb1\"><td class=\"svelte-w5nxb1\"></td><td class=\"svelte-w5nxb1\"></td><td class=\"svelte-w5nxb1\"><details class=\"menu svelte-w5nxb1\"><summary> <span class=\"caret svelte-w5nxb1\" aria-hidden=\"true\">▾</span></summary> <div class=\"panel svelte-w5nxb1\"><button type=\"button\" class=\"any svelte-w5nxb1\"> </button> <!> <label class=\"svelte-w5nxb1\"><input type=\"checkbox\"/> <span> </span></label></div></details></td><td class=\"svelte-w5nxb1\"><select><option> </option><option> </option><option> </option><option> </option><option> </option></select></td><td class=\"svelte-w5nxb1\"><select><option> </option><option> </option><option> </option><option> </option><option> </option><option> </option></select></td><td class=\"svelte-w5nxb1\"><select><option> </option><option> </option><option> </option><option> </option><option> </option><option> </option></select></td><td class=\"svelte-w5nxb1\"><select><option> </option><option> </option><option> </option><option> </option></select></td><td class=\"svelte-w5nxb1\"></td></tr></thead><tbody class=\"svelte-w5nxb1\"><!></tbody></table></div> <!>", 1), Ot = t.from_html("<pre class=\"svelte-w5nxb1\"> </pre> <button type=\"button\" class=\"retry svelte-w5nxb1\"> </button>", 1), $ = t.from_html("<div class=\"grant svelte-w5nxb1\"><p class=\"lead svelte-w5nxb1\"> </p> <p> </p> <!></div>"), kt = t.from_html("<section class=\"grid svelte-w5nxb1\"><div class=\"toprow svelte-w5nxb1\"><a class=\"bridges svelte-w5nxb1\"> </a> <div class=\"search svelte-w5nxb1\"><label class=\"pe-visually-hidden\" for=\"file-search\"> </label> <input id=\"file-search\" type=\"search\" class=\"svelte-w5nxb1\"/> <!></div> <!> <p class=\"counts svelte-w5nxb1\" aria-live=\"polite\"> <!> <!></p></div> <!> <!> <!> <!> <!></section> <!>", 1), At = {
	hash: "svelte-w5nxb1",
	code: ".grid.svelte-w5nxb1 {display:flex;flex-direction:column;min-height:0;min-width:0;}.toprow.svelte-w5nxb1 {display:flex;align-items:center;gap:12px;padding-bottom:10px;}.search.svelte-w5nxb1 {position:relative;display:flex;align-items:center;flex:0 1 420px;min-width:240px;max-width:420px;}.search.svelte-w5nxb1 input:where(.svelte-w5nxb1) {width:100%;height:32px;padding:0 30px 0 10px;border:1px solid var(--pe-line-strong);border-radius:6px;background:var(--pe-panel);color:var(--pe-ink);font:inherit;}.search.svelte-w5nxb1 input:where(.svelte-w5nxb1):disabled {background:var(--pe-sunken);color:var(--pe-off);}.clear.svelte-w5nxb1 {position:absolute;right:4px;width:24px;height:24px;border:0;border-radius:4px;background:none;color:var(--pe-quiet);font-size:13px;cursor:pointer;}.clear.svelte-w5nxb1:hover {background:var(--pe-hover);}.counts.svelte-w5nxb1 {margin:0 0 0 auto;white-space:nowrap;font-variant-numeric:tabular-nums;}.unmatched.svelte-w5nxb1 {display:block;font-size:12px;color:var(--pe-quiet);}\n\n	/* The tier line: which generation is live, and what the deep read has done so far. */.tier.svelte-w5nxb1 {display:block;font-size:12px;color:var(--pe-quiet);font-variant-numeric:tabular-nums;white-space:normal;}\n\n	/* The one navigation link on this screen: the Bridges screen is a hash route of this page. */.bridges.svelte-w5nxb1 {color:var(--pe-accent);font-size:12px;text-decoration:none;white-space:nowrap;}.menu.svelte-w5nxb1 {position:relative;}.menu.svelte-w5nxb1 summary:where(.svelte-w5nxb1) {display:inline-flex;align-items:center;gap:4px;white-space:nowrap;height:28px;padding:0 8px;border:1px solid var(--pe-line);border-radius:4px;background:var(--pe-panel);cursor:pointer;list-style:none;font-size:12px;}.menu.svelte-w5nxb1 summary:where(.svelte-w5nxb1)::-webkit-details-marker {display:none;}.menu.svelte-w5nxb1 summary.active:where(.svelte-w5nxb1) {border-color:var(--pe-accent);color:var(--pe-accent);font-weight:600;}.caret.svelte-w5nxb1 {font-size:10px;color:var(--pe-quiet);}.panel.svelte-w5nxb1 {position:absolute;top:calc(100% + 4px);left:0;z-index:20;display:flex;flex-direction:column;gap:2px;min-width:190px;max-height:260px;overflow:auto;padding:8px;border:1px solid var(--pe-line);border-radius:6px;background:var(--pe-panel);box-shadow:0 6px 18px rgb(0 0 0 / 12%);}.panel.svelte-w5nxb1 label:where(.svelte-w5nxb1) {display:flex;align-items:center;gap:6px;padding:3px 4px;border-radius:4px;cursor:pointer;}.panel.svelte-w5nxb1 label:where(.svelte-w5nxb1):hover {background:var(--pe-hover);}.tally.svelte-w5nxb1 {margin-left:auto;color:var(--pe-quiet);font-size:12px;}.any.svelte-w5nxb1 {padding:3px 4px;border:0;background:none;color:var(--pe-ink);font:inherit;text-align:left;cursor:pointer;}.any.svelte-w5nxb1:hover {background:var(--pe-hover);}.scroll.svelte-w5nxb1 {overflow-x:auto;min-width:0;}table.svelte-w5nxb1 {width:100%;\n		/* The eight columns' fixed widths plus the filename's 260 px minimum: below this the\n		   grid scrolls sideways, and above it the filename takes the remainder (ui §3.6). */min-width:1074px;border-collapse:collapse;table-layout:fixed;font-size:13px;}.col-icon.svelte-w5nxb1 {width:64px;}.col-material.svelte-w5nxb1 {width:110px;}.col-modified.svelte-w5nxb1 {width:120px;}.col-last.svelte-w5nxb1 {width:140px;}.col-duration.svelte-w5nxb1 {width:110px;}.col-count.svelte-w5nxb1 {width:80px;}.col-actions.svelte-w5nxb1 {width:190px;}thead.svelte-w5nxb1 th:where(.svelte-w5nxb1) {padding:0;border-bottom:1px solid var(--pe-line);text-align:left;font-weight:600;vertical-align:bottom;}.head.svelte-w5nxb1 {display:inline-flex;align-items:center;gap:4px;width:100%;padding:6px 4px;border:0;background:none;color:inherit;font:inherit;font-weight:600;text-align:left;cursor:pointer;}.head.svelte-w5nxb1:hover {background:var(--pe-hover);}.mark.svelte-w5nxb1 {color:var(--pe-quiet);font-size:11px;}.plain.svelte-w5nxb1 {display:block;padding:6px 4px;}.filters.svelte-w5nxb1 td:where(.svelte-w5nxb1) {padding:4px;border-bottom:1px solid var(--pe-line);}.filters.svelte-w5nxb1 select:where(.svelte-w5nxb1) {width:100%;height:28px;padding:0 4px;border:1px solid var(--pe-line);border-radius:4px;background:var(--pe-panel);color:var(--pe-ink);font:inherit;font-size:12px;}.filters.svelte-w5nxb1 select.active:where(.svelte-w5nxb1) {border-color:var(--pe-accent);color:var(--pe-accent);font-weight:600;}tbody.svelte-w5nxb1 td:where(.svelte-w5nxb1) {\n		/* Fixed at 56 px, and a cell never wraps, so the paging band does not move as rows\n		   change (ui §3.6). */height:56px;padding:4px;border-bottom:1px solid var(--pe-line);vertical-align:middle;overflow:hidden;white-space:nowrap;}tr.printing.svelte-w5nxb1 td:where(.svelte-w5nxb1) {background:var(--pe-sunken);}.icon.svelte-w5nxb1 {text-align:center;}.filename.svelte-w5nxb1 {min-width:260px;}.name.svelte-w5nxb1,\n	.folder.svelte-w5nxb1 {display:block;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;}.name.svelte-w5nxb1 {font-weight:500;}.folder.svelte-w5nxb1 {color:var(--pe-quiet);font-size:12px;}.right.svelte-w5nxb1 {text-align:right;font-variant-numeric:tabular-nums;}.actions.svelte-w5nxb1 {text-align:right;white-space:normal;}.start.svelte-w5nxb1 {padding:4px 8px;border:1px solid var(--pe-accent);border-radius:4px;background:var(--pe-accent);color:var(--pe-accent-ink);font:inherit;font-size:12px;font-weight:600;cursor:pointer;}.start.svelte-w5nxb1:disabled {border-color:var(--pe-line);background:var(--pe-sunken);color:var(--pe-off);cursor:not-allowed;}.details.svelte-w5nxb1 {margin-left:8px;color:var(--pe-accent);font-size:12px;}.why.svelte-w5nxb1 {display:block;margin-top:2px;color:var(--pe-quiet);font-size:11px;line-height:1.3;}.placeholder.svelte-w5nxb1 td:where(.svelte-w5nxb1) {background:var(--pe-sunken);opacity:0.5;}.block.svelte-w5nxb1 {padding:40px 8px;text-align:center;color:var(--pe-ink);}.block.svelte-w5nxb1 p:where(.svelte-w5nxb1) {margin:0 0 8px;}.lead.svelte-w5nxb1 {font-size:15px;font-weight:600;}.bar.svelte-w5nxb1 {width:min(320px, 60%);height:6px;margin:16px auto 0;border-radius:3px;background:var(--pe-sunken);overflow:hidden;}.bar.svelte-w5nxb1 span:where(.svelte-w5nxb1) {display:block;width:40%;height:100%;background:var(--pe-accent);\n		animation: svelte-w5nxb1-slide 1.4s ease-in-out infinite;}\n\n	@keyframes svelte-w5nxb1-slide {\n		from {\n			transform: translateX(-100%);\n		}\n\n		to {\n			transform: translateX(250%);\n		}\n	}.retry.svelte-w5nxb1 {padding:6px 12px;border:1px solid var(--pe-line-strong);border-radius:6px;background:var(--pe-panel);color:var(--pe-ink);font:inherit;cursor:pointer;}.grant.svelte-w5nxb1 {margin-top:12px;padding:12px;border:1px solid var(--pe-line);border-radius:6px;background:var(--pe-sunken);}.grant.svelte-w5nxb1 pre:where(.svelte-w5nxb1) {margin:8px 0;padding:8px;overflow-x:auto;border:1px solid var(--pe-line);border-radius:4px;background:var(--pe-panel);font-family:var(--pe-mono);font-size:12px;}.quiet.svelte-w5nxb1 {color:var(--pe-quiet);}"
};
function jt(e, n) {
	t.push(n, !0), t.append_styles(e, At);
	let i = s(), a = u(i), o = i.t, c = t.state(null), l = t.state(!0), d = t.state(!1), f = !0, p = 0, _ = t.state(null), v = t.state(!1), b = t.state(null), S = t.state(null), C = t.state(""), w;
	t.user_effect(() => {
		let e = n.params.get("q") ?? "";
		w === void 0 && e !== t.get(C) && t.set(C, e, !0);
	});
	let T = t.derived(() => L(n.params).toString()), E = t.derived(() => [
		"material",
		"modified",
		"last",
		"duration",
		"count"
	].some((e) => (n.params.get(e) ?? "") !== "")), O = t.derived(() => (n.params.get("q") ?? "") !== ""), k = t.derived(() => (n.params.get("material") ?? "").split(",").map((e) => e.trim()).filter((e) => e !== "")), A = t.derived(() => (n.params.get("printer_filter") ?? "").split(",").map((e) => e.trim()).filter((e) => e !== "" && e !== "all")), j = t.derived(() => n.params.get("sort") ?? "filename"), M = t.derived(() => n.params.get("dir") === "desc" ? "desc" : "asc");
	t.derived(() => Number.parseInt(n.params.get("page") ?? "1", 10) || 1);
	let F = t.derived(() => n.printers.filter((e) => e.enabled).length), R = (e, t = "push") => {
		let r = I(n.params);
		for (let [t, n] of Object.entries(e)) n === null || n === "" ? r.delete(t) : r.set(t, n);
		"page" in e || r.delete("page"), V(r, t);
	}, z = async (e) => {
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
	}, B = async () => {
		try {
			t.set(_, await a.readStatus(), !0), t.set(v, !1);
		} catch {
			t.set(v, !0);
		}
	};
	t.user_effect(() => {
		let e = t.get(T);
		z(e), B();
	}), r(() => (t.get(O) || t.get(S)?.focus(), () => clearTimeout(w)));
	let ee = (e) => {
		R({ q: e.trim() === "" ? null : e }, "replace");
	}, H = (e) => {
		t.set(C, e.currentTarget instanceof HTMLInputElement ? e.currentTarget.value : t.get(C), !0), clearTimeout(w), w = setTimeout(() => {
			w = void 0, ee(t.get(C));
		}, 250);
	}, U = (e) => {
		e.key === "Enter" ? (e.preventDefault(), clearTimeout(w), w = void 0, ee(t.get(C))) : e.key === "Escape" && (e.preventDefault(), clearTimeout(w), w = void 0, t.set(C, ""), R({ q: null }));
	}, W = () => {
		clearTimeout(w), w = void 0, t.set(C, ""), R({ q: null }), t.get(S)?.focus();
	}, G = t.derived(() => {
		if (t.get(d)) return "error";
		if (n.printers.length === 0) return "no-printers";
		if (t.get(F) === 0) return "no-enabled";
		if (t.get(c) === null) return "grid";
		let e = t.get(c).index;
		return e.building && e.files === 0 ? "building" : !e.building && e.files === 0 ? e.connection === "not answering" ? "read-failed" : "empty" : t.get(c).matched === 0 ? "no-match" : "grid";
	}), ne = t.derived(() => n.printers.reduce((e, t) => e + t.index.folders, 0)), re = t.derived(() => n.printers.filter((e) => !e.grant.held)), ie = t.derived(() => {
		if (n.printers.length === 0) return o("count.none_visible");
		if (t.get(F) === 0) return o("count.none_enabled");
		if (t.get(d)) return o("count.unknown");
		let e = t.get(c);
		if (e === null) return "…";
		let r = e.index, i = e.printers.length > 1;
		if (r.building) return o("count.building", { files: r.files });
		if (t.get(re).length > 0) return o("count.grant_missing", { files: r.files });
		let a = r.completed_at ? y(o, r.completed_at) : null;
		if (r.storage === "absent" && a !== null) return o("count.stick_out", {
			files: r.files,
			when: a
		});
		if (r.connection === "not answering" && a !== null) return o("count.not_answering", {
			files: r.files,
			when: a
		});
		if (r.files === 0 && r.connection === "not answering") return o("count.first_failed");
		if (t.get(O) || t.get(E) || t.get(A).length > 0) return i ? o("count.matched_fleet", {
			matched: e.matched,
			files: r.files,
			printers: e.printers.length
		}) : o("count.matched", {
			matched: e.matched,
			files: r.files
		});
		if (a !== null) {
			let t = r.full_pass_at === null ? null : y(o, r.full_pass_at);
			return t === null ? i ? o("count.read_fleet", {
				files: r.files,
				printers: e.printers.length,
				when: a
			}) : o("count.read", {
				files: r.files,
				when: a
			}) : r.rebuild_staged ? i ? o("count.rebuilt_fleet", {
				files: r.files,
				printers: e.printers.length,
				when: t
			}) : o("count.rebuilt", {
				files: r.files,
				when: t
			}) : i ? o("count.full_pass_fleet", {
				files: r.files,
				printers: e.printers.length,
				when: t
			}) : o("count.full_pass", {
				files: r.files,
				when: t
			});
		}
		return i ? o("count.files_fleet", {
			files: r.files,
			printers: e.printers.length
		}) : o("count.files", { files: r.files });
	}), ae = t.derived(() => {
		let e = t.get(c);
		if (e === null) return "";
		let n = e.index, r = o("tier.light.none");
		n.building ? r = o("tier.light.building") : n.completed_at !== null && (r = o("tier.light.complete"));
		let i = o("tier.unknown");
		if (t.get(_) !== null && !t.get(v)) {
			if (!t.get(_).totals.enrich_on) i = o("tier.deep.off");
			else {
				let e = 0, n = 0;
				for (let r of t.get(_).printers) e += r.enrich.head.requests, n += r.enrich.queue_depth;
				i = n > 0 && e > 0 ? o("tier.deep.progress", {
					done: x(e),
					queued: x(n)
				}) : n > 0 ? o("tier.deep.queued", { queued: x(n) }) : o("tier.deep.done", { done: x(e) });
			}
		}
		return n.generation > 0 ? o("tier.line", {
			generation: x(n.generation),
			light: r,
			deep: i
		}) : o("tier.line_no_generation", {
			light: r,
			deep: i
		});
	}), oe = t.derived(() => t.get(c) !== null && t.get(c).index.unmatched_history > 0 ? o("count.unmatched", { count: t.get(c).index.unmatched_history }) : ""), se = (e) => {
		let n = e === t.get(j) && t.get(M) === "asc" ? "desc" : "asc";
		R(e === "filename" && n === "asc" ? {
			sort: null,
			dir: null
		} : {
			sort: e,
			dir: n
		});
	}, ce = (e) => e === t.get(j) ? t.get(M) === "asc" ? "ascending" : "descending" : "none", K = (e) => e === t.get(j) ? t.get(M) === "asc" ? "▲" : "▼" : "↕", le = (e, n) => {
		let r = n ? [.../* @__PURE__ */ new Set([...t.get(k), e])] : t.get(k).filter((t) => t !== e);
		R({ material: r.length > 0 ? r.join(",") : null });
	}, ue = (e) => t.get(A).length === 0 || t.get(A).includes(e), de = (e, n) => {
		let r = (t.get(c)?.printers ?? []).map((e) => e.id), i = t.get(A).length === 0 ? r : t.get(A), a = n ? [.../* @__PURE__ */ new Set([...i, e])] : i.filter((t) => t !== e);
		a.length === 0 || a.length >= r.length ? R({ printer_filter: null }) : R({ printer_filter: a.join(",") });
	}, fe = t.derived(() => t.get(k).length === 0 ? o("filter.any") : t.get(k).length === 1 ? t.get(k)[0] === "none" ? o("filter.material.none") : t.get(k)[0] : o("filter.material.chosen", { count: t.get(k).length })), pe = t.derived(() => t.get(A).length === 0 ? o("filter.printers.all") : o("filter.printers.chosen", { count: t.get(A).length })), me = (e) => Te(o, e.printable.reason, he(e.printer_id)), he = (e) => n.printers.find((t) => t.id === e)?.state ?? "", ge = (e) => n.printers.length > 1 ? o("row.folder_with_printer", {
		printer: e.printer_name,
		folder: e.folder
	}) : e.folder, _e = (e) => {
		t.set(b, {
			printer: e.printer_id,
			path: e.path,
			state: he(e.printer_id)
		}, !0);
	}, ve = (e) => {
		let r = e === "sent" ? t.get(b)?.printer : void 0;
		t.set(b, null), r && n.onstarted(r);
	}, ye = (e) => {
		let t = I(n.params);
		return e <= 1 ? t.delete("page") : t.set("page", String(e)), `#/?${t.toString()}`;
	}, be = () => {
		V(new URLSearchParams(), "push"), t.set(C, "");
	};
	var xe = kt(), Se = t.first_child(xe), q = t.child(Se), Ce = t.child(q), we = t.only_child(Ce, !0), J = t.sibling(Ce, 2), Ee = t.child(J), De = t.only_child(Ee, !0), Y = t.sibling(Ee, 2);
	t.remove_input_defaults(Y), t.bind_this(Y, (e) => t.set(S, e), () => t.get(S));
	var Oe = t.sibling(Y, 2), ke = (e) => {
		var n = ut();
		t.template_effect((e) => t.set_attribute(n, "aria-label", e), [() => o("search.clear")]), t.delegated("click", n, W), t.append(e, n);
	};
	t.if(Oe, (e) => {
		t.get(C) !== "" && e(ke);
	}), t.reset(J);
	var Ae = t.sibling(J, 2), je = (e) => {
		var n = ft(), r = t.child(n);
		let i;
		var a = t.child(r, !0);
		t.next(), t.reset(r);
		var s = t.sibling(r, 2), l = t.child(s), u = t.only_child(l, !0), d = t.sibling(l, 2);
		t.each(d, 17, () => t.get(c)?.printers ?? [], (e) => e.id, (e, n) => {
			var r = dt(), i = t.child(r);
			t.remove_input_defaults(i);
			var a = t.sibling(i, 2), s = t.only_child(a, !0), c = t.sibling(a, 2), l = t.only_child(c, !0);
			t.reset(r), t.template_effect((e, r) => {
				t.set_checked(i, e), t.set_text(s, t.get(n).name), t.set_text(l, r);
			}, [() => ue(t.get(n).id), () => o("filter.printers.files", { count: t.get(n).files })]), t.delegated("change", i, (e) => de(t.get(n).id, e.currentTarget.checked)), t.append(e, r);
		}), t.reset(s), t.reset(n), t.template_effect((e, n) => {
			t.set_attribute(r, "aria-label", e), i = t.set_class(r, 1, "svelte-w5nxb1", null, i, { active: t.get(A).length > 0 }), t.set_text(a, t.get(pe)), t.set_text(u, n);
		}, [() => o("filter.printers.label"), () => o("filter.printers.all")]), t.delegated("click", l, () => R({ printer_filter: null })), t.append(e, n);
	};
	t.if(Ae, (e) => {
		n.printers.length > 1 && e(je);
	});
	var X = t.sibling(Ae, 2), Me = t.child(X), Ne = t.sibling(Me), Pe = (e) => {
		var n = pt(), r = t.only_child(n, !0);
		t.template_effect(() => t.set_text(r, t.get(oe))), t.append(e, n);
	};
	t.if(Ne, (e) => {
		t.get(oe) !== "" && e(Pe);
	});
	var Fe = t.sibling(Ne, 2), Ie = (e) => {
		var n = mt(), r = t.only_child(n, !0);
		t.template_effect(() => t.set_text(r, t.get(ae))), t.append(e, n);
	};
	t.if(Fe, (e) => {
		t.get(ae) !== "" && e(Ie);
	}), t.reset(X), t.reset(q);
	var Le = t.sibling(q, 2), Re = (e) => {
		var n = ht(), r = t.only_child(n, !0);
		t.template_effect((e) => t.set_text(r, e), [() => o("state.building.note")]), t.append(e, n);
	};
	t.if(Le, (e) => {
		t.get(G) === "grid" && t.get(c) !== null && t.get(c).index.building && e(Re);
	});
	var ze = t.sibling(Le, 2), Be = (e) => {
		var n = ht(), r = t.only_child(n, !0);
		t.template_effect((e) => t.set_text(r, e), [() => o("state.stick_out.note")]), t.append(e, n);
	};
	t.if(ze, (e) => {
		t.get(G) === "grid" && t.get(c) !== null && t.get(c).index.storage === "absent" && e(Be);
	});
	var He = t.sibling(ze, 2), Ue = (e) => {
		var n = ht(), r = t.only_child(n, !0);
		t.template_effect((e) => t.set_text(r, e), [() => o("state.not_answering.note")]), t.append(e, n);
	};
	t.if(He, (e) => {
		t.get(G) === "grid" && t.get(c) !== null && t.get(c).index.storage !== "absent" && t.get(c).index.connection === "not answering" && e(Ue);
	});
	var We = t.sibling(He, 2), Z = (e) => {
		var n = gt(), r = t.child(n), i = t.only_child(r, !0), a = t.sibling(r, 2), s = t.only_child(a, !0);
		t.reset(n), t.template_effect((e, n) => {
			t.set_text(i, e), t.set_text(s, n);
		}, [() => o("state.error.title"), () => o("state.error.retry")]), t.delegated("click", a, () => void z(t.get(T))), t.append(e, n);
	}, Ge = (e) => {
		var n = _t(), r = t.child(n), i = t.only_child(r, !0);
		t.reset(n), t.template_effect((e) => t.set_text(i, e), [() => o("state.none_visible")]), t.append(e, n);
	}, Ke = (e) => {
		var n = vt(), r = t.child(n), i = t.only_child(r, !0), a = t.sibling(r, 2), s = t.only_child(a, !0);
		t.reset(n), t.template_effect((e, n) => {
			t.set_text(i, e), t.set_text(s, n);
		}, [() => o("state.none_enabled.title"), () => o("state.none_enabled.note")]), t.append(e, n);
	}, qe = (e) => {
		var n = yt(), r = t.child(n), i = t.only_child(r, !0), a = t.sibling(r, 2), s = t.only_child(a, !0), l = t.sibling(a, 2);
		t.reset(n), t.template_effect((e, n, r, a) => {
			t.set_text(i, e), t.set_text(s, n), t.set_attribute(l, "aria-label", r), t.set_attribute(l, "aria-valuetext", a);
		}, [
			() => o("state.building.title"),
			() => o("state.building.count", {
				files: x(t.get(c)?.index.files ?? 0),
				folders: x(t.get(ne))
			}),
			() => o("state.building.title"),
			() => o("state.building.bar")
		]), t.append(e, n);
	}, Ye = (e) => {
		var n = vt(), r = t.child(n), i = t.only_child(r, !0), a = t.sibling(r, 2), s = t.only_child(a, !0);
		t.reset(n), t.template_effect((e, n) => {
			t.set_text(i, e), t.set_text(s, n);
		}, [() => o("state.empty.title"), () => o("state.empty.note")]), t.append(e, n);
	}, Xe = (e) => {
		var n = xt(), r = t.child(n), i = t.only_child(r, !0), a = t.sibling(r, 2), s = t.only_child(a, !0), l = t.sibling(a, 2), u = (e) => {
			var n = bt(), r = t.only_child(n, !0);
			t.template_effect((e) => t.set_text(r, e), [() => o("state.failed.last_attempt", { when: y(o, t.get(c).index.completed_at) })]), t.append(e, n);
		};
		t.if(l, (e) => {
			t.get(c)?.index.completed_at && e(u);
		}), t.reset(n), t.template_effect((e, n) => {
			t.set_text(i, e), t.set_text(s, n);
		}, [() => o("state.failed.title"), () => o("state.failed.note")]), t.append(e, n);
	}, Ze = (e) => {
		var r = gt(), i = t.child(r), a = t.only_child(i, !0), s = t.sibling(i, 2), c = t.only_child(s, !0);
		t.reset(r), t.template_effect((e, n) => {
			t.set_text(a, e), t.set_text(c, n);
		}, [() => t.get(O) ? o("state.no_match.query", { query: n.params.get("q") ?? "" }) : o("state.no_match.filters"), () => o("state.no_match.clear")]), t.delegated("click", s, be), t.append(e, r);
	}, Qe = (e) => {
		var r = Dt(), i = t.first_child(r), a = t.child(i), s = t.sibling(t.child(a)), u = t.child(s), d = t.child(u), f = t.child(d), p = t.only_child(f, !0);
		t.reset(d);
		var _ = t.sibling(d), v = t.child(_), b = t.child(v, !0), x = t.sibling(b), S = t.only_child(x, !0);
		t.reset(v), t.reset(_);
		var C = t.sibling(_), w = t.child(C), T = t.child(w, !0), E = t.sibling(T), O = t.only_child(E, !0);
		t.reset(w), t.reset(C);
		var A = t.sibling(C), j = t.child(A), M = t.child(j, !0), P = t.sibling(M), F = t.only_child(P, !0);
		t.reset(j), t.reset(A);
		var L = t.sibling(A), z = t.child(L), B = t.child(z, !0), V = t.sibling(B), ee = t.only_child(V, !0);
		t.reset(z), t.reset(L);
		var H = t.sibling(L), U = t.child(H), W = t.child(U, !0), ne = t.sibling(W), re = t.only_child(ne, !0);
		t.reset(U), t.reset(H);
		var ie = t.sibling(H), ae = t.child(ie), oe = t.child(ae, !0), ue = t.sibling(oe), de = t.only_child(ue, !0);
		t.reset(ae), t.reset(ie);
		var pe = t.sibling(ie), he = t.child(pe), ve = t.only_child(he, !0);
		t.reset(pe), t.reset(u);
		var be = t.sibling(u), xe = t.sibling(t.child(be), 2), Se = t.child(xe), q = t.child(Se);
		let Ce;
		var we = t.child(q, !0);
		t.next(), t.reset(q);
		var Te = t.sibling(q, 2), J = t.child(Te), Ee = t.only_child(J, !0), De = t.sibling(J, 2);
		t.each(De, 16, () => t.get(c)?.materials ?? [], (e) => e, (e, n) => {
			var r = St(), i = t.child(r);
			t.remove_input_defaults(i);
			var a = t.sibling(i, 2), o = t.only_child(a, !0);
			t.reset(r), t.template_effect((e) => {
				t.set_checked(i, e), t.set_text(o, n);
			}, [() => t.get(k).includes(n)]), t.delegated("change", i, (e) => le(n, e.currentTarget.checked)), t.append(e, r);
		});
		var Y = t.sibling(De, 2), Oe = t.child(Y);
		t.remove_input_defaults(Oe);
		var ke = t.sibling(Oe, 2), Ae = t.only_child(ke, !0);
		t.reset(Y), t.reset(Te), t.reset(Se), t.reset(xe);
		var je = t.sibling(xe), X = t.child(je);
		let Me;
		var Ne = t.child(X), Pe = t.only_child(Ne, !0);
		Ne.value = Ne.__value = "";
		var Fe = t.sibling(Ne), Ie = t.only_child(Fe, !0);
		Fe.value = Fe.__value = "7d";
		var Le = t.sibling(Fe), Re = t.only_child(Le, !0);
		Le.value = Le.__value = "30d";
		var ze = t.sibling(Le), Be = t.only_child(ze, !0);
		ze.value = ze.__value = "12m";
		var Ve = t.sibling(ze), He = t.only_child(Ve, !0);
		Ve.value = Ve.__value = "older", t.reset(X);
		var Ue;
		t.init_select(X), t.reset(je);
		var We = t.sibling(je), Z = t.child(We);
		let Ge;
		var Ke = t.child(Z), qe = t.only_child(Ke, !0);
		Ke.value = Ke.__value = "";
		var Ye = t.sibling(Ke), Xe = t.only_child(Ye, !0);
		Ye.value = Ye.__value = "never";
		var Ze = t.sibling(Ye), Qe = t.only_child(Ze, !0);
		Ze.value = Ze.__value = "printed";
		var $e = t.sibling(Ze), et = t.only_child($e, !0);
		$e.value = $e.__value = "7d";
		var tt = t.sibling($e), nt = t.only_child(tt, !0);
		tt.value = tt.__value = "30d";
		var rt = t.sibling(tt), it = t.only_child(rt, !0);
		rt.value = rt.__value = "12m", t.reset(Z);
		var at;
		t.init_select(Z), t.reset(We);
		var ot = t.sibling(We), Q = t.child(ot);
		let st;
		var ct = t.child(Q), ut = t.only_child(ct, !0);
		ct.value = ct.__value = "";
		var dt = t.sibling(ct), ft = t.only_child(dt, !0);
		dt.value = dt.__value = "none";
		var pt = t.sibling(dt), mt = t.only_child(pt, !0);
		pt.value = pt.__value = "lt30";
		var ht = t.sibling(pt), gt = t.only_child(ht, !0);
		ht.value = ht.__value = "30to120";
		var _t = t.sibling(ht), vt = t.only_child(_t, !0);
		_t.value = _t.__value = "120to360";
		var yt = t.sibling(_t), bt = t.only_child(yt, !0);
		yt.value = yt.__value = "gt360", t.reset(Q);
		var xt;
		t.init_select(Q), t.reset(ot);
		var Ot = t.sibling(ot), $ = t.child(Ot);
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
		t.init_select($), t.reset(Ot), t.next(), t.reset(be), t.reset(s);
		var zt = t.sibling(s), Bt = t.child(zt), Vt = (e) => {
			var n = t.comment(), r = t.first_child(n);
			t.each(r, 16, () => Array.from({ length: 25 }, (e, t) => t), (e) => e, (e, n) => {
				var r = Ct();
				t.append(e, r);
			}), t.append(e, n);
		}, Ht = (e) => {
			var r = t.comment(), i = t.first_child(r);
			t.each(i, 17, () => t.get(c).files, (e) => e.printer_id + "|" + e.path, (e, r) => {
				var i = Tt();
				let a;
				var s = t.child(i);
				Je(t.child(s), {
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
				var p = t.sibling(c), _ = t.only_child(p, !0), v = t.sibling(p), b = t.only_child(v, !0), x = t.sibling(v), S = t.only_child(x, !0), C = t.sibling(x), w = t.only_child(C, !0), T = t.sibling(C), E = t.only_child(T, !0), O = t.sibling(T), k = t.child(O), A = t.only_child(k, !0), j = t.sibling(k, 2), M = t.only_child(j, !0), P = t.sibling(j, 2), F = (e) => {
					var n = wt(), i = t.only_child(n, !0);
					t.template_effect((e) => t.set_text(i, e), [() => me(t.get(r))]), t.append(e, n);
				}, L = t.derived(() => !t.get(r).printable.allowed && me(t.get(r)) !== "");
				t.if(P, (e) => {
					t.get(L) && e(F);
				}), t.reset(O), t.reset(i), t.template_effect((e, n, o, s, c, p, m, h, g, y, C, T) => {
					a = t.set_class(i, 1, "svelte-w5nxb1", null, a, { printing: t.get(r).printing_now }), t.set_attribute(l, "title", t.get(r).display_name), t.set_text(u, e), t.set_attribute(d, "title", n), t.set_text(f, o), t.set_text(_, t.get(r).material ?? "—"), t.set_attribute(v, "title", s), t.set_text(b, c), t.set_attribute(x, "title", p), t.set_text(S, m), t.set_text(w, h), t.set_text(E, t.get(r).times_printed), k.disabled = !t.get(r).printable.allowed, t.set_attribute(k, "title", g), t.set_text(A, y), t.set_attribute(j, "href", C), t.set_text(M, T);
				}, [
					() => D(t.get(r).display_name),
					() => ge(t.get(r)),
					() => D(ge(t.get(r))),
					() => g(t.get(r).modified),
					() => h(t.get(r).modified),
					() => t.get(r).last_printed_at ? g(t.get(r).last_printed_at) : "",
					() => t.get(r).last_printed_at ? y(o, t.get(r).last_printed_at) : o("row.never"),
					() => t.get(r).duration_seconds === null ? "—" : `${m(t.get(r).duration_seconds)}${t.get(r).duration_source === "printed" ? ` ${o("row.printed")}` : ""}`,
					() => me(t.get(r)),
					() => o("row.start_print"),
					() => N(t.get(r).printer_id, t.get(r).path),
					() => o("row.view_details")
				]), t.delegated("click", k, () => _e(t.get(r))), t.delegated("click", j, () => te(`#/?${I(n.params).toString()}`)), t.append(e, i);
			}), t.append(e, r);
		};
		t.if(Bt, (e) => {
			t.get(c) === null ? e(Vt) : e(Ht, -1);
		}), t.reset(zt), t.reset(a), t.reset(i);
		var Ut = t.sibling(i, 2), Wt = (e) => {
			lt(e, {
				get page() {
					return t.get(c).page;
				},
				get pages() {
					return t.get(c).pages;
				},
				href: ye,
				onpage: (e) => R({ page: e <= 1 ? null : String(e) })
			});
		}, Gt = (e) => {
			var n = Et(), r = t.only_child(n, !0);
			t.template_effect((e) => t.set_text(r, e), [() => o("state.loading")]), t.append(e, n);
		};
		t.if(Ut, (e) => {
			t.get(G) === "grid" && t.get(c) !== null ? e(Wt) : t.get(l) && e(Gt, 1);
		}), t.template_effect((e, n, r, i, a, o, s, c, l, u, d, f, m, h, g, v, y, x, w, E, D, j, N, P, I, R, z, V, te, U, G, ne, ae, se, ce, K, le, ue, pe, me, he, ge, _e, ye, be, xe, Se, Te, J, De, Y, ke, je, Ne, Fe, Le, ze) => {
			t.set_text(p, e), t.set_attribute(_, "aria-sort", n), t.set_text(b, r), t.set_text(S, i), t.set_attribute(C, "aria-sort", a), t.set_text(T, o), t.set_text(O, s), t.set_attribute(A, "aria-sort", c), t.set_text(M, l), t.set_text(F, u), t.set_attribute(L, "aria-sort", d), t.set_text(B, f), t.set_text(ee, m), t.set_attribute(H, "aria-sort", h), t.set_text(W, g), t.set_text(re, v), t.set_attribute(ie, "aria-sort", y), t.set_text(oe, x), t.set_text(de, w), t.set_text(ve, E), t.set_attribute(q, "aria-label", D), Ce = t.set_class(q, 1, "svelte-w5nxb1", null, Ce, { active: t.get(k).length > 0 }), t.set_text(we, t.get(fe)), t.set_text(Ee, j), t.set_checked(Oe, N), t.set_text(Ae, P), t.set_attribute(X, "aria-label", I), Me = t.set_class(X, 1, "svelte-w5nxb1", null, Me, { active: R }), t.set_text(Pe, z), t.set_text(Ie, V), t.set_text(Re, te), t.set_text(Be, U), t.set_text(He, G), Ue !== (Ue = ne) && (X.value = (X.__value = Ue) ?? "", t.select_option(X, Ue)), t.set_attribute(Z, "aria-label", ae), Ge = t.set_class(Z, 1, "svelte-w5nxb1", null, Ge, { active: se }), t.set_text(qe, ce), t.set_text(Xe, K), t.set_text(Qe, le), t.set_text(et, ue), t.set_text(nt, pe), t.set_text(it, me), at !== (at = he) && (Z.value = (Z.__value = at) ?? "", t.select_option(Z, at)), t.set_attribute(Q, "aria-label", ge), st = t.set_class(Q, 1, "svelte-w5nxb1", null, st, { active: _e }), t.set_text(ut, ye), t.set_text(ft, be), t.set_text(mt, xe), t.set_text(gt, Se), t.set_text(vt, Te), t.set_text(bt, J), xt !== (xt = De) && (Q.value = (Q.__value = xt) ?? "", t.select_option(Q, xt)), t.set_attribute($, "aria-label", Y), kt = t.set_class($, 1, "svelte-w5nxb1", null, kt, { active: ke }), t.set_text(jt, je), t.set_text(Nt, Ne), t.set_text(Ft, Fe), t.set_text(Lt, Le), Rt !== (Rt = ze) && ($.value = ($.__value = Rt) ?? "", t.select_option($, Rt));
		}, [
			() => o("column.icon"),
			() => ce("filename"),
			() => o("column.filename"),
			() => K("filename"),
			() => ce("material"),
			() => o("column.material"),
			() => K("material"),
			() => ce("modified"),
			() => o("column.modified"),
			() => K("modified"),
			() => ce("last"),
			() => o("column.last_printed"),
			() => K("last"),
			() => ce("duration"),
			() => o("column.duration"),
			() => K("duration"),
			() => ce("count"),
			() => o("column.count"),
			() => K("count"),
			() => o("column.actions"),
			() => o("filter.material.label"),
			() => o("filter.any"),
			() => t.get(k).includes("none"),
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
		]), t.delegated("click", v, () => se("filename")), t.delegated("click", w, () => se("material")), t.delegated("click", j, () => se("modified")), t.delegated("click", z, () => se("last")), t.delegated("click", U, () => se("duration")), t.delegated("click", ae, () => se("count")), t.delegated("click", J, () => R({ material: null })), t.delegated("change", Oe, (e) => le("none", e.currentTarget.checked)), t.delegated("change", X, (e) => R({ modified: e.currentTarget.value || null })), t.delegated("change", Z, (e) => R({ last: e.currentTarget.value || null })), t.delegated("change", Q, (e) => R({ duration: e.currentTarget.value || null })), t.delegated("change", $, (e) => R({ count: e.currentTarget.value || null })), t.append(e, r);
	};
	t.if(We, (e) => {
		t.get(G) === "error" ? e(Z) : t.get(G) === "no-printers" ? e(Ge, 1) : t.get(G) === "no-enabled" ? e(Ke, 2) : t.get(G) === "building" ? e(qe, 3) : t.get(G) === "empty" ? e(Ye, 4) : t.get(G) === "read-failed" ? e(Xe, 5) : t.get(G) === "no-match" ? e(Ze, 6) : e(Qe, -1);
	});
	var $e = t.sibling(We, 2), et = (e) => {
		var n = t.comment(), r = t.first_child(n);
		t.each(r, 17, () => t.get(re), (e) => e.id, (e, n) => {
			var r = $(), i = t.child(r), a = t.only_child(i, !0), s = t.sibling(i, 2), c = t.only_child(s, !0), l = t.sibling(s, 2), u = (e) => {
				var r = Ot(), i = t.first_child(r), a = t.only_child(i, !0), s = t.sibling(i, 2), c = t.only_child(s, !0);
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
	t.if($e, (e) => {
		t.get(re).length > 0 && t.get(G) !== "no-printers" && e(et);
	}), t.reset(Se);
	var tt = t.sibling(Se, 2), nt = (e) => {
		Ve(e, {
			get printer() {
				return t.get(b).printer;
			},
			get path() {
				return t.get(b).path;
			},
			get stateWord() {
				return t.get(b).state;
			},
			onclose: ve
		});
	};
	t.if(tt, (e) => {
		t.get(b) && e(nt);
	}), t.template_effect((e, n, r, i) => {
		t.set_attribute(Ce, "href", P), t.set_text(we, e), t.set_text(De, n), t.set_attribute(Y, "placeholder", r), t.set_value(Y, t.get(C)), Y.disabled = t.get(G) === "building", t.set_attribute(Y, "title", i), t.set_text(Me, `${t.get(ie) ?? ""} `);
	}, [
		() => o("bridges.link"),
		() => o("search.label"),
		() => o("search.placeholder"),
		() => t.get(G) === "building" ? o("search.disabled_building") : void 0
	]), t.delegated("input", Y, H), t.delegated("keydown", Y, U), t.append(e, xe), t.pop();
}
t.delegate([
	"input",
	"keydown",
	"click",
	"change"
]);
// src/printer-line.ts
var Mt = (e, t, n = Date.now()) => t === null ? "" : t.enabled ? t.grant.held ? t.storage === "absent" ? e("printers.index.stick_out") : t.index.building || t.index.state === "walking" ? e("printers.index.indexing", { count: t.index.files }) : t.connected ? t.index.completed_at ? e("printers.index.complete", {
	files: x(t.index.files),
	when: y(e, t.index.completed_at, n)
}) : e("printers.index.not_read") : e("printers.index.not_answering") : e("printers.index.needs_grant") : t.not_enabled_reason === "setting" ? e("printers.index.off_by_setting") : e("printers.index.off_by_operator"), Nt = t.from_html("<p class=\"one svelte-1mv25hy\"> </p>"), Pt = t.from_html("<p class=\"gone svelte-1mv25hy\"> </p>"), Ft = t.from_html("<p class=\"slicer pe-quiet svelte-1mv25hy\"> </p>"), It = t.from_html("<div class=\"bandc svelte-1mv25hy\"><!> <div class=\"identity svelte-1mv25hy\"><p class=\"display svelte-1mv25hy\"> </p> <p class=\"folder pe-quiet svelte-1mv25hy\"> </p> <!></div> <!> <!> <!></div>"), Lt = t.from_html("<header class=\"bandb svelte-1mv25hy\"><h2 class=\"svelte-1mv25hy\"> </h2> <p class=\"jobname svelte-1mv25hy\"> </p> <div class=\"row svelte-1mv25hy\"><span> </span> <span class=\"left svelte-1mv25hy\"> </span></div> <div class=\"bar svelte-1mv25hy\" role=\"progressbar\"><span class=\"svelte-1mv25hy\"></span></div> <p class=\"jobline pe-mono svelte-1mv25hy\"> </p></header> <!>", 1), Rt = t.from_html("<header class=\"bandb svelte-1mv25hy\"><h2 class=\"svelte-1mv25hy\"> </h2> <p class=\"pe-quiet\"> </p> <p class=\"row svelte-1mv25hy\"><span class=\"word pe-mono svelte-1mv25hy\"> </span> <span class=\"connection svelte-1mv25hy\"><span aria-hidden=\"true\"></span> </span></p> <p class=\"index pe-quiet svelte-1mv25hy\"> </p></header>"), zt = t.from_html("<span class=\"pe-quiet\"> </span>"), Bt = t.from_html("<header class=\"bandb svelte-1mv25hy\"><h2 class=\"svelte-1mv25hy\"> </h2> <p class=\"row svelte-1mv25hy\"><span class=\"word pe-mono svelte-1mv25hy\"> </span> <!></p> <p> </p> <p class=\"index pe-quiet svelte-1mv25hy\"> </p></header>"), Vt = t.from_html("<header class=\"bandb svelte-1mv25hy\"><h2 class=\"svelte-1mv25hy\"> </h2> <p class=\"row svelte-1mv25hy\"><span class=\"word pe-mono svelte-1mv25hy\"> </span></p> <p> </p> <p class=\"index pe-quiet svelte-1mv25hy\"> </p></header>"), Ht = t.from_html("<section class=\"live svelte-1mv25hy\"><!></section>"), Ut = {
	hash: "svelte-1mv25hy",
	code: ".live.svelte-1mv25hy {min-height:0;padding-top:10px;border-top:1px solid var(--pe-line);}.one.svelte-1mv25hy {margin:8px 0;color:var(--pe-quiet);}.bandb.svelte-1mv25hy {margin-bottom:10px;}h2.svelte-1mv25hy {margin:0 0 4px;font-size:13px;font-weight:600;letter-spacing:0.04em;text-transform:uppercase;color:var(--pe-quiet);}.jobname.svelte-1mv25hy,\n	.display.svelte-1mv25hy {margin:0 0 2px;font-weight:600;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;}.row.svelte-1mv25hy {display:flex;align-items:baseline;justify-content:space-between;gap:8px;margin:2px 0;}.left.svelte-1mv25hy {color:var(--pe-quiet);}.bar.svelte-1mv25hy {height:6px;margin:6px 0;border-radius:3px;background:var(--pe-sunken);overflow:hidden;}.bar.svelte-1mv25hy span:where(.svelte-1mv25hy) {display:block;height:100%;background:var(--pe-accent);}.jobline.svelte-1mv25hy {margin:4px 0 0;font-size:12px;}.word.svelte-1mv25hy {font-size:12px;}.connection.svelte-1mv25hy {display:inline-flex;align-items:center;gap:4px;font-size:12px;color:var(--pe-quiet);}.dot.svelte-1mv25hy {width:8px;height:8px;border-radius:50%;border:1px solid var(--pe-quiet);}.dot.filled.svelte-1mv25hy {background:var(--pe-ink);border-color:var(--pe-ink);}.index.svelte-1mv25hy {margin:4px 0 0;font-size:12px;}.bandc.svelte-1mv25hy {display:flex;flex-direction:column;gap:10px;min-width:0;}.identity.svelte-1mv25hy {min-width:0;}.folder.svelte-1mv25hy,\n	.slicer.svelte-1mv25hy {margin:0;font-size:12px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;}.gone.svelte-1mv25hy {margin:8px 0;color:var(--pe-quiet);}"
};
function Wt(e, n) {
	t.push(n, !0), t.append_styles(e, Ut);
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
	var E = Ht(), D = t.child(E), k = (e) => {
		var n = Nt(), r = t.only_child(n, !0);
		t.template_effect((e) => t.set_text(r, e), [() => d("live.nothing_selected")]), t.append(e, n);
	}, A = (e) => {
		var n = Nt(), r = t.only_child(n, !0);
		t.template_effect((e) => t.set_text(r, e), [() => d("live.waiting")]), t.append(e, n);
	}, j = (e) => {
		var n = Lt(), r = t.first_child(n), i = t.child(r), o = t.only_child(i, !0), s = t.sibling(i, 2), c = t.only_child(s, !0), l = t.sibling(s, 2), u = t.child(l), p = t.only_child(u, !0), h = t.sibling(u, 2), v = t.only_child(h, !0);
		t.reset(l);
		var y = t.sibling(l, 2);
		t.set_attribute(y, "aria-valuemin", 0), t.set_attribute(y, "aria-valuemax", 100);
		var b = t.only_child(y), S = t.sibling(y, 2), T = t.only_child(S);
		t.reset(r);
		var E = t.sibling(r, 2), D = (e) => {
			var n = Pt(), r = t.only_child(n, !0);
			t.template_effect((e) => t.set_text(r, e), [() => d("live.file_gone")]), t.append(e, n);
		}, k = (e) => {
			var n = It(), r = t.child(n);
			Je(r, {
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
				var n = Ft(), r = t.only_child(n, !0);
				t.template_effect(() => t.set_text(r, t.get(w))), t.append(e, n);
			};
			t.if(l, (e) => {
				t.get(w) !== "" && e(u);
			}), t.reset(i);
			var d = t.sibling(i, 2);
			_e(d, {
				get file() {
					return t.get(f).file;
				},
				stacked: !0
			});
			var p = t.sibling(d, 2);
			X(p, {
				get file() {
					return t.get(f).file;
				},
				get slicer() {
					return t.get(f).slicer;
				}
			}), we(t.sibling(p, 2), { get history() {
				return t.get(f).history;
			} }), t.reset(n), t.template_effect(() => {
				t.set_attribute(a, "title", t.get(f).file.display_name), t.set_text(o, t.get(f).file.display_name), t.set_text(c, t.get(C));
			}), t.append(e, n);
		}, A = (e) => {
			var n = Pt(), r = t.only_child(n, !0);
			t.template_effect((e) => t.set_text(r, e), [() => d("live.bandc_failed")]), t.append(e, n);
		}, j = (e) => {
			var n = Pt(), r = t.only_child(n, !0);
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
		var n = Rt(), r = t.child(n), o = t.only_child(r, !0), s = t.sibling(r, 2), c = t.only_child(s, !0), l = t.sibling(s, 2), u = t.child(l), f = t.only_child(u, !0), p = t.sibling(u, 2), m = t.child(p);
		let h;
		var g = t.sibling(m);
		t.reset(p), t.reset(l);
		var _ = t.sibling(l, 2), v = t.only_child(_, !0);
		t.reset(n), t.template_effect((e, n, r) => {
			t.set_text(o, a()?.printer.name ?? i()?.name), t.set_text(c, e), t.set_text(f, t.get(T)), h = t.set_class(m, 1, "dot svelte-1mv25hy", null, h, { filled: a()?.printer.connected === !0 }), t.set_text(g, ` ${n ?? ""}`), t.set_text(v, r);
		}, [
			() => O([a()?.printer.model, a()?.printer.firmware]),
			() => a()?.printer.connected === !0 ? d("printers.connected") : d("printers.not_answering"),
			() => Mt(d, i())
		]), t.append(e, n);
	}, N = (e) => {
		var n = Bt(), r = t.child(n), a = t.only_child(r, !0), o = t.sibling(r, 2), s = t.child(o), c = t.only_child(s, !0), l = t.sibling(s, 2), u = (e) => {
			var n = zt(), r = t.only_child(n, !0);
			t.template_effect((e) => t.set_text(r, e), [() => d("live.last_reported", { when: y(d, i().index.completed_at) })]), t.append(e, n);
		};
		t.if(l, (e) => {
			i()?.index.completed_at && e(u);
		}), t.reset(o);
		var f = t.sibling(o, 2), p = t.only_child(f, !0), m = t.sibling(f, 2), h = t.only_child(m, !0);
		t.reset(n), t.template_effect((e, n) => {
			t.set_text(a, i()?.name), t.set_text(c, t.get(T)), t.set_text(p, e), t.set_text(h, n);
		}, [() => d("live.not_answering"), () => Mt(d, i())]), t.append(e, n);
	}, P = (e) => {
		var n = Vt(), r = t.child(n), a = t.only_child(r, !0), o = t.sibling(r, 2), s = t.child(o), c = t.only_child(s, !0);
		t.reset(o);
		var l = t.sibling(o, 2), u = t.only_child(l, !0), f = t.sibling(l, 2), p = t.only_child(f, !0);
		t.reset(n), t.template_effect((e, n) => {
			t.set_text(a, i()?.name), t.set_text(c, t.get(T)), t.set_text(u, e), t.set_text(p, n);
		}, [() => d("live.stick_out"), () => Mt(d, i())]), t.append(e, n);
	};
	t.if(D, (e) => {
		t.get(b) === "none" ? e(k) : t.get(b) === "waiting" ? e(A, 1) : t.get(b) === "printing" && t.get(x) ? e(j, 2) : t.get(b) === "idle" ? e(M, 3) : t.get(b) === "silent" ? e(N, 4) : e(P, -1);
	}), t.reset(E), t.append(e, E), t.pop();
}
// src/printer-list.svelte
var Gt = t.from_html("<p class=\"empty svelte-dp5kqg\"> </p>"), Kt = t.from_html("<li><input class=\"switch svelte-dp5kqg\" type=\"checkbox\"/> <button type=\"button\" class=\"pick svelte-dp5kqg\"><span class=\"top svelte-dp5kqg\"><span class=\"name svelte-dp5kqg\"> </span> <span class=\"state pe-mono svelte-dp5kqg\"> </span> <span class=\"connection svelte-dp5kqg\"><span aria-hidden=\"true\"></span> </span></span> <span class=\"index svelte-dp5kqg\"> </span></button></li>"), qt = t.from_html("<ul class=\"list svelte-dp5kqg\"></ul>"), Jt = t.from_html("<nav class=\"pane svelte-dp5kqg\"><h2 class=\"heading svelte-dp5kqg\"> </h2> <!></nav>"), Yt = {
	hash: "svelte-dp5kqg",
	code: ".pane.svelte-dp5kqg {display:flex;flex-direction:column;min-height:0;width:100%;overflow-y:auto;}.heading.svelte-dp5kqg {margin:0 0 8px;font-size:13px;font-weight:600;letter-spacing:0.04em;text-transform:uppercase;color:var(--pe-quiet);}.empty.svelte-dp5kqg {margin:0;padding:12px 0;color:var(--pe-quiet);}.list.svelte-dp5kqg {margin:0;padding:0;list-style:none;}.item.svelte-dp5kqg {display:flex;align-items:flex-start;gap:8px;border-left:3px solid transparent;padding:6px 4px 6px 5px;}.item.current.svelte-dp5kqg {border-left-color:var(--pe-accent);background:var(--pe-hover);}.switch.svelte-dp5kqg {margin-top:4px;width:16px;height:16px;accent-color:var(--pe-accent);}.switch.svelte-dp5kqg:disabled {cursor:not-allowed;}.pick.svelte-dp5kqg {flex:1;min-width:0;padding:0;border:0;background:none;color:inherit;font:inherit;text-align:left;cursor:pointer;}.pick.svelte-dp5kqg:hover {background:var(--pe-hover);}.top.svelte-dp5kqg {display:flex;align-items:baseline;gap:6px;flex-wrap:wrap;}.name.svelte-dp5kqg {font-weight:600;overflow-wrap:anywhere;}.state.svelte-dp5kqg {font-size:11px;letter-spacing:0.02em;color:var(--pe-ink);}.connection.svelte-dp5kqg {display:inline-flex;align-items:center;gap:4px;font-size:12px;color:var(--pe-quiet);}\n\n	/* A filled dot and a hollow one, each beside its word: colour is never the only signal. */.dot.svelte-dp5kqg {width:8px;height:8px;border-radius:50%;border:1px solid var(--pe-quiet);}.dot.filled.svelte-dp5kqg {background:var(--pe-ink);border-color:var(--pe-ink);}.index.svelte-dp5kqg {display:block;margin-top:2px;font-size:12px;color:var(--pe-quiet);}"
};
function Xt(e, n) {
	t.push(n, !0), t.append_styles(e, Yt);
	let r = s().t, i = t.derived(() => [...n.printers].sort((e, t) => e.name.toLowerCase().localeCompare(t.name.toLowerCase()))), a = (e) => e.can_toggle ? void 0 : r("printers.toggle_disabled");
	var o = Jt(), c = t.child(o), l = t.only_child(c, !0), u = t.sibling(c, 2), d = (e) => {
		var n = Gt(), i = t.only_child(n, !0);
		t.template_effect((e) => t.set_text(i, e), [() => r("printers.empty")]), t.append(e, n);
	}, f = (e) => {
		var o = qt();
		t.each(o, 21, () => t.get(i), (e) => e.id, (e, i) => {
			let o = t.derived(() => t.get(i).id === n.selectedId);
			var s = Kt();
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
				() => Mt(r, t.get(i), Date.now())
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
var Zt = t.from_html("<div class=\"failed svelte-yn6sw0\"><p class=\"svelte-yn6sw0\"> </p> <button type=\"button\" class=\"svelte-yn6sw0\"> </button></div>"), Qt = t.from_html("<p class=\"failure svelte-yn6sw0\"> </p>"), $t = t.from_html("<!> <!> <!>", 1), en = t.from_html("<div class=\"explorer svelte-yn6sw0\"><aside class=\"left svelte-yn6sw0\"><!></aside> <section class=\"right svelte-yn6sw0\"><!></section></div>"), tn = {
	hash: "svelte-yn6sw0",
	code: ".explorer.svelte-yn6sw0 {display:grid;grid-template-columns:minmax(300px, 360px) minmax(0, 1fr);gap:0;height:100%;min-height:0;}\n\n	/* The pane scrolls on its own, and a refresh in it never moves the grid (FR-105). */.left.svelte-yn6sw0 {display:flex;flex-direction:column;min-height:0;min-width:0;padding-right:16px;border-right:1px solid var(--pe-line);overflow-y:auto;}.right.svelte-yn6sw0 {display:flex;flex-direction:column;min-height:0;min-width:0;padding-left:16px;}.failed.svelte-yn6sw0 {padding:12px 0;}.failed.svelte-yn6sw0 p:where(.svelte-yn6sw0) {margin:0 0 8px;}.failed.svelte-yn6sw0 button:where(.svelte-yn6sw0) {padding:6px 12px;border:1px solid var(--pe-line-strong);border-radius:6px;background:var(--pe-panel);color:var(--pe-ink);font:inherit;cursor:pointer;}.failure.svelte-yn6sw0 {margin:8px 0 0;color:var(--pe-quiet);font-size:12px;}"
};
function nn(e, n) {
	t.push(n, !0), t.append_styles(e, tn);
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
		let t = I(n.params);
		t.set("printer", e), V(t);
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
	var k = en(), A = t.child(k), j = t.child(A), M = (e) => {
		var n = Zt(), r = t.child(n), i = t.only_child(r, !0), a = t.sibling(r, 2), s = t.only_child(a, !0);
		t.reset(n), t.template_effect((e, n) => {
			t.set_text(i, e), t.set_text(s, n);
		}, [() => o("state.error.title"), () => o("state.error.retry")]), t.delegated("click", a, () => void x()), t.append(e, n);
	}, N = (e) => {
		var n = $t(), r = t.first_child(n);
		Xt(r, {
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
			var n = Qt(), r = t.only_child(n, !0);
			t.template_effect((e) => t.set_text(r, e), [() => o("printers.toggle_failed")]), t.append(e, n);
		};
		t.if(i, (e) => {
			t.get(_) && e(a);
		}), Wt(t.sibling(i, 2), {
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
	jt(t.child(P), {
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
var rn = t.from_html("<div class=\"prusa-explorer\"><!></div>");
function an(e, n) {
	t.push(n, !0), r(() => ee());
	let i = t.derived(z);
	var a = rn(), o = t.child(a), s = (e) => {
		it(e, { get params() {
			return t.get(i).params;
		} });
	}, c = (e) => {
		de(e, {});
	}, l = (e) => {
		nn(e, { get params() {
			return t.get(i).params;
		} });
	};
	t.if(o, (e) => {
		t.get(i).screen === "details" ? e(s) : t.get(i).screen === "bridges" ? e(c, 1) : e(l, -1);
	}), t.reset(a), t.append(e, a), t.pop();
}
// src/index.ts
var on = e((e) => {
	o(e), e.register.page("files", an);
});
export { on as default };
