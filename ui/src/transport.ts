import { createConnectTransport } from "@connectrpc/connect-web";

const apiPort = import.meta.env.VITE_API_PORT || '8000';
const baseUrl = import.meta.env.DEV ? `http://localhost:${apiPort}` : "";

export const transport = createConnectTransport({
    baseUrl,
});
