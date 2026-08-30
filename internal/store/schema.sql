CREATE EXTENSION IF NOT EXISTS "pgcrypto";


CREATE TYPE submission_status AS ENUM (
    'queued',
    'running',
    'completed',
    'failed'
);


CREATE TYPE submission_verdict AS ENUM (
    'accepted',
    'wrong_answer',
    'time_limit_exceeded',
    'memory_limit_exceeded',
    'runtime_error',
    'compilation_error',
    'internal_error'
);


CREATE TYPE programming_language AS ENUM (
    'python'
);


CREATE TABLE submissions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    user_id UUID NOT NULL,

    problem_id UUID,

    language programming_language NOT NULL,

    source_code TEXT NOT NULL,


    -- Execution limits
    cpu_time_limit_ms INTEGER NOT NULL,

    wall_time_limit_ms INTEGER,

    memory_limit_kb INTEGER NOT NULL,

    stack_limit_kb INTEGER,

    max_processes INTEGER,

    max_file_size_kb INTEGER,


    -- Immutable test-case snapshot
    test_case_file_key TEXT NOT NULL,


    -- State
    status submission_status NOT NULL DEFAULT 'queued',

    verdict submission_verdict,


    -- Results
    stdout TEXT,

    stderr TEXT,

    compile_output TEXT,

    execution_time_ms INTEGER,

    memory_kb INTEGER,

    exit_code INTEGER,

    exit_signal INTEGER,


    -- Lifecycle
    queued_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    started_at TIMESTAMPTZ,

    finished_at TIMESTAMPTZ,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),


    -- Constraints
    CHECK (cpu_time_limit_ms > 0),

    CHECK (memory_limit_kb > 0),

    CHECK (
        wall_time_limit_ms IS NULL
        OR wall_time_limit_ms > 0
    )
);