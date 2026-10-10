import Image from "next/image";

export default function ArchitecturePage() {
  return (
    <div className="flex-1 overflow-y-auto p-8 max-w-5xl mx-auto w-full flex flex-col items-center">
      <h1 className="text-2xl font-bold text-white mb-8">System Architecture</h1>
      
      <div className="w-full relative aspect-video bg-[#14171d] border border-[#1e293b] rounded-md overflow-hidden mb-8">
        {/* We use an unoptimized img tag or Next.js Image if we have the arch.gif */}
        {/* Assuming arch.gif is placed in public/arch.gif */}
        <img 
          src="/arch.gif" 
          alt="System Architecture Diagram" 
          className="w-full h-full object-contain"
        />
      </div>

      <p className="text-gray-300 leading-relaxed text-center max-w-3xl mb-12">
        The system employs a distributed microservice architecture designed for scale and isolation. 
        When a user submits code, the <strong className="text-white">API Gateway</strong> places the job onto a 
        <strong className="text-white"> Redis Queue</strong>. A fleet of <strong className="text-white">Worker</strong> 
        processes consume from this queue concurrently. Each worker spins up isolated <strong className="text-white">Docker containers</strong> 
        (or Isolate sandboxes) to securely execute the untrusted code against predefined test cases. The final 
        verdict is pushed back to the client via WebSockets in real time.
      </p>

      <a 
        href="https://github.com" 
        target="_blank" 
        rel="noopener noreferrer"
        className="px-6 py-3 bg-[#1e293b] hover:bg-[#334155] text-white rounded-md font-bold transition-colors inline-flex items-center gap-2 border border-[#334155]"
      >
        View Source on GitHub
      </a>
    </div>
  );
}
