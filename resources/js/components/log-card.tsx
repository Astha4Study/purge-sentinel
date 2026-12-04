import { CheckCircle2, CircleDashed, XCircle } from 'lucide-react';
import { useEffect, useRef } from 'react';

import { Panel } from '@/components/panel';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { MAX_LOG, type LogEntry, type Progress } from '@/lib/submissions';

type Props = {
    log: LogEntry[];
    progress: Progress;
    onClear: () => void;
};

export function LogCard({ log, progress, onClear }: Props) {
    const logEnd = useRef<HTMLDivElement>(null);

    useEffect(() => {
        logEnd.current?.scrollIntoView({ block: 'nearest' });
    }, [log]);

    const percent = progress.total === 0 ? 0 : Math.round((progress.done / progress.total) * 100);

    return (
        <Panel
            title="Log"
            className="mt-4 sm:mt-5"
            bodyClassName="p-0"
            description={
                progress.total > 0
                    ? `${progress.done}/${progress.total} terkirim · ${progress.ok} sukses · ${progress.fail} gagal`
                    : `Menampilkan maksimal ${MAX_LOG} log terakhir.`
            }
            action={
                <div className="flex items-center gap-2">
                    <Badge variant="outline">{log.length}</Badge>
                    <Button variant="ghost" size="sm" onClick={onClear} disabled={log.length === 0}>
                        Bersihkan
                    </Button>
                </div>
            }
        >
            {progress.total > 0 && (
                <div className="h-1 w-full bg-muted">
                    <div className="h-full bg-primary transition-all" style={{ width: `${percent}%` }} />
                </div>
            )}

            <div className="max-h-80 overflow-y-auto sm:max-h-96">
                {log.length === 0 ? (
                    <div className="flex flex-col items-center gap-2 px-6 py-10 text-muted-foreground">
                        <CircleDashed className="size-5 opacity-60" />
                        <p className="text-sm">Belum ada log. Mulai kirim untuk melihat hasilnya.</p>
                    </div>
                ) : (
                    log.map((entry, index) => (
                        <div
                            key={`${entry.at}-${index}`}
                            className="flex items-start gap-2 border-b px-3 py-2 text-xs last:border-b-0 sm:gap-3 sm:px-4"
                        >
                            <span className="hidden shrink-0 font-mono tabular-nums text-muted-foreground sm:inline">
                                {entry.at}
                            </span>
                            {entry.ok ? (
                                <CheckCircle2 className="mt-0.5 size-3.5 shrink-0 text-success" />
                            ) : (
                                <XCircle className="mt-0.5 size-3.5 shrink-0 text-destructive" />
                            )}
                            <div className="min-w-0 flex-1">
                                <p className="break-all font-mono">{entry.url}</p>
                                {entry.note && !entry.ok && (
                                    <p className="mt-0.5 text-[13px] font-medium text-destructive">{entry.note}</p>
                                )}
                                <p className="mt-0.5 break-words text-xs text-muted-foreground sm:hidden">
                                    {entry.text}
                                </p>
                            </div>
                            <span
                                className="hidden max-w-[35%] truncate font-mono text-muted-foreground sm:inline"
                                title={entry.text}
                            >
                                {entry.text}
                            </span>
                        </div>
                    ))
                )}
                <div ref={logEnd} />
            </div>
        </Panel>
    );
}
