import { familyOf } from './fonts.js';

export function createCanvases(makeCanvas, { loadImage, dump } = {}) {
    const canvases = new Map();
    let shown = null;

    function make(id, width, height) {
        const el = makeCanvas(width, height);
        const c = { el, ctx: el.getContext('2d'), attrs: initialAttrs(width, height) };
        canvases.set(id, c);
        return c;
    }

    function applyAll({ width, height, ops }) {
        if (!canvases.has(0)) make(0, width, height);
        for (const { canvas, op, args } of ops) {
            if (op === 'new') make(canvas, args[0], args[1]);
            else if (canvases.has(canvas)) apply(canvases.get(canvas), op, args);
        }
    }

    function draw(batch) {
        applyAll({ ...batch, ops: batch.ops.slice(batch.applied ?? 0) });
        const main = canvases.get(0).el;
        if (!shown) shown = makeCanvas(main.width, main.height);
        const ctx = shown.getContext('2d');
        ctx.clearRect(0, 0, shown.width, shown.height);
        ctx.drawImage(main, 0, 0);
        return shown;
    }

    async function read(request) {
        applyAll(request);
        try {
            return { values: await answer(request) };
        } catch (err) {
            return { error: err?.message ?? String(err) };
        }
    }

    async function answer({ canvas, op, args }) {
        if (op === 'new') return newFromImage(canvas, args[0]);
        const c = canvases.get(canvas);
        if (!c) throw new Error(`canvas ${canvas} is not on this Player`);
        switch (op) {
            case 'measureText': return measure(c, args[0]);
            case 'pixel': return [...c.ctx.getImageData(args[0], args[1], 1, 1).data];
            case 'dump':
                if (!dump) throw new Error('unexpected error');
                await dump(c.el, ...args);
                return [true];
        }
        throw new Error(`no read named ${op}`);
    }

    async function newFromImage(id, src) {
        let image;
        try {
            image = await loadImage(src);
        } catch {
            throw new Error(`${src} is invalid or cannot be read`);
        }
        make(id, image.width, image.height).ctx.drawImage(image, 0, 0);
        return [image.width, image.height];
    }

    function apply(c, op, args) {
        if (op in ATTRS) {
            const [name, whole] = ATTRS[op];
            c.attrs[name] = whole ? args : args[0];
            return;
        }
        const { ctx, attrs } = c;
        switch (op) {
            case 'clear': return clear(ctx, attrs, args);
            case 'pixel': return pixel(ctx, args);
            case 'compose': return clipped(ctx, attrs, () => compose(ctx, canvases.get(args[2]), args));
        }
        const primitive = PRIMITIVES[op];
        if (primitive) clipped(ctx, attrs, () => primitive(ctx, attrs, args));
    }

    return { draw, read };
}

function measure(c, text) {
    c.ctx.save();
    if (c.attrs.font) c.ctx.font = fontOf(c.attrs.font);
    c.ctx.textBaseline = 'top';
    const m = c.ctx.measureText(text);
    c.ctx.restore();
    return [Math.ceil(m.width), Math.ceil(textHeight(m, c.attrs))];
}

function textHeight(metrics, attrs) {
    const { fontBoundingBoxAscent: up, fontBoundingBoxDescent: down } = metrics;
    return Number.isFinite(up) && Number.isFinite(down) ? up + down : attrs.font?.[1] ?? 0;
}

const ATTRS = {
    attrColor: ['color', true], attrFont: ['font', true], attrClip: ['clip', true], attrCrop: ['crop', true],
    attrFlip: ['flip', true], attrOpacity: ['opacity', false], attrRotation: ['rotation', false], attrScale: ['scale', true],
};

function initialAttrs(width, height) {
    return {
        color: [0, 0, 0, 255], font: null, clip: [0, 0, width, height], crop: [0, 0, width, height],
        flip: [false, false], opacity: 255, rotation: 0, scale: [width, height], size: [width, height],
    };
}

const rgba = ([r, g, b, a]) => `rgba(${r}, ${g}, ${b}, ${a / 255})`;

function fontOf([face, size, style]) {
    const css = { bold: 'bold', italic: 'italic', 'bold-italic': 'italic bold' }[style];
    const faces = face ? `"${familyOf(face)}", "Noto Sans", sans-serif` : '"Noto Sans", sans-serif';
    return `${css ? `${css} ` : ''}${size}px ${faces}`;
}

function clipped(ctx, attrs, paint) {
    ctx.save();
    ctx.beginPath();
    ctx.rect(...attrs.clip);
    ctx.clip();
    ctx.fillStyle = ctx.strokeStyle = rgba(attrs.color);
    ctx.lineWidth = 1;
    if (attrs.font) ctx.font = fontOf(attrs.font);
    ctx.textBaseline = 'top';
    paint();
    ctx.restore();
}

