# Gator

Gator is an RSS feed aggregator. It fetches RSS feeds, extracts their posts, and stores them in a PostgreSQL database so you can browse them later.

## Requirements

Before installing Gator, make sure you have:

1. [Go](https://go.dev/doc/install)
2. [PostgreSQL](https://www.postgresql.org/download/)
3. [Git](https://git-scm.com/downloads)
4. [Goose](https://github.com/pressly/goose) (database migration tool)

## Installation Guide

### 1. Install Gator

Install Gator using Go:

```bash
go install github.com/embeque/bootdev-gator@latest
```

Make sure your Go binary directory is included in your PATH.

### 2. Set up PostgreSQL

Open the PostgreSQL interactive shell:

```bash
sudo -u postgres psql
```

Run the following SQL commands:

```sql
CREATE DATABASE gator;
ALTER USER postgres PASSWORD 'postgres';
SELECT version();
```

Exit PostgreSQL:

```sql
\q
```

**Note:** The credentials above are example credentials. You can use your own PostgreSQL username, password, and database name.

### 3. Configure Gator

Create a `.gatorconfig.json` file in your home directory:

```bash
touch ~/.gatorconfig.json
```

Add the following configuration:

```json
{
  "db_url": "postgres://postgres:postgres@localhost:5432/gator?sslmode=disable"
}
```

If you used different PostgreSQL credentials, update the database URL accordingly.

### 4. Run Database Migrations

Gator requires database tables to be created before it can work.

Since `go install` only installs the executable and does not include the SQL migration files, you need to clone the repository to access them.

Clone the repository:

```bash
git clone https://github.com/embeque/bootdev-gator.git
cd bootdev-gator
```

Install Goose if you haven't already:

```bash
go install github.com/pressly/goose/v3/cmd/goose@latest
```

Run the migrations:

```bash
goose -dir sql/schema postgres \
  'postgres://postgres:postgres@localhost:5432/gator?sslmode=disable' up
```

You only need to run these migrations once when setting up a new database. Goose tracks which migrations have already been applied.

### 5. Rename the executalbe to 'gator'
```bash
mv "$(go env GOPATH)/bin/bootdev-gator" "$(go env GOPATH)/bin/gator"
```

### 6. Start Using Gator!

You can now use Gator from any directory:

```bash
gator
```

## Commands

### User Commands

- `gator register <name>` - Register a new user.
- `gator login <name>` - Log in as an existing user.
- `gator reset` - Delete all users (this also deletes associated feeds and follows).
- `gator users` - List all registered users.

### Feed Commands

- `gator addfeed <url>` - Add a new feed for the current user.
- `gator agg 1m` - Fetch posts from feeds periodically. Run this in a separate terminal. The duration specifies the interval between fetches.
- `gator feeds` - List all available feeds.

**Note:** Add some feeds before starting the aggregator.

### Follow Commands

- `gator follow <url>` - Follow a feed as the current user.
- `gator following` - List all feeds followed by the current user.
- `gator unfollow <url>` - Unfollow a feed.

### Post Commands

- `gator browse <limit>` - Browse recent posts from feeds followed by the current user. The limit is optional.

---

Thanks for reading! Enough documentation. Go run Gator!