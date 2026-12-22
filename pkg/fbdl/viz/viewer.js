"use strict";

const $ = id => document.getElementById(id);
const bus = JSON.parse($("data").textContent);
const width = bus.Width;
const narrowScreen = window.matchMedia("(max-width: 720px)");
const pageSize = 32;
const colors = {
    Config:    ["#d9eaff", "#77a7e7", "#164f99"],
    Status:    ["#cff3e9", "#5abda5", "#065e4c"],
    Static:    ["#e8e1ff", "#ad98e9", "#54349d"],
    Mask:      ["#cdeff9", "#62b5cd", "#14556a"],
    Parameter: ["#ffe4c5", "#e7a354", "#843d0a"],
    Return:    ["#fff1b9", "#d9b945", "#745312"],
    IRQ:       ["#ffdee6", "#eb8fa4", "#9d2048"],
    Control:   ["#e6ecf5", "#92a3bb", "#34465d"],
    Unused:    ["#f3f6fa", "#c5d0dd", "#64748b"],
};

function element(tag, text, cls) {
    const node = document.createElement(tag);
    if (text !== undefined) node.textContent = text;
    if (cls) node.className = cls;
    return node;
}

function button(label, action, cls) {
    const node = element("button", label, cls);
    node.onclick = action;
    return node;
}

function dot(kind) {
    const node = element("i", "", "dot");
    const [fill, stroke] = colors[kind];
    node.style.background = fill;
    node.style.borderColor = stroke;
    return node;
}

const hex = n => "0x" + n.toString(16).toUpperCase().padStart(4, "0");
const range = (start, end) => hex(start) + " – " + hex(end);
const bits = (hi, lo) => hi === lo ? "[" + hi + "]" : "[" + hi + ":" + lo + "]";
const count = n => n.toLocaleString("en-US");
const blocks = [];

function indexBlocks(b, parents) {
    b.parents = parents;
    b.index = 0;
    blocks.push(b);
    for (const child of b.Subblocks || []) indexBlocks(child, [...parents, b]);
}

indexBlocks(bus, []);
let block = bus;
let base = 0;
let selected = null;
let page = 0;
let zoom = 1;

function instanceName(b) {
    return b.Name + (b.IsArray ? "[" + b.index + "]" : "");
}

function path(b) {
    return [...b.parents, b].map(instanceName).join(".");
}

function show(b, field = null) {
    block = b;
    selected = field;
    base = 0;
    $("path").replaceChildren(element("span", "Bus"));
    $("instances").replaceChildren();
    for (const part of [...b.parents, b]) {
        base += part.AddrSpace.Start + part.index * part.Sizes.Aligned;
        if (part !== b) {
            $("path").append(" / ", button(instanceName(part), () => show(part)));
        }
        if (part.Count > 1) {
            const label = element("label", part.Name + " index ");
            const input = element("input");
            input.type = "number";
            input.min = 0;
            input.max = part.Count - 1;
            input.value = part.index;
            input.onchange = () => {
                if (input.value && input.checkValidity()) {
                    part.index = input.valueAsNumber;
                    show(block, selected);
                } else input.value = part.index;
            };
            label.append(input, " of 0–" + input.max);
            $("instances").append(label);
        }
    }

    document.title = path(b) + " · FBDL register map";
    $("name").textContent = instanceName(b);
    $("range").textContent = b.Sizes.Aligned ? range(base, base + b.Sizes.Aligned - 1) : "Empty block";
    $("width").textContent = count(width) + " bits";
    $("registers").textContent = count(b.Sizes.Own);
    $("fields").textContent = count(b.Fields.length);
    const used = b.Fields.reduce((sum, f) => sum + f.Access.ItemWidth * f.Access.ItemCount, 0);
    $("util").textContent = b.Sizes.Own ? (100 * used / width / b.Sizes.Own).toFixed(1) + "%" : "—";

    renderTree();
    renderSpace();
    inspect();
    setPage(Math.floor((field?.Access?.StartAddr ?? field?.Addr ?? 0) / pageSize));
    if (field && !narrowScreen.matches) {
        const tile = $("diagram").querySelector('[aria-pressed="true"]');
        tile?.scrollIntoView({block: "nearest", inline: "nearest"});
    }
}

