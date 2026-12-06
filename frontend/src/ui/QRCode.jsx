import React, { useMemo } from "react";

const DATA_CW = [0, 16, 28, 44, 64, 86, 108, 124, 154, 182];
const MAX_BYTES = [0, 14, 26, 42, 62, 84, 106, 122, 152, 180];
const ALIGN = [[], [], [6, 18], [6, 22], [6, 26], [6, 30], [6, 34], [6, 22, 38], [6, 24, 42], [6, 26, 46]];
const VER_BITS = { 7: 0x07c94, 8: 0x085bc, 9: 0x09a99 };
const BLOCKS = [
    null,
    [[1, 16, 10]],
    [[1, 28, 16]],
    [[1, 44, 26]],
    [[2, 32, 18]],
    [[2, 43, 24]],
    [[4, 27, 16]],
    [[4, 31, 18]],
    [[2, 38, 22], [2, 39, 22]],
    [[3, 36, 22], [2, 37, 22]],
];

const EXP = new Uint8Array(512);
const LOG = new Uint8Array(256);
for (let i = 0, x = 1; i < 255; i++) {
    EXP[i] = x;
    EXP[i + 255] = x;
    LOG[x] = i;
    x = x & 0x80 ? (x << 1) ^ 0x11d : x << 1;
}

function gfMul(a, b) {
    return a && b ? EXP[LOG[a] + LOG[b]] : 0;
}

function rsECC(data, eccLen) {
    let gen = [1];
    for (let i = 0; i < eccLen; i++) {
        const next = new Array(gen.length + 1).fill(0);
        for (let j = 0; j < gen.length; j++) {
            next[j] ^= gen[j];
            next[j + 1] ^= gfMul(gen[j], EXP[i]);
        }
        gen = next;
    }
    const rem = new Uint8Array(eccLen);
    for (const byte of data) {
        const factor = byte ^ rem[0];
        rem.copyWithin(0, 1);
        rem[eccLen - 1] = 0;
        for (let j = 0; j < eccLen; j++) {
            rem[j] ^= gfMul(gen[j + 1], factor);
        }
    }
    return rem;
}

function encodeCodewords(text) {
    const bytes = new TextEncoder().encode(text);
    const ver = MAX_BYTES.findIndex((cap, i) => i > 0 && bytes.length <= cap);
    if (ver < 1) return null;

    const bits = [];
    const push = (val, len) => {
        for (let i = len - 1; i >= 0; i--) bits.push((val >> i) & 1);
    };
    push(0b0100, 4);
    push(bytes.length, 8);
    for (const b of bytes) push(b, 8);

    const totalBits = DATA_CW[ver] * 8;
    push(0, Math.min(4, totalBits - bits.length));
    while (bits.length % 8) bits.push(0);

    const data = [];
    for (let i = 0; i < bits.length; i += 8) {
        let byte = 0;
        for (let j = 0; j < 8; j++) byte = (byte << 1) | bits[i + j];
        data.push(byte);
    }
    for (let i = 0; data.length < DATA_CW[ver]; i++) {
        data.push(i % 2 === 0 ? 0xec : 0x11);
    }

    const dBlocks = [];
    const eBlocks = [];
    let offset = 0;
    for (const [count, dLen, eLen] of BLOCKS[ver]) {
        for (let k = 0; k < count; k++) {
            const slice = data.slice(offset, offset + dLen);
            offset += dLen;
            dBlocks.push(slice);
            eBlocks.push(rsECC(slice, eLen));
        }
    }

    const stream = [];
    const maxD = Math.max(...dBlocks.map((b) => b.length));
    for (let i = 0; i < maxD; i++) {
        for (const b of dBlocks) if (i < b.length) stream.push(b[i]);
    }
    const maxE = Math.max(...eBlocks.map((b) => b.length));
    for (let i = 0; i < maxE; i++) {
        for (const b of eBlocks) if (i < b.length) stream.push(b[i]);
    }
    return { ver, stream };
}

function buildBaseMatrix(ver) {
    const size = ver * 4 + 17;
    const mat = Array.from({ length: size }, () => new Uint8Array(size));
    const res = Array.from({ length: size }, () => new Uint8Array(size));
    const set = (r, c, v) => {
        if (r < 0 || c < 0 || r >= size || c >= size) return;
        mat[r][c] = v ? 1 : 0;
        res[r][c] = 1;
    };
    const finder = (r0, c0) => {
        for (let dr = -1; dr <= 7; dr++) {
            for (let dc = -1; dc <= 7; dc++) {
                const inOuter = dr >= 0 && dr <= 6 && dc >= 0 && dc <= 6;
                const onBorder = dr === 0 || dr === 6 || dc === 0 || dc === 6;
                const inCenter = dr >= 2 && dr <= 4 && dc >= 2 && dc <= 4;
                set(r0 + dr, c0 + dc, inOuter && (onBorder || inCenter));
            }
        }
    };
    finder(0, 0);
    finder(0, size - 7);
    finder(size - 7, 0);

    for (const r of ALIGN[ver]) {
        for (const c of ALIGN[ver]) {
            if (res[r][c]) continue;
            for (let dr = -2; dr <= 2; dr++) {
                for (let dc = -2; dc <= 2; dc++) {
                    set(r + dr, c + dc, Math.max(Math.abs(dr), Math.abs(dc)) !== 1);
                }
            }
        }
    }
    for (let i = 8; i < size - 8; i++) {
        set(6, i, i % 2 === 0);
        set(i, 6, i % 2 === 0);
    }
    set(4 * ver + 9, 8, 1);

    for (let i = 0; i < 9; i++) {
        if (i !== 6) {
            res[8][i] = 1;
            res[i][8] = 1;
        }
    }
    for (let i = 0; i < 8; i++) {
        res[8][size - 1 - i] = 1;
        res[size - 1 - i][8] = 1;
    }
    if (ver >= 7) {
        const vb = VER_BITS[ver];
        for (let i = 0; i < 18; i++) {
            const bit = (vb >> i) & 1;
            set(Math.floor(i / 3), size - 11 + (i % 3), bit);
            set(size - 11 + (i % 3), Math.floor(i / 3), bit);
        }
    }
    return { size, mat, res };
}

