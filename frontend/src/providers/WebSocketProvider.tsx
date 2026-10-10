"use client";

import { createContext, useContext, useEffect, useState, useRef } from "react";

export type VerdictType = "AC" | "WA" | "TLE" | "MLE" | "RE" | "CE";

export interface WsMessage {
  type: "verdict" | "metrics";
  id?: string;
  verdict?: VerdictType;
  latency_ms?: number;
  expected_output?: string;
  actual_output?: string;
  queue_depth?: number;
  active_workers?: number;
  throughput?: number;
  total_processed?: number;
  timestamp?: number;
}

export interface MetricsState {
  queueDepth: number;
  activeWorkers: number;
  throughput: number;
  totalProcessed: number;
}

interface WebSocketContextValue {
  metrics: MetricsState;
  submissions: WsMessage[];
  latestSubmission: WsMessage | null;
  connected: boolean;
}

const WebSocketContext = createContext<WebSocketContextValue | null>(null);

export function useWs() {
  const ctx = useContext(WebSocketContext);
  if (!ctx) throw new Error("useWs must be used within WebSocketProvider");
  return ctx;
}

export function WebSocketProvider({ children }: { children: React.ReactNode }) {
  const [metrics, setMetrics] = useState<MetricsState>({
    queueDepth: 0,
    activeWorkers: 0,
    throughput: 0,
    totalProcessed: 0,
  });
  const [submissions, setSubmissions] = useState<WsMessage[]>([]);
  const [latestSubmission, setLatestSubmission] = useState<WsMessage | null>(null);
  const [connected, setConnected] = useState(false);
  const retries = useRef(0);
  const maxRetries = 5;

  useEffect(() => {
    let ws: WebSocket;
    let timeoutId: NodeJS.Timeout;

    const connect = () => {
      ws = new WebSocket("ws://localhost:8080/ws");

      ws.onopen = () => {
        setConnected(true);
        retries.current = 0;
      };

      ws.onmessage = (event) => {
        try {
          const data: WsMessage = JSON.parse(event.data);
          data.timestamp = Date.now();
          
          if (data.type === "metrics") {
            setMetrics({
              queueDepth: data.queue_depth ?? metrics.queueDepth,
              activeWorkers: data.active_workers ?? metrics.activeWorkers,
              throughput: data.throughput ?? metrics.throughput,
              totalProcessed: data.total_processed ?? metrics.totalProcessed,
            });
          } else if (data.type === "verdict") {
            setLatestSubmission(data);
            setSubmissions((prev) => {
              const next = [...prev, data];
              if (next.length > 50) return next.slice(next.length - 50);
              return next;
            });
          }
        } catch (e) {
          console.error("Failed to parse WS message", e);
        }
      };

      ws.onclose = () => {
        setConnected(false);
        if (retries.current < maxRetries) {
          const backoff = Math.pow(2, retries.current) * 1000;
          retries.current++;
          timeoutId = setTimeout(connect, backoff);
        }
      };
    };

    connect();

    return () => {
      clearTimeout(timeoutId);
      if (ws) ws.close();
    };
  }, []); // eslint-disable-line react-hooks/exhaustive-deps

  return (
    <WebSocketContext.Provider value={{ metrics, submissions, latestSubmission, connected }}>
      {children}
    </WebSocketContext.Provider>
  );
}
