"use client";

import { useState, useRef, useEffect } from "react";
import dynamic from "next/dynamic";
import { Play, Zap } from "lucide-react";
import { useWs } from "@/providers/WebSocketProvider";

const Editor = dynamic(() => import("@monaco-editor/react"), {
  ssr: false,
  loading: () => (
    <div className="flex-1 flex items-center justify-center text-gray-600 text-xs bg-[#1e1e1e]">
      loading editor...
    </div>
  ),
});

const BOILERPLATE: Record<string, string> = {
  cpp: `#include<bits/stdc++.h>\nusing namespace std;\n\nint main(){\n    int a, b;\n    cin >> a >> b;\n    cout << a + b;\n}`,
  python: `a, b = map(int, input().split())\nprint(a + b)`,
};

export default function DemoPage() {
  const [language, setLanguage] = useState<"cpp" | "python">("cpp");
  const [code, setCode] = useState(BOILERPLATE.cpp);
  const [stressMode, setStressMode] = useState(false);
  const [stressCount, setStressCount] = useState(10);

  const { latestSubmission, submissions } = useWs();
  const feedEndRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    feedEndRef.current?.scrollIntoView({ behavior: "smooth" });
  }, [submissions]);

  const handleLanguageChange = (e: React.ChangeEvent<HTMLSelectElement>) => {
    const lang = e.target.value as "cpp" | "python";
    setLanguage(lang);
    setCode(BOILERPLATE[lang]);
  };

  const handleSubmit = async () => {
    try {
      await fetch("/api/submit", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          code,
          language,
          mode: stressMode ? "stress" : "normal",
          count: stressMode ? stressCount : 1,
        }),
      });
    } catch (err) {
      console.error("Submission failed", err);
    }
  };

  return (
    <div className="flex-1 flex flex-col overflow-hidden p-4 gap-3">

      {/* Top: Editor + Output */}
      <div className="flex-1 flex gap-4 min-h-0">

        {/* Left: Problem statement (tall) + Editor (~20% width) */}
        <div className="flex-1 flex flex-col bg-[#14171d] border border-[#1e293b] rounded-md overflow-hidden">

          {/* Problem header */}
          <div className="flex items-center justify-between px-4 py-2 bg-[#1e293b]/60 border-b border-[#1e293b]">
            <span className="text-xs font-bold text-gray-300 uppercase tracking-widest">Problem</span>
            <select
              value={language}
              onChange={handleLanguageChange}
              className="bg-[#0f1115] border border-[#1e293b] text-gray-300 text-xs px-2 py-1 rounded focus:outline-none"
            >
              <option value="cpp">C++</option>
              <option value="python">Python</option>
            </select>
          </div>

          {/* Problem statement — taller, scrollable */}
          <div className="px-4 py-4 border-b border-[#1e293b] bg-[#0f1115] text-sm text-gray-300 space-y-3 overflow-y-auto" style={{ minHeight: "180px", maxHeight: "220px" }}>
            <p className="font-bold text-white">Sum of Two Numbers</p>
            <p className="text-gray-400 text-xs leading-relaxed">
              Read two integers <code className="bg-[#1e293b] text-emerald-400 px-1 rounded">a</code> and{" "}
              <code className="bg-[#1e293b] text-emerald-400 px-1 rounded">b</code> from stdin.
              Print their sum.
            </p>
            <div className="text-xs text-gray-600 space-y-1">
              <div><span className="text-gray-500">Input:</span> two space-separated integers</div>
              <div><span className="text-gray-500">Output:</span> their sum</div>
              <div className="pt-1 flex gap-4">
                <div>
                  <div className="text-gray-600 mb-0.5">Example in</div>
                  <pre className="bg-[#14171d] border border-[#1e293b] rounded px-2 py-1 text-gray-300">3 5</pre>
                </div>
                <div>
                  <div className="text-gray-600 mb-0.5">Example out</div>
                  <pre className="bg-[#14171d] border border-[#1e293b] rounded px-2 py-1 text-gray-300">8</pre>
                </div>
              </div>
            </div>
          </div>

          {/* Monaco Editor */}
          <div className="flex-1 min-h-0">
            <Editor
              height="100%"
              language={language}
              theme="vs-dark"
              value={code}
              onChange={(val) => setCode(val || "")}
              options={{
                minimap: { enabled: false },
                fontSize: 12,
                fontFamily: "ui-monospace, Menlo, Consolas, monospace",
                scrollBeyondLastLine: false,
                padding: { top: 8 },
              }}
            />
          </div>
        </div>

        {/* Right: Output Panel */}
        <div className="w-1/2 flex flex-col bg-[#14171d] border border-[#1e293b] rounded-md overflow-hidden">
          <div className="px-4 py-2 bg-[#1e293b]/60 border-b border-[#1e293b] flex items-center justify-between">
            <span className="text-xs font-bold text-gray-300 uppercase tracking-widest">Verdict</span>
            {latestSubmission?.latency_ms != null && (
              <span className="text-xs px-2 py-1 rounded font-bold bg-[#1e293b] text-gray-400">
                {latestSubmission.latency_ms}ms
              </span>
            )}
          </div>
          <div className="flex-1 p-6 overflow-y-auto">
            {!latestSubmission ? (
              <div className="text-gray-600 text-sm text-center mt-16">
                Run your code to see a verdict.
              </div>
            ) : (
              <div className="flex flex-col gap-4">
                <div className="flex items-center gap-3">
                  <VerdictBadge verdict={latestSubmission.verdict || "CE"} large />
                  {latestSubmission.latency_ms != null && (
                    <span className="text-xs text-gray-500">{latestSubmission.latency_ms}ms</span>
                  )}
                </div>

                {latestSubmission.verdict === "WA" && (
                  <div className="flex flex-col gap-2 mt-2 text-xs">
                    <div className="bg-red-900/20 border border-red-900/40 p-3 rounded">
                      <div className="text-red-400 mb-1.5 font-bold uppercase tracking-wider text-[10px]">Expected</div>
                      <pre className="whitespace-pre-wrap break-all text-gray-300">{latestSubmission.expected_output}</pre>
                    </div>
                    <div className="bg-red-900/20 border border-red-900/40 p-3 rounded">
                      <div className="text-red-400 mb-1.5 font-bold uppercase tracking-wider text-[10px]">Actual</div>
                      <pre className="whitespace-pre-wrap break-all text-gray-300">{latestSubmission.actual_output}</pre>
                    </div>
                  </div>
                )}

                {latestSubmission.verdict !== "AC" && latestSubmission.verdict !== "WA" && (
                  <div className="bg-[#0f1115] border border-[#1e293b] p-3 rounded text-xs text-gray-300 whitespace-pre-wrap overflow-x-auto">
                    {latestSubmission.actual_output || "No output generated"}
                  </div>
                )}
              </div>
            )}
          </div>
        </div>

      </div>

      {/* Controls */}
      <div className="bg-[#14171d] border border-[#1e293b] rounded-md px-4 py-3 flex items-center gap-6">
        <button
          onClick={handleSubmit}
          className="flex items-center gap-2 bg-emerald-700 hover:bg-emerald-600 text-white px-5 py-2 rounded font-bold transition-colors text-sm"
        >
          {stressMode ? <Zap className="w-4 h-4" /> : <Play className="w-4 h-4" />}
          {stressMode ? "Run Stress Test" : "Run Code"}
        </button>

        <label className="flex items-center gap-2 text-sm text-gray-400 cursor-pointer select-none">
          <input
            type="checkbox"
            checked={stressMode}
            onChange={(e) => setStressMode(e.target.checked)}
            className="accent-emerald-500"
          />
          Stress Test Mode
        </label>

        {stressMode && (
          <div className="flex items-center gap-3">
            <span className="text-sm text-gray-400">
              Concurrent: <span className="text-white font-bold">{stressCount}</span>
            </span>
            <input
              type="range"
              min="1"
              max="50"
              value={stressCount}
              onChange={(e) => setStressCount(parseInt(e.target.value))}
              className="w-36 accent-emerald-500"
            />
          </div>
        )}
      </div>

      {/* Live Feed */}
      <div className="h-[170px] bg-[#14171d] border border-[#1e293b] rounded-md flex flex-col overflow-hidden">
        <div className="px-4 py-2 bg-[#1e293b]/60 border-b border-[#1e293b]">
          <span className="text-xs font-bold text-gray-300 uppercase tracking-widest">Live Feed</span>
        </div>
        <div className="flex-1 overflow-y-auto px-4 py-2 flex flex-col gap-1">
          {submissions.length === 0 ? (
            <div className="text-gray-600 text-xs text-center mt-4">Waiting for submissions...</div>
          ) : (
            submissions.map((sub, idx) => (
              <div key={idx} className="flex items-center gap-5 text-xs px-3 py-1.5 rounded bg-[#0f1115] border border-[#1e293b]">
                <span className="text-gray-700 w-20 truncate font-mono">{sub.id?.substring(0, 8) || "—"}</span>
                <VerdictBadge verdict={sub.verdict || "CE"} />
                <span className="text-gray-600 w-14 text-right tabular-nums">{sub.latency_ms}ms</span>
                <span className="text-gray-700 ml-auto tabular-nums">{new Date(sub.timestamp || 0).toLocaleTimeString()}</span>
              </div>
            ))
          )}
          <div ref={feedEndRef} />
        </div>
      </div>

    </div>
  );
}

function VerdictBadge({ verdict, large }: { verdict: string; large?: boolean }) {
  let color = "bg-gray-700/50 text-gray-400 border border-gray-700";
  if (verdict === "AC") color = "bg-emerald-500/15 text-emerald-400 border border-emerald-500/40";
  else if (verdict === "WA") color = "bg-red-500/15 text-red-400 border border-red-500/40";
  else if (verdict === "TLE") color = "bg-yellow-500/15 text-yellow-400 border border-yellow-500/40";
  else if (verdict === "MLE") color = "bg-orange-500/15 text-orange-400 border border-orange-500/40";
  else if (verdict === "RE" || verdict === "CE") color = "bg-orange-500/15 text-orange-400 border border-orange-500/40";

  return (
    <span className={`px-2 py-0.5 rounded font-bold ${large ? "text-base px-3 py-1" : "text-xs"} ${color}`}>
      {verdict}
    </span>
  );
}