function renderTree() {
    const tree = $("tree");
    const query = $("search").value.trim().toLowerCase();
    tree.replaceChildren(element("h3", query ? "Search results" : "Blocks"));
    const matches = text => text.toLowerCase().includes(query);

    function add(b, f, name, detail) {
        const node = button("", () => show(b, f), "item");
        if (b === block && (!f || f === selected)) node.classList.add("active");
        if (f) node.append(dot(f.Kind || "Control"));
        else if (!query) node.style.paddingLeft = 10 + b.parents.length * 14 + "px";
        node.title = name + (detail ? " · " + detail : "");
        node.append(element("span", name), element("small", detail));
        tree.append(node);
    }

    for (const b of blocks) {
        if (matches(path(b))) add(b, null, query ? path(b) : instanceName(b), b.Count > 1 ? "× " + count(b.Count) : "");
    }
    if (!query) tree.append(element("h3", "Fields & controls"));
    for (const b of query ? blocks : [block]) {
        for (const f of [...b.Fields, ...b.Controls]) {
            const name = query ? path(b) + "." + f.Name : f.Name;
            if (!matches(name + " " + (f.Kind || f.Op))) continue;
            const a = f.Access;
            const detail = a ? (a.ItemCount > 1 ? count(a.ItemCount) + " × " : "") + count(a.ItemWidth) + " b" : f.Op;
            add(b, f, name, detail);
        }
    }
    if (tree.childElementCount === 1) tree.append(element("p", "No matches"));
}

function renderSpace() {
    const regions = $("regions");
    regions.replaceChildren();

    function region(start, end, label, child, cls) {
        if (end < start) return;
        const row = child ? button("", () => show(child)) : element("div");
        row.className = "region " + (cls || "");
        const length = end - start + 1;
        row.append(element("code", range(base + start, base + end)), label,
            element("small", count(length) + (length === 1 ? " register" : " registers")));
        regions.append(row);
    }

    let offset = block.Sizes.Own;
    region(0, offset - 1, "Local registers");
    for (const child of block.Subblocks || []) {
        const {Start, End} = child.AddrSpace;
        region(offset, Start - 1, "Alignment padding", null, "padding");
        region(Start, End, child.Name + (child.Count > 1 ? " × " + count(child.Count) : "") + " →", child);
        offset = End + 1;
    }
    region(offset, block.Sizes.Aligned - 1, "Alignment padding", null, "padding");
    if (block.Unmapped?.length) {
        regions.append(element("div", "No register assigned · " + block.Unmapped.join(", "), "region"));
    }
    $("space").hidden = !regions.childElementCount;
}

// Go indents each nonempty object and array on separate lines. Fold those
// lines directly so large integers and the spelling of JSON values survive.
function jsonSource(text) {
    const source = element("div", undefined, "json-source");
    source.tabIndex = 0;
    let parent = source;
    const lines = text.split("\n");
    for (const [i, line] of lines.entries()) {
        if (i > 0 && (line.endsWith("{") || line.endsWith("["))) {
            const group = element("details");
            group.append(element("summary", line));
            parent.append(group);
            parent = group;
        } else {
            parent.append(element("div", line));
            const end = line.trimStart();
            if (parent !== source && (end.startsWith("}") || end.startsWith("]"))) {
                parent.firstElementChild.dataset.fold = "…" + end;
                parent = parent.parentElement;
            }
        }
    }
    return source;
}

function inspect() {
    const panel = $("inspector");
    const title = element("h2", "", "key");
    panel.replaceChildren();
    if (selected) {
        panel.append(button("Clear selection", () => select(null)));
        title.append(dot(selected.Kind || "Control"), selected.Name);
    } else {
        title.append(instanceName(block));
    }
    panel.append(element("h3", "Source JSON"), title, jsonSource((selected || block).JSON));
    if (selected && narrowScreen.matches) panel.scrollIntoView({block: "nearest"});
}

function select(f) {
    selected = f;
    renderTree();
    inspect();
    draw();
}

