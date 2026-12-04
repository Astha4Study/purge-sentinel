import { Panel } from '@/components/panel';
import { Textarea } from '@/components/ui/textarea';

type Props = {
    value: string;
    onChange: (value: string) => void;
};

export function CurlCard({ value, onChange }: Props) {
    return (
        <Panel
            title="Curl"
            description={
                <>
                    Tempel perintah curl. Setiap{' '}
                    <code className="border bg-muted px-1 font-mono text-foreground">$URL</code> diganti dengan link.
                </>
            }
        >
            <Textarea
                value={value}
                onChange={(event) => onChange(event.target.value)}
                spellCheck={false}
                className="h-48 resize-y bg-muted/50 font-mono text-xs leading-relaxed sm:h-72 sm:resize-none"
                placeholder="curl --url 'https://rentry.co/' -H 'content-type: application/x-www-form-urlencoded' --data-raw 'csrfmiddlewaretoken=$URL&text=url'"
            />
        </Panel>
    );
}
