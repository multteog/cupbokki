// One record per occupied cell in sorted order. The first word is the exclusive
// end of its slots, followed by three [start, end) neighbor runs. Missing rows
// use empty runs. Keep rows separate to preserve SIMD lane order on each pass.
export const GROUP_WORDS = 7;

export function build(groups, cellStart, columns, rows) {
    let group = 0;
    for (let row = 0; row < rows; row += 1) {
        const firstRow = Math.max(0, row - 1);
        const lastRow = Math.min(rows - 1, row + 1);
        for (let column = 0; column < columns; column += 1) {
            const cell = row * columns + column;
            const slotEnd = cellStart[cell + 1];
            if (slotEnd === cellStart[cell]) continue;
            const firstColumn = Math.max(0, column - 1);
            const endColumn = Math.min(columns, column + 2);
            groups[group] = slotEnd;
            let offset = group + 1;
            for (let r = firstRow; r <= lastRow; r += 1) {
                groups[offset++] = cellStart[r * columns + firstColumn];
                groups[offset++] = cellStart[r * columns + endColumn];
            }
            group += GROUP_WORDS;
            while (offset < group) groups[offset++] = 0;
        }
    }
}
