import Link from "next/link";
import { Terminal } from "lucide-react";

export function Navbar() {
  return (
    <nav className="flex items-center justify-between px-6 py-4 bg-[#0f1115] border-b border-[#1e293b]">
      <div className="flex items-center gap-3">
        <Terminal className="w-6 h-6 text-emerald-500" />
        <span className="text-lg font-bold text-white tracking-tight">
          Distributed Judge
        </span>
      </div>
      <div className="flex items-center gap-6 text-sm font-mono text-gray-400">
        <Link href="/" className="hover:text-white transition-colors">
          Demo
        </Link>
        <Link href="/architecture" className="hover:text-white transition-colors">
          Architecture
        </Link>
      </div>
    </nav>
  );
}
