import { Form } from '@inertiajs/react';
import Pusher from 'pusher-js';
import { useEffect, useState } from 'react';

interface Entry {
    id: number;
    name: string;
    message: string;
    photo_path: string | null;
    processed_at: string | null;
    created_at: string;
}

interface Reverb {
    key: string;
    host: string;
    port: string;
    scheme: string;
}

interface Props {
    entries: Entry[];
    heartbeat: string | null;
    host: string;
    reverb: Reverb | null;
    versions: { framework: string; runtime: string };
}

const when = new Intl.DateTimeFormat('en-US', {
    month: 'short',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
    hourCycle: 'h23',
    timeZone: 'UTC',
});

export default function Guestbook({ entries, heartbeat, host, reverb, versions }: Props) {
    const [processed, setProcessed] = useState<number[]>([]);
    const [connection, setConnection] = useState('connecting');

    useEffect(() => {
        if (!reverb) {
            return;
        }

        // Reverb speaks the Pusher protocol, so the Pusher client is enough for a public channel.
        const pusher = new Pusher(reverb.key, {
            wsHost: reverb.host,
            wsPort: Number(reverb.port),
            wssPort: Number(reverb.port),
            forceTLS: reverb.scheme === 'https',
            enabledTransports: ['ws', 'wss'],
            cluster: '',
        });
        pusher.connection.bind('state_change', ({ current }: { current: string }) => setConnection(current));
        pusher.subscribe('guestbook').bind('entry.processed', ({ id }: { id: number }) => {
            setProcessed((ids) => [...ids, id]);
        });

        return () => pusher.disconnect();
    }, [reverb]);

    return (
        <div className="page">
            <header className="top">
                <span className="host">{host}</span>
                <nav>
                    <a href="#guestbook">Guestbook</a>
                    <a className="outline" href="https://spectivis.com">
                        Spectivis Cloud
                    </a>
                </nav>
            </header>

            <main>
                <section className="welcome">
                    <div className="welcome-copy">
                        <h1>Your starter Laravel Go app</h1>
                        <p className="intro">
                            Hosted on Spectivis Cloud. This guestbook uses each part of the platform. Edit{' '}
                            <code>
                                resources/js/pages/
                                <wbr />
                                Guestbook.tsx
                            </code>
                            , push, and the new version goes live.
                        </p>

                        <ul className="services">
                            <li>
                                <span className="name">Database</span>
                                <span className="detail">
                                    <span className="state ok">Connected</span> &middot; {entries.length}{' '}
                                    {entries.length === 1 ? 'entry' : 'entries'} shown
                                </span>
                            </li>
                            <li>
                                <span className="name">Queue</span>
                                <span className="detail">
                                    New entries show &quot;processed&quot; once the worker handles them.
                                </span>
                            </li>
                            <li>
                                <span className="name">Scheduler</span>
                                <span className="detail">
                                    {heartbeat ? (
                                        <>
                                            <span className="state ok">Running</span> &middot; last heartbeat{' '}
                                            {heartbeat} UTC
                                        </>
                                    ) : (
                                        <>
                                            <span className="state wait">Waiting</span> &middot; the first heartbeat
                                            arrives within a minute
                                        </>
                                    )}
                                </span>
                            </li>
                            <li>
                                <span className="name">Uploads</span>
                                <span className="detail">
                                    Photos are saved under <code>storage/app/public</code>.
                                </span>
                            </li>
                            <li>
                                <span className="name">Reverb</span>
                                <span className="detail">
                                    {reverb ? (
                                        <>
                                            <span className={`state ${connection === 'connected' ? 'ok' : 'wait'}`}>
                                                {connection[0].toUpperCase() + connection.slice(1)}
                                            </span>{' '}
                                            &middot; entries turn &quot;processed&quot; without a reload
                                        </>
                                    ) : (
                                        <>
                                            <span className="state">Off</span> &middot; Turn on Reverb in the
                                            environment settings and redeploy
                                        </>
                                    )}
                                </span>
                            </li>
                        </ul>

                        <div className="actions">
                            <a className="button" href="#guestbook">
                                Sign the guestbook
                            </a>
                            <a className="button quiet" href="https://spectivis.com">
                                Open Spectivis Cloud
                            </a>
                        </div>
                    </div>

                    <div className="panel" aria-hidden="true">
                        <dl className="panel-meta">
                            <div>
                                <dt>Framework</dt>
                                <dd>{versions.framework}</dd>
                            </div>
                            <div>
                                <dt>Runtime</dt>
                                <dd>{versions.runtime}</dd>
                            </div>
                        </dl>
                        <div className="panel-word">Laravel Go</div>
                    </div>
                </section>

                <section className="guestbook" id="guestbook">
                    <div>
                        <h2>Sign the guestbook</h2>
                        <p className="sub">Entries are stored in the database and passed to the queue worker.</p>
                        <Form className="form" action="/entries" method="post" resetOnSuccess>
                            {({ errors, processing }) => (
                                <>
                                    <label className="field">
                                        Name <input name="name" required maxLength={80} autoComplete="name" />
                                    </label>
                                    <label className="field">
                                        Message <textarea name="message" required maxLength={500} />
                                    </label>
                                    <label className="field">
                                        Photo <small>Optional, up to 2 MB</small>
                                        <input type="file" name="photo" accept="image/*" />
                                    </label>
                                    {Object.entries(errors).map(([field, message]) => (
                                        <p className="error" key={field}>
                                            {message}
                                        </p>
                                    ))}
                                    <button className="button" type="submit" disabled={processing}>
                                        Add entry
                                    </button>
                                </>
                            )}
                        </Form>
                    </div>

                    <div>
                        <h2>Entries</h2>
                        <p className="sub">Newest first.</p>
                        {entries.length === 0 ? (
                            <p className="empty">No entries yet.</p>
                        ) : (
                            <ul className="entries">
                                {entries.map((entry) => (
                                    <li key={entry.id}>
                                        <div className="who">
                                            <strong>{entry.name}</strong>
                                            <span className="when">{when.format(new Date(entry.created_at))} UTC</span>
                                        </div>
                                        <p>{entry.message}</p>
                                        {entry.photo_path && (
                                            <img
                                                src={`/storage/${entry.photo_path}`}
                                                alt={`Photo from ${entry.name}`}
                                                loading="lazy"
                                            />
                                        )}
                                        <span className="tag">
                                            {entry.processed_at || processed.includes(entry.id)
                                                ? 'Processed'
                                                : 'Waiting for the queue worker'}
                                        </span>
                                    </li>
                                ))}
                            </ul>
                        )}
                    </div>
                </section>
            </main>

            <footer className="foot">
                <span>
                    {versions.framework} on {versions.runtime}
                </span>
                <a href="https://spectivis.com">spectivis.com</a>
            </footer>
        </div>
    );
}
