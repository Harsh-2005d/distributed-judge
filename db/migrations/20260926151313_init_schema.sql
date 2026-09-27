-- Create enum type "submission_status"
CREATE TYPE "submission_status" AS ENUM ('queued', 'running', 'completed', 'failed');
-- Create enum type "submission_verdict"
CREATE TYPE "submission_verdict" AS ENUM ('accepted', 'wrong_answer', 'time_limit_exceeded', 'memory_limit_exceeded', 'runtime_error', 'compilation_error', 'internal_error');
-- Create enum type "programming_language"
CREATE TYPE "programming_language" AS ENUM ('python', 'cpp');
-- Create "submissions" table
CREATE TABLE "submissions" (
  "id" uuid NOT NULL DEFAULT gen_random_uuid(),
  "user_id" uuid NOT NULL,
  "problem_id" uuid NULL,
  "language" "programming_language" NOT NULL,
  "source_code" text NOT NULL,
  "cpu_time_limit_ms" integer NOT NULL,
  "wall_time_limit_ms" integer NULL,
  "memory_limit_kb" integer NOT NULL,
  "stack_limit_kb" integer NULL,
  "max_processes" integer NULL,
  "max_file_size_kb" integer NULL,
  "test_case_file_key" text NOT NULL,
  "status" "submission_status" NOT NULL DEFAULT 'queued',
  "verdict" "submission_verdict" NULL,
  "stdout" text NULL,
  "stderr" text NULL,
  "compile_output" text NULL,
  "execution_time_ms" integer NULL,
  "memory_kb" integer NULL,
  "exit_code" integer NULL,
  "exit_signal" integer NULL,
  "queued_at" timestamptz NOT NULL DEFAULT now(),
  "started_at" timestamptz NULL,
  "finished_at" timestamptz NULL,
  "created_at" timestamptz NOT NULL DEFAULT now(),
  "updated_at" timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY ("id"),
  CONSTRAINT "submissions_cpu_time_limit_ms_check" CHECK (cpu_time_limit_ms > 0),
  CONSTRAINT "submissions_memory_limit_kb_check" CHECK (memory_limit_kb > 0),
  CONSTRAINT "submissions_wall_time_limit_ms_check" CHECK ((wall_time_limit_ms IS NULL) OR (wall_time_limit_ms > 0))
);