function formatBits(mask) {
    // ECC Level M = 00 -> старшие 2 бита 0, затем 3 бита маски.
    let rem = mask << 10;
    for (let i = 14; i >= 10; i--) {
        if ((rem >> i) & 1) rem ^= 0x537 << (i - 10);
    }
    return ((mask << 10) | rem) ^ 0x5412;
}

const MASKS = [
    (r, c) => (r + c) % 2 === 0,
    (r) => r % 2 === 0,
    (_, c) => c % 3 === 0,
    (r, c) => (r + c) % 3 === 0,
    (r, c) => (Math.floor(r / 2) + Math.floor(c / 3)) % 2 === 0,
    (r, c) => ((r * c) % 2) + ((r * c) % 3) === 0,
    (r, c) => (((r * c) % 2) + ((r * c) % 3)) % 2 === 0,
    (r, c) => (((r + c) % 2) + ((r * c) % 3)) % 2 === 0,
];

function penalty(mat, size) {
    let score = 0;
    let dark = 0;
    const hasFinderLike = (line, i) => {
        const a = [1, 0, 1, 1, 1, 0, 1, 0, 0, 0, 0];
        const b = [0, 0, 0, 0, 1, 0, 1, 1, 1, 0, 1];
        return a.every((v, k) => line[i + k] === v) || b.every((v, k) => line[i + k] === v);
    };

    for (let r = 0; r < size; r++) {
        let runR = 1;
        let runC = 1;
        const col = new Uint8Array(size);
        for (let c = 0; c < size; c++) {
            dark += mat[r][c];
            col[c] = mat[c][r];
            if (c > 0) {
                if (mat[r][c] === mat[r][c - 1]) runR++;
                else { if (runR >= 5) score += runR - 2; runR = 1; }
                if (mat[c][r] === mat[c - 1][r]) runC++;
                else { if (runC >= 5) score += runC - 2; runC = 1; }
            }
            if (r < size - 1 && c < size - 1) {
                const v = mat[r][c];
                if (v === mat[r][c + 1] && v === mat[r + 1][c] && v === mat[r + 1][c + 1]) score += 3;
            }
        }
        if (runR >= 5) score += runR - 2;
        if (runC >= 5) score += runC - 2;
        for (let i = 0; i <= size - 11; i++) {
            if (hasFinderLike(mat[r], i)) score += 40;
            if (hasFinderLike(col, i)) score += 40;
        }
    }
    const pct = (dark * 100) / (size * size);
    score += Math.floor(Math.abs(pct - 50) / 5) * 10;
    return score;
}

function makeQR(text) {
    const encoded = encodeCodewords(text);
    if (!encoded) return null;
    const { ver, stream } = encoded;
    const { size, mat, res } = buildBaseMatrix(ver);

    let bitIdx = 0;
    let up = true;
    for (let col = size - 1; col > 0; col -= 2) {
        if (col === 6) col--;
        for (let i = 0; i < size; i++) {
            const r = up ? size - 1 - i : i;
            for (let dc = 0; dc < 2; dc++) {
                const c = col - dc;
                if (!res[r][c]) {
                    const byte = stream[bitIdx >> 3] ?? 0;
                    mat[r][c] = (byte >> (7 - (bitIdx & 7))) & 1;
                    bitIdx++;
                }
            }
        }
        up = !up;
    }

    let best = null;
    let bestScore = Infinity;
    for (let m = 0; m < 8; m++) {
        const candidate = mat.map((row) => new Uint8Array(row));
        const fn = MASKS[m];
        for (let r = 0; r < size; r++) {
            for (let c = 0; c < size; c++) {
                if (!res[r][c] && fn(r, c)) candidate[r][c] ^= 1;
            }
        }
        const fmt = formatBits(m);
        for (let i = 0; i < 15; i++) {
            const bit = (fmt >> i) & 1;
            if (i < 6) candidate[i][8] = bit;
            else if (i === 6) candidate[7][8] = bit;
            else if (i === 7) candidate[8][8] = bit;
            else if (i === 8) candidate[8][7] = bit;
            else candidate[8][14 - i] = bit;

            if (i < 8) candidate[8][size - 1 - i] = bit;
            else candidate[size - 15 + i][8] = bit;
        }
        const s = penalty(candidate, size);
        if (s < bestScore) {
            bestScore = s;
            best = candidate;
        }
    }
    return { size, matrix: best };
}

export function QRCode({ value, size = 160, label = "QR-код" }) {
    const qr = useMemo(() => makeQR(value), [value]);
    if (!qr) return null;

    let path = "";
    for (let r = 0; r < qr.size; r++) {
        for (let c = 0; c < qr.size; c++) {
            if (qr.matrix[r][c]) path += `M${c} ${r}h1v1h-1z`;
        }
    }

    return (
        <div className="qr-frame">
            <svg
                width={size}
                height={size}
                viewBox={`-4 -4 ${qr.size + 8} ${qr.size + 8}`}
                role="img"
                aria-label={label}
                shapeRendering="crispEdges"
            >
                <rect x="-4" y="-4" width={qr.size + 8} height={qr.size + 8} fill="#ffffff" />
                <path d={path} fill="#172038" />
            </svg>
        </div>
    );
}