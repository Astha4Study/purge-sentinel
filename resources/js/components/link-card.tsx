import { FileUp, Loader2, Play, Send, Square } from 'lucide-react';

import { Panel } from '@/components/panel';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Textarea } from '@/components/ui/textarea';
import { BATCH_SIZE, SINGLE_LIMIT, parseLinksFile } from '@/lib/submissions';
type Props = {
    links: string;
    linkList: string[];
    single: string;
    running: boolean;
    canSend: boolean;
    onLinksChange: (value: string) => void;
    onSingleChange: (value: string) => void;
    onStart: () => void;
    onStop: () => void;
    onSendSingle: () => void;
};

export function LinkCard({
    links,
    linkList,
    single,
    running,
    canSend,
    onLinksChange,
    onSingleChange,
    onStart,
    onStop,
    onSendSingle,
}: Props) {
    return (
        <Panel title="Daftar link" description="Satu link per baris. Unggah .txt atau tempel langsung.">
            <div className="space-y-3">
                <label className="flex cursor-pointer items-center gap-2 border border-dashed px-3 py-2 text-sm text-muted-foreground transition-colors hover:border-foreground/40 hover:bg-accent hover:text-accent-foreground">
                    <FileUp className="size-4" />
                    <span>Pilih file .txt / .csv</span>
                    <input
                        type="file"
                        accept=".txt,.csv,text/plain,text/csv"
                        className="sr-only"
                        onChange={async (event) => {
                            const file = event.target.files?.[0];
                            if (file) onLinksChange(parseLinksFile(file.name, await file.text()).join('\n'));
                        }}
                    />
                </label>

                <Textarea
                    value={links}
                    onChange={(event) => onLinksChange(event.target.value)}
                    spellCheck={false}
                    className="h-36 resize-y bg-muted/50 font-mono text-xs leading-relaxed sm:h-40 sm:resize-none"
                    placeholder={'https://contoh.com/link-1\nhttps://contoh.com/link-2'}
                />

                <div className="flex flex-wrap items-center justify-between gap-2">
                    <div className="flex gap-1.5">
                        <Badge variant="outline">{linkList.length} link</Badge>
                        <Badge variant="outline">{Math.ceil(linkList.length / BATCH_SIZE)} kiriman</Badge>
                    </div>
                    <div className="flex flex-1 justify-end gap-2 sm:flex-none">
                        {running && (
                            <Button variant="destructive" size="sm" onClick={onStop}>
                                <Square />
                                Stop
                            </Button>
                        )}
                        <Button size="sm" onClick={onStart} disabled={!canSend}>
                            {running ? <Loader2 className="animate-spin" /> : <Play />}
                            {running ? 'Mengirim…' : 'Mulai kirim'}
                        </Button>
                    </div>
                </div>

                <div className="space-y-2 border-t pt-3">
                    <p className="text-sm font-medium">Kirim satu link</p>
                    <div className="flex flex-col gap-2 sm:flex-row">
                        <Input
                            value={single}
                            onChange={(event) => onSingleChange(event.target.value)}
                            maxLength={SINGLE_LIMIT}
                            placeholder="https://contoh.com/satu-link"
                            disabled={running}
                        />
                        <Button
                            variant="secondary"
                            onClick={onSendSingle}
                            disabled={running || !single.trim() || !canSend}
                        >
                            <Send />
                            Kirim
                        </Button>
                    </div>
                    <p className="text-xs text-muted-foreground">
                        {single.length}/{SINGLE_LIMIT} karakter — hanya untuk kiriman satu link.
                    </p>
                </div>
            </div>
        </Panel>
    );
}