// Intersect this register with the repeating group that contains it.
// Only visit items crossing this row, including a partial first or last item.
function pieces(f, addr) {
    const a = f.Access;
    const offset = addr - a.StartAddr;
    const group = Math.floor(offset / f.RegsPerGroup);
    const first = group * f.ItemsPerGroup;
    const start = (offset % f.RegsPerGroup) * width - a.StartBit;
    const end = Math.min(start + width, Math.min(f.ItemsPerGroup, a.ItemCount - first) * a.ItemWidth);
    const from = Math.max(0, Math.floor(start / a.ItemWidth));
    const to = Math.ceil(end / a.ItemWidth);
    // Extremely wide buses can contain more items than drawable pixels.
    if (to - from > 1024) {
        const label = f.Name + "[" + (first + from) + "…" + (first + to - 1) + "]";
        return [{f, lo: Math.max(0, -start), hi: end - start - 1, label}];
    }
    const result = [];
    for (let i = from; i < to; i++) {
        const bit = i * a.ItemWidth - start;
        const lo = Math.max(0, bit);
        const hi = Math.min(width, bit + a.ItemWidth) - 1;
        let label = f.Name;
        if (a.Type.startsWith("Array")) label += "[" + (first + i) + "]";
        if (hi - lo + 1 < a.ItemWidth) label += bits(hi - bit, lo - bit);
        result.push({f, lo, hi, label});
    }
    return result;
}

function setPage(n) {
    const pages = Math.ceil(block.Sizes.Own / pageSize);
    page = Math.max(0, Math.min(n, pages - 1));
    $("page").max = pages;
    $("page").value = page + 1;
    $("pages").textContent = "of " + count(pages);
    $("pager").hidden = pages <= 1;
    $("map").hidden = !pages;
    $("export").disabled = !pages;
    $("prev").disabled = !page;
    $("next").disabled = page + 1 >= pages;
    $("diagram").scrollTop = 0;
    $("diagram").scrollLeft = 0;
    draw();
}

function pageRows() {
    const first = page * pageSize;
    const last = Math.min(first + pageSize, block.Sizes.Own);
    const rows = Array.from({length: last - first}, (_, i) => ({addr: first + i, fields: [], controls: []}));
    for (const f of block.Fields) {
        const a = f.Access;
        for (let addr = Math.max(first, a.StartAddr); addr <= Math.min(last - 1, a.EndAddr); addr++) {
            for (const piece of pieces(f, addr)) rows[addr - first].fields.push(piece);
        }
    }
    for (const c of block.Controls) {
        if (c.Addr >= first && c.Addr < last) rows[c.Addr - first].controls.push(c);
    }
    return rows;
}

function svg(parent, tag, attrs, text) {
    const node = document.createElementNS("http://www.w3.org/2000/svg", tag);
    for (const [k, v] of Object.entries(attrs)) node.setAttribute(k, v);
    if (text !== undefined) node.textContent = text;
    if (parent) parent.append(node);
    return node;
}

function caption(parent, x, y, text, size = 12, color = "#53657b", anchor = "middle") {
    return svg(parent, "text", {x, y, "text-anchor": anchor, "font-size": size, fill: color}, text);
}

function tile(parent, x, y, w, h, kind, label, title, f) {
    const group = svg(parent, "g", {});
    svg(group, "title", {}, title);
    const [fill, stroke, ink] = colors[kind];
    const active = f && selected === f;
    svg(group, "rect", {
        x: x + 1, y, width: Math.max(0.5, w - 2), height: h, rx: Math.min(4, w / 4),
        fill, stroke: active ? ink : stroke, "stroke-width": active ? 2.5 : 1,
    });
    const limit = Math.floor((w - 6) / 7.5);
    if (limit > 0) {
        let name = label;
        if (name.length > limit && name.includes("[")) {
            const suffix = name.slice(name.indexOf("["));
            if (suffix.length < limit) name = "…" + suffix;
        }
        if (name.length > limit) name = name.slice(0, limit - 1) + "…";
        const text = caption(group, x + w / 2, y + h / 2 + 4, name, 12, ink);
        if (f) text.setAttribute("font-weight", "bold");
    }
    if (!f) return;
    group.setAttribute("role", "button");
    group.setAttribute("aria-pressed", String(active));
    group.setAttribute("tabindex", "0");
    group.setAttribute("aria-label", title);
    group.onclick = () => select(f);
    group.onkeydown = e => {
        if (e.key === "Enter" || e.key === " ") {
            e.preventDefault();
            const index = [...parent.querySelectorAll("g[role]")].indexOf(group);
            select(f);
            $("diagram").querySelectorAll("g[role]")[index]?.focus();
        }
    };
}

