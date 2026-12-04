import { useMemo, useRef, useState } from 'react';

import { CurlCard } from '@/components/curl-card';
import { DashboardHeader } from '@/components/dashboard-header';
import { LinkCard } from '@/components/link-card';
import { LogCard } from '@/components/log-card';
import { Navbar } from '@/components/navbar';
import {
    BATCH_DELAY,
    BATCH_DELAY_JITTER,
    BATCH_SIZE,
    MAX_LOG,
    SEND_DELAY,
    SEND_DELAY_JITTER,
    type LogEntry,
    type Progress,
    jitteredSleep,
    parseLinks,
    sendSubmission,
} from '@/lib/submissions';

export default function Dashboard() {
    const [curl, setCurl] = useState('');
    const [links, setLinks] = useState('');
    const [single, setSingle] = useState('');
    const [running, setRunning] = useState(false);
    const [log, setLog] = useState<LogEntry[]>([]);
    const [progress, setProgress] = useState<Progress>({ done: 0, total: 0, ok: 0, fail: 0 });

    const stopped = useRef(false);
    const linkList = useMemo(() => parseLinks(links), [links]);
    const canSend = Boolean(curl.trim());

    async function send(url: string, isSingle: boolean) {
        const entry = await sendSubmission(curl, url, isSingle);
        setLog((previous) => [...previous.slice(-(MAX_LOG - 1)), entry]);

        return entry;
    }

    async function start() {
        if (running || !canSend || linkList.length === 0) return;

        stopped.current = false;
        setRunning(true);
        setLog([]);
        setProgress({ done: 0, total: linkList.length, ok: 0, fail: 0 });

        let ok = 0;
        let fail = 0;

        try {
            for (let start = 0; start < linkList.length; start += BATCH_SIZE) {
                const batch = linkList.slice(start, start + BATCH_SIZE);

                for (let index = 0; index < batch.length; index++) {
                    if (stopped.current) return;

                    const entry = await send(batch[index], false);
                    if (entry.ok) {
                        ok++;
                    } else {
                        fail++;
                    }
                    setProgress({ done: start + index + 1, total: linkList.length, ok, fail });

                    if (index < batch.length - 1) await jitteredSleep(SEND_DELAY, SEND_DELAY_JITTER);
                }

                if (start + BATCH_SIZE < linkList.length && !stopped.current) {
                    await jitteredSleep(BATCH_DELAY, BATCH_DELAY_JITTER);
                }
            }
        } finally {
            setRunning(false);
        }
    }

    async function sendSingle() {
        const url = single.trim();
        if (!url || running || !canSend) return;

        await send(url, true);
        setSingle('');
    }

    return (
        <div className="min-h-screen bg-muted/30">
            <Navbar />

            <main className="mx-auto w-full max-w-6xl px-4 py-6 sm:px-6 sm:py-10">
                <DashboardHeader />

                <div className="grid gap-4 sm:gap-5 lg:grid-cols-2">
                    <CurlCard value={curl} onChange={setCurl} />
                    <LinkCard
                        links={links}
                        linkList={linkList}
                        single={single}
                        running={running}
                        canSend={canSend}
                        onLinksChange={setLinks}
                        onSingleChange={setSingle}
                        onStart={start}
                        onStop={() => {
                            stopped.current = true;
                        }}
                        onSendSingle={sendSingle}
                    />
                </div>

                <LogCard log={log} progress={progress} onClear={() => setLog([])} />
            </main>
        </div>
    );
}
