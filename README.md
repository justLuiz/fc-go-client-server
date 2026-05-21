# Client-Server

A Go exercise with two programs: a server that fetches the USD-BRL exchange rate and persists it to SQLite, and a client that queries the server and saves the result to a file.

## Running

Start the server:

```bash
go run server.go
```

In another terminal, run the client:

```bash
go run client.go
```

Check the result:

```bash
cat cotacao.txt
```
