"use client";

import { useWs } from "@/providers/WebSocketProvider";
import { Activity, Server, Users, Zap } from "lucide-react";

export function MetricsBand() {
  const { metrics, connected } = useWs();

  return (
    <div className="bg-[#14171d] border-b border-[#1e293b] px-6 py-4 flex items-center gap-8 font-mono">
      {/* WS Status */}
      <div className="flex items-center gap-2">
        <div
          className={`w-2.5 h-2.5 rounded-full ${
            connected ? "bg-emerald-500 animate-pulse" : "bg-red-500"
          }`}
        />
        <span className={`text-xs font-semibold ${connected ? "text-emerald-400" : "text-red-400"}`}>
          {connected ? "LIVE" : "OFFLINE"}
        </span>
      </div>

      <div className="h-6 w-px bg-[#1e293b]" />

      {/* Metrics */}
      <Metric icon={<Server className="w-4 h-4 text-blue-400" />} label="Workers" value={metrics.activeWorkers} />
      <Metric icon={<Users className="w-4 h-4 text-purple-400" />} label="Queue" value={metrics.queueDepth} />
      <Metric icon={<Zap className="w-4 h-4 text-yellow-400" />} label="Throughput" value={`${metrics.throughput.toFixed(1)}/s`} />
      <Metric icon={<Activity className="w-4 h-4 text-emerald-400" />} label="Total" value={metrics.totalProcessed} />
    </div>
  );
}

function Metric({
  icon,
  label,
  value,
}: {
  icon: React.ReactNode;
  label: string;
  value: string | number;
}) {
  return (
    <div className="flex items-center gap-2">
      {icon}
      <div className="flex flex-col leading-none">
        <span className="text-[10px] text-gray-500 uppercase tracking-widest">{label}</span>
        <span className="text-sm text-white font-bold tabular-nums">{value}</span>
      </div>
    </div>
  );
}
