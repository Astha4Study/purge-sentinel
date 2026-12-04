import { Badge } from '@/components/ui/badge';
import { BATCH_DELAY, BATCH_DELAY_JITTER, BATCH_SIZE, SEND_DELAY, SEND_DELAY_JITTER } from '@/lib/submissions';

export function DashboardHeader() {
    return (
        <header className="mb-5 sm:mb-8">
            <h1 className="text-[1.375rem] font-semibold tracking-tight sm:text-2xl">Dashboard pengiriman</h1>
            <p className="mt-1 max-w-xl text-sm text-muted-foreground">
                Tempel template curl, masukkan daftar link, lalu kirim dalam batch otomatis.
            </p>
            <div className="mt-3 flex flex-wrap gap-1.5 sm:mt-4 sm:gap-2">
                <Badge variant="secondary">{BATCH_SIZE} link / kiriman</Badge>
                <Badge variant="secondary">
                    jeda {SEND_DELAY / 1000}–{(SEND_DELAY + SEND_DELAY_JITTER) / 1000}s
                </Badge>
                <Badge variant="secondary">
                    jeda batch {BATCH_DELAY / 1000}–{(BATCH_DELAY + BATCH_DELAY_JITTER) / 1000}s
                </Badge>
            </div>
        </header>
    );
}