function draw() {
    const diagram = $("diagram");
    if (!block.Sizes.Own) return;
    const rows = pageRows();
    const left = 44 + 8 * hex(base + block.Sizes.Own - 1).length;
    const actions = rows.flatMap(row => row.controls);
    const actionWidth = actions.reduce((w, c) => Math.max(w, Math.min(280, 88 + 8 * c.Name.length)), 0);
    const available = diagram.clientWidth - left - 24;
    const stacked = available - actionWidth < 390;
    const column = stacked ? 0 : actionWidth;
    const grid = Math.max(150, available - column) * zoom;
    const step = grid / width;
    const right = left + grid;
    const total = right + column + 24;
    const image = svg(null, "svg", {width: total, "font-family": "DejaVu Sans Mono, monospace"});
    svg(image, "title", {}, path(block) + " register map");
    caption(image, 20, 28, "Address", 12, "#53657b", "start");
    if (column) caption(image, right + 16, 28, "On access", 12, "#53657b", "start");

    // Sparse numbering keeps the ruler legible on wide buses.
    const spacing = Math.max(1, 2 ** Math.ceil(Math.log2(((width - 1).toString().length * 7 + 4) / step)));
    for (let bit = 0; bit < width; bit += spacing) {
        if (bit < width - 1 && width - 1 - bit < spacing * 0.75) continue;
        caption(image, right - step * (bit + 0.5), 28, bit, 11);
    }
    if ((width - 1) % spacing) caption(image, left + step / 2, 28, width - 1, 11);
    const tick = Math.max(1, spacing / 4);
    for (let bit = 0; bit <= width; bit += tick) {
        const x = right - bit * step;
        svg(image, "path", {d: "M" + x + " 42v-" + (bit % 8 ? 4 : 9), stroke: "#afbed1"});
    }

    const kinds = new Set();
    let y = 46;
    for (const row of rows) {
        const addr = hex(base + row.addr);
        const controlHeight = row.controls.length * 28;
        const height = stacked ? 40 : Math.max(40, controlHeight - 4);
        caption(image, 20, y + height / 2 + 4, addr, 13, "#293f59", "start");

        function gap(lo, hi) {
            if (hi < lo) return;
            const kind = !row.fields.length && row.controls.length ? "Control" : "Unused";
            kinds.add(kind);
            const label = kind === "Control" ? "Control only" : "Unused";
            tile(image, right - (hi + 1) * step, y, (hi - lo + 1) * step, height, kind,
                label, addr + bits(hi, lo) + " · " + label);
        }

        let next = 0;
        for (const p of row.fields.sort((a, b) => a.lo - b.lo)) {
            gap(next, p.lo - 1);
            const {f, label, hi, lo} = p;
            kinds.add(f.Kind);
            const title = [label, f.Kind, addr + bits(hi, lo), f.Access.Type].join(" · ") + (f.Doc ? "\n" + f.Doc : "");
            tile(image, right - (hi + 1) * step, y, (hi - lo + 1) * step, height, f.Kind, label, title, f);
            next = hi + 1;
        }
        gap(next, width - 1);
        row.controls.forEach((c, i) => {
            kinds.add("Control");
            const label = c.Op + " → " + c.Name;
            const top = stacked ? height + 4 : (height - controlHeight + 4) / 2;
            tile(image, stacked ? left : right + 15, y + top + i * 28,
                stacked ? grid : column - 15, 24, "Control", label, addr + " · " + label + (c.Doc ? "\n" + c.Doc : ""), c);
        });
        y += height + 8 + (stacked ? controlHeight : 0);
    }
    image.setAttribute("height", y + 2);
    diagram.replaceChildren(image);
    $("legend").replaceChildren();
    for (const kind of Object.keys(colors)) {
        if (!kinds.has(kind)) continue;
        const key = element("span", "", "key");
        key.append(dot(kind), kind);
        $("legend").append(key);
    }
}