const centre = (v) => v + 0.5;

const PRIMITIVES = {
    drawLine(ctx, _, [x1, y1, x2, y2]) {
        ctx.beginPath();
        ctx.moveTo(centre(x1), centre(y1));
        ctx.lineTo(centre(x2), centre(y2));
        ctx.stroke();
    },
    drawRect(ctx, _, [mode, x, y, w, h]) {
        if (mode === 'frame') ctx.strokeRect(centre(x), centre(y), Math.max(w - 1, 0), Math.max(h - 1, 0));
        else ctx.fillRect(x, y, w, h);
    },
    drawRoundRect(ctx, _, [mode, x, y, w, h, arcW, arcH]) {
        ctx.beginPath();
        ctx.roundRect(x, y, w, h, [{ x: arcW / 2, y: arcH / 2 }]);
        if (mode === 'frame') ctx.stroke();
        else ctx.fill();
    },
    drawPolygon(ctx, _, [mode, ...xy]) {
        ctx.beginPath();
        for (let i = 0; i + 1 < xy.length; i += 2) ctx.lineTo(centre(xy[i]), centre(xy[i + 1]));
        if (mode !== 'open') ctx.closePath();
        if (mode === 'fill') ctx.fill();
        else ctx.stroke();
    },
    drawEllipse(ctx, _, [mode, xc, yc, w, h, from, to]) {
        const rad = (deg) => ((deg - 90) * Math.PI) / 180;
        ctx.beginPath();
        if (mode === 'fill' && Math.abs(to - from) < 360) ctx.moveTo(xc, yc);
        ctx.ellipse(xc, yc, w / 2, h / 2, 0, rad(from), rad(to));
        if (mode === 'fill') {
            ctx.closePath();
            ctx.fill();
        } else ctx.stroke();
    },
    drawText(ctx, _, [x, y, text]) {
        ctx.fillText(text, x, y);
    },
    drawTextRect(ctx, attrs, [x, y, w, h, text, align]) {
        const dy = textHeight(ctx.measureText('Mg'), attrs);
        let lineY = y;
        for (const { line, broken } of wrap(ctx, text, w)) {
            if (lineY + dy > y + h) return;
            if (align === 'justify' && broken) justify(ctx, line, x, lineY, w);
            else {
                const dx = ctx.measureText(line).width;
                ctx.fillText(line, align === 'center' ? x + (w - dx) / 2 : align === 'right' ? x + w - dx : x, lineY);
            }
            lineY += dy;
        }
    },
};

function wrap(ctx, text, w) {
    const fits = (s) => ctx.measureText(s).width <= w;
    const lines = [];
    for (const paragraph of text.replaceAll('\t', '    ').replace(/[\x00-\x08\x0b-\x1f]/g, '').split('\n')) {
        let line = '';
        for (const word of paragraph.split(' ')) {
            const next = line ? `${line} ${word}` : word;
            if (fits(next) || !line) line = next;
            else {
                lines.push({ line: line.trimEnd(), broken: true });
                line = word;
            }
        }
        lines.push({ line: line.trimEnd(), broken: false });
    }
    return lines;
}

function justify(ctx, line, x, y, w) {
    const words = line.split(' ').filter(Boolean);
    const widths = words.map((word) => ctx.measureText(word).width);
    const gap = words.length > 1 ? (w - widths.reduce((a, b) => a + b, 0)) / (words.length - 1) : 0;
    let wordX = x;
    words.forEach((word, i) => {
        ctx.fillText(word, wordX, y);
        wordX += widths[i] + gap;
    });
}

function clear(ctx, attrs, [x, y, w, h]) {
    ctx.clearRect(x, y, w, h);
    ctx.fillStyle = rgba(attrs.color);
    ctx.fillRect(x, y, w, h);
}

function pixel(ctx, [x, y, r, g, b, a]) {
    const image = ctx.createImageData(1, 1);
    image.data.set([r, g, b, a]);
    ctx.putImageData(image, x, y);
}

function compose(ctx, src, [x, y, , sx, sy, sw, sh]) {
    if (!src || sw <= 0 || sh <= 0) return;
    const { flip, opacity, rotation, scale, size } = src.attrs;
    const dw = size[0] ? (sw * scale[0]) / size[0] : 0;
    const dh = size[1] ? (sh * scale[1]) / size[1] : 0;
    const turned = rotation % 180 !== 0;
    const [bw, bh] = turned ? [dh, dw] : [dw, dh];
    ctx.globalAlpha = opacity / 255;
    ctx.translate(x + bw / 2, y + bh / 2);
    ctx.rotate((rotation * Math.PI) / 180);
    ctx.scale(flip[0] ? -1 : 1, flip[1] ? -1 : 1);
    ctx.drawImage(src.el, sx, sy, sw, sh, -dw / 2, -dh / 2, dw, dh);
}
