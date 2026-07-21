# Judge0 Architecture Analysis

## 1. High-Level Diagram

The Judge0 architecture is a classic decoupled worker-queue system built with Ruby on Rails, PostgreSQL, and Redis.

```mermaid
flowchart TD
    Client[Client Request] -->|HTTP POST| Web[Puma / Rails API Servers]
    Web -->|Store Submission| DB[(PostgreSQL)]
    Web -->|Enqueue Job| Redis[(Redis / Resque Queue)]
    Redis -->|Dequeue Job| Worker[Worker Nodes]
    Worker -->|Execute inside sandbox| Isolate[Isolate Sandbox]
    Worker -->|Update Results| DB
    Worker -->|HTTP PUT (Optional)| Client_Callback[Webhook Callback]
```

## 2. How are Requests Handled?

The `SubmissionsController` defines the lifecycle of a request:

1. **Validation & Rate Limiting**: The API server receives a request, verifies that the queue size hasn't exceeded the maximum allowed (`Resque.size > Config::MAX_QUEUE_SIZE`), and creates a `Submission` row in PostgreSQL.
2. **Asynchronous Mode (`wait=false`)**:
   - The server pushes a job containing the submission ID to a Redis queue using `IsolateJob.perform_later`.
   - The API immediately responds with a `201 Created` and a tracking `token`.
3. **Synchronous Mode (`wait=true`)**:
   - The server enqueues the job to Redis in the exact same way.
   - However, the web server thread deliberately *blocks* via an exponential backoff sleep loop, continuously querying the PostgreSQL database to check if the submission's status has changed from "waiting" to "finished".
   - Once finished (or a 600-second timeout occurs), the API responds with the final result.
4. **Execution**: A background worker pulls the job from Redis, initializes an `isolate` sandbox, compiles the code (if needed), runs it against input, and captures output, memory usage, and execution time.
5. **Callback**: Once complete, the worker updates the PostgreSQL database and fires a webhook to a `callback_url` if the user provided one.

## 3. How does the System Scale?

The architecture is highly modular and allows for independent scaling of each component:

* **Web Servers (API)**: Since they are completely stateless, you can scale them horizontally behind a Load Balancer (e.g., Nginx, HAProxy).
* **Workers**: The system is designed to execute untrusted code safely. You can horizontally scale by adding more Worker nodes running the Judge0 worker script. They just need connection details to the central Redis and PostgreSQL instances. Because code execution is CPU/Memory intensive, workers are typically spread across many beefy VMs.
* **Database & Queue**: Redis and PostgreSQL are the centralized state stores. They must be scaled vertically (more CPU/RAM) or via managed high-availability clusters to handle high throughput.

## 4. Architecture of the Queue

The queueing system is powered by **Resque** (and `resque-scheduler`), a popular Ruby library backed by **Redis**.

* Jobs are placed into a Redis list (the queue name is derived from the `JUDGE0_VERSION` environment variable).
* Workers are independent Ruby processes that continuously poll Redis for new jobs in a First-In-First-Out (FIFO) manner.
* Since Redis is an in-memory data store, enqueueing and dequeueing are extremely fast, serving as a reliable buffer between traffic spikes at the API layer and the computationally expensive worker layer.

## 5. Potential Failures and Documented Shortcomings

While robust, there are specific architectural patterns in Judge0 that could lead to failures under certain conditions:

1. **Web Server Thread Exhaustion (Denial of Service)**:
   - When users send `wait=true` requests, the Ruby web server thread enters a blocking `sleep()` loop, occasionally waking up to poll the database.
   - If a sudden spike of synchronous requests hits the server, or if the workers are running slowly, all available Puma web server threads will get tied up waiting. New incoming API requests will fail or timeout, taking down the API entirely.
2. **Database Polling Overhead**:
   - The synchronous wait loop checks the database constantly (`Submission.where(id: ...)`). This can artificially inflate read IOPS on the PostgreSQL database during high load.
3. **Sandbox Vulnerabilities**:
   - Judge0 uses `isolate` for sandboxing. While highly secure, there have been historical CVEs (e.g., CVE-2024-28185 exploiting symlinks inside the sandbox) allowing malicious code to perform sandbox escapes if the host node is not properly secured.
4. **Noisy Neighbor Problem**:
   - If a single worker node runs multiple heavy concurrent jobs, the processes might fight for CPU cache and memory bandwidth. This means the measured execution `time` for a submission could be artificially higher than if it ran in isolation, leading to unfair Time Limit Exceeded (TLE) errors in competitive programming contexts.