function exportSVG() {
    const image = $("diagram").firstChild.cloneNode(true);
    for (const tile of image.querySelectorAll("g[role]")) {
        tile.removeAttribute("role");
        tile.removeAttribute("aria-pressed");
        tile.removeAttribute("tabindex");
    }
    const w = image.width.baseVal.value;
    const h = image.height.baseVal.value;
    const title = path(block) + " · " + width + "-bit register map · Page " + (page + 1);
    const keys = [...$("legend").children].map(el => el.textContent);
    const outWidth = Math.max(w, title.length * 10 + 40, keys.length * 112 + 40);
    const out = svg(null, "svg", {width: outWidth, height: h + 92, "font-family": "sans-serif"});
    svg(out, "rect", {width: "100%", height: "100%", fill: "white"});
    caption(out, 20, 29, title, 16, "#152840", "start");
    image.setAttribute("y", 38);
    out.append(image);
    keys.forEach((kind, i) => {
        const x = 20 + i * 112;
        svg(out, "rect", {x, y: h + 58, width: 12, height: 12, fill: colors[kind][0], stroke: colors[kind][1]});
        caption(out, x + 18, h + 69, kind, 12, "#34465d", "start");
    });
    const file = new Blob([new XMLSerializer().serializeToString(out)], {type: "image/svg+xml"});
    const link = element("a");
    link.href = URL.createObjectURL(file);
    link.download = path(block) + "-" + (page + 1) + ".svg";
    link.click();
    setTimeout(() => URL.revokeObjectURL(link.href), 10000);
}

function setZoom(value) {
    zoom = Math.max(1, Math.min(16, value));
    $("minus").disabled = zoom === 1;
    $("plus").disabled = zoom === 16;
    $("fit").textContent = zoom === 1 ? "Fit" : Math.round(100 * zoom) + "%";
    if (zoom === 1) $("diagram").scrollLeft = 0;
    draw();
}

function setupDivider(handle) {
    const horizontal = handle.getAttribute("aria-orientation") === "horizontal";
    const workspace = document.querySelector(".workspace");
    const sidebar = workspace.querySelector("aside");
    const size = () => horizontal ? $("inspector").offsetHeight : sidebar.offsetWidth;
    const position = e => horizontal ? e.clientY : e.clientX;
    // The inspector sits above the divider in the stacked mobile layout.
    const direction = () => horizontal && !narrowScreen.matches ? -1 : 1;
    const minimum = horizontal ? 125 : 240;
    let maximum;
    let property;
    let startSize, startPosition;

    function resize(value) {
        const pixels = Math.max(minimum, Math.min(maximum, Math.round(value)));
        workspace.style.setProperty(property, pixels + "px");
        handle.setAttribute("aria-valuenow", pixels);
    }

    function updateLimits() {
        if (horizontal) {
            maximum = narrowScreen.matches ? Math.max(minimum, window.innerHeight - 80) : sidebar.clientHeight - 150;
            property = narrowScreen.matches ? "--mobile-inspector-height" : "--inspector-height";
        } else {
            if (narrowScreen.matches) return;
            maximum = workspace.clientWidth - 400;
            property = "--sidebar-width";
        }
        handle.setAttribute("aria-valuemin", minimum);
        handle.setAttribute("aria-valuemax", maximum);
        const current = size();
        if (current < minimum || current > maximum) resize(current);
        else handle.setAttribute("aria-valuenow", current);
    }

    handle.onpointerdown = e => {
        if (e.button !== 0 || !e.isPrimary) return;
        handle.setPointerCapture(e.pointerId);
        startSize = size();
        startPosition = position(e);
    };

    handle.onpointermove = e => {
        if (!e.isPrimary || !handle.hasPointerCapture(e.pointerId)) return;
        resize(startSize + direction() * (position(e) - startPosition));
    };

    handle.onkeydown = e => {
        const arrows = horizontal ? ["ArrowUp", "ArrowDown"] : ["ArrowLeft", "ArrowRight"];
        if (!arrows.includes(e.key)) return;
        e.preventDefault();
        resize(size() + direction() * (e.key === arrows[0] ? -10 : 10));
    };

    handle.ondblclick = () => {
        workspace.style.removeProperty(property);
        updateLimits();
    };

    window.addEventListener("resize", updateLimits);
    updateLimits();
}

setupDivider($("resize-width"));
setupDivider($("resize-height"));

$("minus").onclick = () => setZoom(zoom / 1.5);
$("plus").onclick = () => setZoom(zoom * 1.5);
$("fit").onclick = () => setZoom(1);
$("export").onclick = exportSVG;
$("search").oninput = renderTree;
$("prev").onclick = () => setPage(page - 1);
$("next").onclick = () => setPage(page + 1);
$("page").onchange = e => setPage(Math.floor(Number(e.target.value)) - 1);

// Redraw only on width changes. Drawing can itself change the diagram height.
let diagramWidth = 0;
const observer = new ResizeObserver(() => {
    const current = $("diagram").clientWidth;
    if (current === diagramWidth) return;
    diagramWidth = current;
    draw();
});

observer.observe($("diagram"));
$("minus").disabled = true;
show(bus);
