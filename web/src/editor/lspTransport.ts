import { LSPClient, languageServerExtensions, type Transport } from "@codemirror/lsp-client";

export function buildLspUrl(protocol: string, host: string): string {
  const wsScheme = protocol === "https:" ? "wss:" : "ws:";
  return `${wsScheme}//${host}/api/lsp`;
}

export interface ManagedLspSession {
  client: LSPClient;
  close: () => void;
}

export function createWebSocketLspSession(
  wsUrl: string,
  rootUri: string,
  onStatusChange?: (status: "connecting" | "connected" | "disconnected") => void,
): ManagedLspSession {
  const handlers = new Set<(value: string) => void>();
  const pendingQueue: string[] = [];
  let closed = false;

  onStatusChange?.("connecting");
  const ws = new WebSocket(wsUrl);

  ws.addEventListener("open", () => {
    if (closed) {
      ws.close();
      return;
    }
    onStatusChange?.("connected");
    while (pendingQueue.length > 0 && ws.readyState === WebSocket.OPEN) {
      const msg = pendingQueue.shift();
      if (msg !== undefined) {
        ws.send(msg);
      }
    }
  });

  ws.addEventListener("message", (evt) => {
    if (typeof evt.data === "string") {
      handlers.forEach((h) => h(evt.data));
    }
  });

  ws.addEventListener("close", () => {
    onStatusChange?.("disconnected");
  });

  ws.addEventListener("error", () => {
    onStatusChange?.("disconnected");
  });

  const transport: Transport = {
    send(message: string) {
      if (closed) return;
      if (ws.readyState === WebSocket.OPEN) {
        ws.send(message);
      } else if (ws.readyState === WebSocket.CONNECTING) {
        pendingQueue.push(message);
      }
    },
    subscribe(handler: (value: string) => void) {
      handlers.add(handler);
    },
    unsubscribe(handler: (value: string) => void) {
      handlers.delete(handler);
    },
  };

  const client = new LSPClient({
    rootUri,
    timeout: 8000,
    extensions: languageServerExtensions(),
    notificationHandlers: {
      "window/showMessage": () => true,
      "window/logMessage": () => true,
    },
  });
  client.connect(transport);

  return {
    client,
    close() {
      closed = true;
      handlers.clear();
      pendingQueue.length = 0;
      try {
        client.disconnect();
      } catch {
        // ignore
      }
      if (ws.readyState === WebSocket.OPEN || ws.readyState === WebSocket.CONNECTING) {
        ws.close();
      }
    },
  };
}
