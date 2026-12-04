import type { ReactNode } from 'react';

import { cn } from '@/lib/utils';

type Props = {
    title: string;
    description?: ReactNode;
    action?: ReactNode;
    children: ReactNode;
    className?: string;
    bodyClassName?: string;
};

export function Panel({ title, description, action, children, className, bodyClassName }: Props) {
    return (
        <section className={cn('border bg-card text-card-foreground shadow-sm', className)}>
            <header className="flex flex-wrap items-center justify-between gap-x-4 gap-y-1 border-b px-4 py-3">
                <div className="min-w-0">
                    <h2 className="text-[0.9375rem] font-semibold leading-6">{title}</h2>
                    {description && <p className="text-xs leading-5 text-muted-foreground">{description}</p>}
                </div>
                {action}
            </header>
            <div className={cn('px-4 py-4', bodyClassName)}>{children}</div>
        </section>
    );
}
