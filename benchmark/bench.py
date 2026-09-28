#!/usr/bin/env python3

import argparse
import concurrent.futures
import os
import statistics
import time
from collections import Counter

import requests


PYTHON_CODE = "a=0\nfor i in range(10**8):\n    a+=1\nprint(a)"

TERMINAL_VERDICTS = {
    "accepted",
    "wrong_answer",
    "time_limit_exceeded",
    "memory_limit_exceeded",
    "runtime_error",
    "compile_error",
    "internal_error",
}


def percentile(values, p):
    if not values:
        return 0.0

    values = sorted(values)
    k = (len(values) - 1) * p
    f = int(k)
    c = min(f + 1, len(values) - 1)

    if f == c:
        return values[f]

    return values[f] + (values[c] - values[f]) * (k - f)


def submit_one(session, base_url, token, payload):
    start = time.monotonic()

    try:
        r = session.post(
            f"{base_url}/submissions",
            json=payload,
            headers={"Authorization": f"Bearer {token}"},
            timeout=10,
        )

        r.raise_for_status()

        data = r.json()
        submission_id = data["id"]

        return {
            "id": submission_id,
            "submitted_at": start,
            "http_error": None,
        }

    except Exception as e:
        return {
            "id": None,
            "submitted_at": start,
            "http_error": str(e),
        }


def poll_submission(session, base_url, token, submission):
    submission_id = submission["id"]

    while True:
        try:
            r = session.get(
                f"{base_url}/submissions/{submission_id}",
                headers={"Authorization": f"Bearer {token}"},
                timeout=10,
            )
            r.raise_for_status()

            data = r.json()

            status = str(data.get("status", "")).lower()
            verdict = str(data.get("verdict", "")).lower()

            # Your API may expose either status=completed
            # or a terminal verdict directly.
            if status == "completed" or verdict in TERMINAL_VERDICTS:
                finished_at = time.monotonic()

                return {
                    "id": submission_id,
                    "submitted_at": submission["submitted_at"],
                    "finished_at": finished_at,
                    "tat": finished_at - submission["submitted_at"],
                    "status": status,
                    "verdict": verdict or status,
                    "http_error": None,
                }

        except Exception as e:
            return {
                "id": submission_id,
                "submitted_at": submission["submitted_at"],
                "finished_at": time.monotonic(),
                "tat": None,
                "status": "poll_error",
                "verdict": "poll_error",
                "http_error": str(e),
            }

        time.sleep(0.25)


def main():
    parser = argparse.ArgumentParser()

    parser.add_argument(
        "--base-url",
        default="http://localhost:8080",
    )

    parser.add_argument(
        "--token",
        default="eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJjbGllbnRfaWQiOiJ0ZXN0LWlkIiwiZXhwIjoxNzkwNjAxMzM1fQ.wjVGDcLcaiBigF53eP4HOBksWU9rEpe41F_ruqvzXbg",
        help="JWT token; defaults to TOKEN env var",
    )

    parser.add_argument(
        "--jobs",
        type=int,
        default=100,
    )

    parser.add_argument(
        "--submit-workers",
        type=int,
        default=30,
        help="How many HTTP clients submit jobs concurrently",
    )

    parser.add_argument(
        "--poll-workers",
        type=int,
        default=20,
    )

    parser.add_argument(
        "--test-case-key",
        default="testcases/123",
    )

    parser.add_argument(
        "--time-limit-ms",
        type=int,
        default=10000,
    )

    parser.add_argument(
        "--memory-limit-kb",
        type=int,
        default=262144,
    )

    args = parser.parse_args()

    payload = {
        "user_id":"eac3f9b6-e136-4391-9bca-f53ba46aff5d",
        "language": "python",
        "code": PYTHON_CODE,
        "time_limit_ms": args.time_limit_ms,
        "memory_limit_kb": args.memory_limit_kb,
        "test_case_file_key": args.test_case_key,
    }

    # ---------------------------------------------------------
    # 1. SUBMIT BURST
    # ---------------------------------------------------------

    print(f"Submitting {args.jobs} jobs...")
    benchmark_start = time.monotonic()

    submitted = []
    submission_http_failures = 0

    # Separate sessions because requests.Session is not intended
    # to be shared concurrently.
    def submit_task(_):
        session = requests.Session()
        return submit_one(
            session,
            args.base_url,
            args.token,
            payload,
        )

    with concurrent.futures.ThreadPoolExecutor(
        max_workers=args.submit_workers
    ) as executor:
        results = list(executor.map(submit_task, range(args.jobs)))

    for result in results:
        if result["id"] is None:
            submission_http_failures += 1
        else:
            submitted.append(result)

    print(f"Submitted successfully: {len(submitted)}/{args.jobs}")
    print(f"Submission HTTP failures: {submission_http_failures}")

    if not submitted:
        raise SystemExit("No submissions were accepted by the API.")

    # ---------------------------------------------------------
    # 2. POLL UNTIL COMPLETE
    # ---------------------------------------------------------

    print("Waiting for jobs to complete...")

    def poll_task(submission):
        session = requests.Session()
        return poll_submission(
            session,
            args.base_url,
            args.token,
            submission,
        )

    with concurrent.futures.ThreadPoolExecutor(
        max_workers=args.poll_workers
    ) as executor:
        completed = list(executor.map(poll_task, submitted))

    benchmark_end = time.monotonic()
    total_duration = benchmark_end - benchmark_start

    # ---------------------------------------------------------
    # 3. METRICS
    # ---------------------------------------------------------

    verdicts = Counter()
    tats = []

    poll_failures = 0

    for result in completed:
        verdict = result["verdict"]
        verdicts[verdict] += 1

        if result["tat"] is not None:
            tats.append(result["tat"])

        if result["http_error"] is not None:
            poll_failures += 1

    successful_completion = len(tats)

    throughput = (
        successful_completion / total_duration
        if total_duration > 0
        else 0
    )

    print()
    print("=" * 60)
    print("BENCHMARK RESULTS")
    print("=" * 60)

    print(f"Total jobs requested:       {args.jobs}")
    print(f"Jobs submitted:             {len(submitted)}")
    print(f"Jobs completed:             {successful_completion}")
    print(f"Submission HTTP failures:   {submission_http_failures}")
    print(f"Polling failures:            {poll_failures}")

    print()
    print(f"Total benchmark time:       {total_duration:.3f}s")
    print(f"Throughput:                  {throughput:.3f} jobs/sec")

    if tats:
        print()
        print(f"TAT min:                    {min(tats):.3f}s")
        print(f"TAT avg:                    {statistics.mean(tats):.3f}s")
        print(f"TAT p50:                    {percentile(tats, 0.50):.3f}s")
        print(f"TAT p95:                    {percentile(tats, 0.95):.3f}s")
        print(f"TAT p99:                    {percentile(tats, 0.99):.3f}s")
        print(f"TAT max:                    {max(tats):.3f}s")

    print()
    print("VERDICTS")
    print("-" * 60)

    for verdict, count in sorted(verdicts.items()):
        print(f"{verdict:25s} {count}")

    internal_errors = verdicts.get("internal_error", 0)

    print()
    print(f"System internal failures:   {internal_errors}")
    print(
        f"System failure rate:        "
        f"{internal_errors / len(submitted):.2%}"
    )

    print("=" * 60)


if __name__ == "__main__":
    main()