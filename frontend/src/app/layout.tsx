import type { Metadata } from "next";
import "./globals.css";
import { WebSocketProvider } from "@/providers/WebSocketProvider";
import { MetricsBand } from "@/components/MetricsBand";
import { Navbar } from "@/components/Navbar";

export const metadata: Metadata = {
  title: "Distributed Judge Demo",
  description: "A distributed code execution engine demo",
};

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <html lang="en" className="dark">
      <body className="antialiased bg-[#0f1115] text-[#f8fafc] flex flex-col h-screen overflow-hidden font-mono">
        <WebSocketProvider>
          <MetricsBand />
          <Navbar />
          <main className="flex-1 overflow-hidden flex flex-col">
            {children}
          </main>
        </WebSocketProvider>
      </body>
    </html>
  );
}
