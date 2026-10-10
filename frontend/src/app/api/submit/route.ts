import { NextResponse } from "next/server";

export async function POST(req: Request) {
  try {
    const body = await req.json();
    
    // Determine the number of submissions based on the mode
    const count = body.mode === "stress" ? body.count : 1;
    
    // Note: Since this is a proxy to the Go backend, we would normally loop 
    // here or pass the "stress" param to the Go backend. 
    // Assuming the Go backend doesn't handle stress natively, we loop it here:
    
    const promises = [];
    for (let i = 0; i < count; i++) {
      promises.push(
        fetch("http://localhost:8080/submissions", {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          // Adapt payload to what the Go backend expects
          body: JSON.stringify({
            language: body.language,
            code: body.code,
            test_case_file_key: "two-sum" // hardcoded for the demo problem
          }),
        }).then(res => res.json())
      );
    }

    const results = await Promise.all(promises);
    
    return NextResponse.json({ success: true, submissions: results });
  } catch (err) {
    console.error("Proxy error:", err);
    return NextResponse.json({ error: "Failed to submit" }, { status: 500 });
  }
}
