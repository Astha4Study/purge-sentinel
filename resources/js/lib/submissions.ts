export const BATCH_SIZE = 20;
export const SEND_DELAY = 3000;
export const SEND_DELAY_JITTER = 3000;
export const BATCH_DELAY = 5000;
export const BATCH_DELAY_JITTER = 4000;
export const SINGLE_LIMIT = 140;
export const MAX_LOG = 1000;

export type LogEntry = {
    at: string;
    url: string;
    ok: boolean;
    text: string;
    note?: string;
};

export type Progress = {
    done: number;
    total: number;
    ok: number;
    fail: number;
};

export type SubmissionResponse = {
    ok?: boolean;
    output?: string;
    note?: string;
};

export const sleep = (ms: number) => new Promise((resolve) => setTimeout(resolve, ms));

// jitteredSleep waits a random time in [base, base + jitter] so request timing
// is not perfectly periodic, which would look like a bot.
export const jitteredSleep = (base: number, jitter: number) => sleep(base + Math.floor(Math.random() * jitter));

export const clock = () => new Date().toLocaleTimeString('id-ID', { hour12: false });

export const parseLinks = (text: string) =>
    text
        .split(/\r?\n/)
        .map((line) => line.trim())
        .filter(Boolean);

// parseLinksFile reads a .txt or .csv upload. CSV rows may be quoted, so a
// line like `https://a.com,"label"` still resolves to the URL in the first
// column.
export const parseLinksFile = (name: string, text: string) => {
    const isCsv = name.toLowerCase().endsWith('.csv');
    const lines = parseLinks(text);

    if (!isCsv) return lines;

    return lines.map((line) => {
        const comma = line.indexOf(',');
        const first = comma >= 0 ? line.slice(0, comma) : line;

        return first.replace(/^"|"$/g, '').trim();
    });
};

export async function sendSubmission(curl: string, url: string, single: boolean): Promise<LogEntry> {
    try {
        const response = await fetch('/api/submissions', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json', Accept: 'application/json' },
            body: JSON.stringify({ curl, url, single }),
        });
        const data = (await response.json().catch(() => ({}))) as SubmissionResponse;

        return {
            at: clock(),
            url,
            ok: response.ok && data.ok === true,
            text: data.output?.trim() || `HTTP ${response.status}`,
            note: data.note,
        };
    } catch (error) {
        return {
            at: clock(),
            url,
            ok: false,
            text: error instanceof Error ? error.message : 'Gagal terhubung ke server.',
            note: 'Server aplikasi tidak terjangkau. Periksa apakah aplikasi sedang berjalan.',
        };
    }
}
