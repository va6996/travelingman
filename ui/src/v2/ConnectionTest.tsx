import { useState, useEffect } from 'react';

export function ConnectionTest() {
    const [status, setStatus] = useState('testing');
    const [message, setMessage] = useState('');
    const [details, setDetails] = useState('');

    useEffect(() => {
        testConnection();
    }, []);

    async function testConnection() {
        setStatus('testing');
        setMessage('Testing connection to backend...');
        setDetails('');

        try {
            // Test if backend is reachable
            const apiPort = import.meta.env.VITE_API_PORT || '9001';
            const response = await fetch(`http://localhost:${apiPort}/travelingman.v2.TravelServiceV2/Plan`, {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                },
                body: JSON.stringify({
                    query: 'test connection'
                })
            });

            if (response.ok) {
                const data = await response.json();
                setStatus('success');
                setMessage('✅ Backend is reachable!');
                setDetails(`Execution ID: ${data.context?.executionId || 'unknown'}`);
            } else {
                setStatus('error');
                setMessage(`❌ Backend returned status: ${response.status}`);
                setDetails(await response.text());
            }
        } catch (err: unknown) {
            const errorMessage = err instanceof Error ? err.message : 'Unknown error';
            setStatus('error');
            setMessage(`❌ Failed to connect to backend`);
            setDetails(errorMessage);
        }
    }

    return (
        <div style={{
            padding: '20px',
            margin: '20px',
            border: status === 'success' ? '2px solid green' : status === 'error' ? '2px solid red' : '2px solid yellow',
            borderRadius: '8px',
            backgroundColor: status === 'success' ? '#f0fff4' : status === 'error' ? '#fff5f5' : '#fffff0'
        }}>
            <h3 style={{ margin: '0 0 10px 0' }}>Backend Connection Test</h3>
            <p style={{ margin: '0 0 10px 0', fontWeight: 'bold' }}>{message}</p>
            {details && (
                <details>
                    <summary>Show details</summary>
                    <pre style={{ fontSize: '12px', overflow: 'auto' }}>{details}</pre>
                </details>
            )}
            <button onClick={testConnection} style={{ marginTop: '10px' }}>
                Retry Connection Test
            </button>
        </div>
    );
}
