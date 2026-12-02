interface Entry {
    id: number;
    name: string;
    message: string;
    processed_at: string | null;
    created_at: string;
}

interface Props {
    entries: Entry[];
    heartbeat: string | null;
}

export default function Guestbook({ entries, heartbeat }: Props) {
    return (
        <div
            style={{
                fontFamily: 'system-ui, sans-serif',
                maxWidth: '40rem',
                margin: '2rem auto',
                padding: '0 1rem',
                color: '#1a1a19',
            }}
        >
            <h1>Guestbook</h1>
            <p>A small Laravel Go guestbook on Spectivis Cloud. Entries are rows in the database.</p>
            <ul style={{ listStyle: 'none', padding: 0, fontSize: '0.9rem' }}>
                <li>Database: entries live in the database.</li>
                <li>Queue: new entries show &quot;processed&quot; once the worker handles them.</li>
                <li>
                    Scheduler:{' '}
                    {heartbeat ? `running, last heartbeat ${heartbeat} UTC` : 'waiting, the first heartbeat arrives within a minute'}
                </li>
            </ul>
            <form method="post" action="/entries" style={{ display: 'grid', gap: '0.5rem', margin: '1rem 0' }}>
                <input name="name" required maxLength={80} placeholder="Your name" style={{ font: 'inherit', padding: '0.4rem' }} />
                <textarea name="message" required maxLength={500} placeholder="Your message" style={{ font: 'inherit', padding: '0.4rem' }} />
                <button type="submit" style={{ font: 'inherit', padding: '0.4rem 1rem' }}>
                    Add entry
                </button>
            </form>
            {entries.length > 0 ? (
                <ul style={{ listStyle: 'none', padding: 0 }}>
                    {entries.map((entry) => (
                        <li key={entry.id} style={{ borderTop: '1px solid #e7e6e2', padding: '0.6rem 0' }}>
                            <div>
                                <strong>{entry.name}</strong>{' '}
                                <small style={{ color: '#6b6b66' }}>{entry.processed_at ? 'Processed' : 'Waiting for the queue worker'}</small>
                            </div>
                            <p>{entry.message}</p>
                        </li>
                    ))}
                </ul>
            ) : (
                <p>No entries yet.</p>
            )}
        </div>
    );
}
