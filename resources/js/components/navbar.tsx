import { Radar } from 'lucide-react';

import { ThemeToggle } from '@/components/theme-toggle';

export function Navbar() {
    return (
        <header className="sticky top-0 z-40 border-b bg-background/85 backdrop-blur-md">
            <div className="mx-auto flex h-14 w-full max-w-6xl items-center justify-between gap-3 px-4 sm:h-16 sm:px-6">
                <div className="flex items-center gap-3">
                    <span className="grid size-8 place-items-center border bg-primary text-primary-foreground sm:size-9">
                        <Radar className="size-4 sm:size-5" />
                    </span>
                    <div className="leading-tight">
                        <p className="text-sm font-semibold">Judol Hunter</p>
                        <p className="hidden text-xs text-muted-foreground sm:block">Bulk link submission</p>
                    </div>
                </div>

                <div className="flex items-center gap-2">
                    <ThemeToggle />
                </div>
            </div>
        </header>
    );
}
