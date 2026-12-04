import { Moon, Sun } from 'lucide-react';
import { useEffect, useState } from 'react';

import { Button } from '@/components/ui/button';

const STORAGE_KEY = 'theme';

export function ThemeToggle() {
    // The theme class is already set by the inline script in app.html.
    const [dark, setDark] = useState(false);

    useEffect(() => {
        setDark(document.documentElement.classList.contains('dark'));
    }, []);

    function toggle() {
        const isDark = !dark;

        setDark(isDark);
        localStorage.setItem(STORAGE_KEY, isDark ? 'dark' : 'light');
        document.documentElement.classList.toggle('dark', isDark);
    }

    return (
        <Button variant="outline" size="icon" onClick={toggle} aria-label={dark ? 'Mode terang' : 'Mode gelap'}>
            {dark ? <Sun /> : <Moon />}
        </Button>
    );
}
