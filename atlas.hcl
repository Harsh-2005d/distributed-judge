env "local" {
  url = urlqueryset(getenv("DATABASE_URL"), "search_path", "public")

  dev = "docker://postgres/16/dev?search_path=public"

  src = "file://db/schema.sql"

  migration {
    dir = "file://db/migrations"
  }
}