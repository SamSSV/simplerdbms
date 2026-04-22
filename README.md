# simplerdbms

`simplerdbms` is a toy DBMS project built to study and better understand the internals of relational databases as part of coursework at csosvita.com.

## Requirements

- Go 1.23.2 or newer

## Build

```bash
make build
```

## Run

Show available commands:

```bash
go run .
```

Build and run the binary:

```bash
./bin/simplerdbms
```

## Examples

Initialize a database named `app` under a custom data directory:

```bash
go run . --data-dir /tmp/simplerdbms --db app init
```

Show database metadata:

```bash
go run . --data-dir /tmp/simplerdbms --db app info
```

Show database metadata and tables:

```bash
go run . --data-dir /tmp/simplerdbms --db app info --tables
```

List all databases under the data directory:

```bash
go run . --data-dir /tmp/simplerdbms list
```

Create a table:

```bash
go run . --data-dir /tmp/simplerdbms --db app query \
  --sql 'CREATE TABLE users (id INT NOT NULL, name TEXT NULL, active BOOL NOT NULL);'
```

Create another table:

```bash
go run . --data-dir /tmp/simplerdbms --db app query \
  --sql 'CREATE TABLE orders (order_id INT NOT NULL, note TEXT NULL, paid BOOL NOT NULL);'
```

Show version:

```bash
go run . version
```

## Example data layout

After running `init` and creating a table, the data directory looks roughly like this:

```text
/tmp/simplerdbms/
└── app/
    ├── simplerdbms-meta.json
    ├── catalog.json
    └── tables/
        └── users/
            ├── heap.dat
            └── fsm.dat
```

## Notes

- `--db` is required for commands that operate on a specific database, such as `init`, `info`, and `query`.
- `query` currently supports `CREATE TABLE`.
- Each column definition must explicitly specify `NULL` or `NOT NULL`.

## Development

Run tests:

```bash
make test
```

Format code:

```bash
go fmt ./...
```
