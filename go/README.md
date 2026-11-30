# calculator (Go)

A small HTTP calculator service.

    go run .                 # listens on 127.0.0.1:8080 (ADDR to change)
    go test ./...

| Endpoint | What it does |
|---|---|
| `GET /eval?expr=(1+2)*3` | Evaluates an arithmetic expression; the `formatted` field follows `Accept-Language`, and `receipt` is an HS256 JWT of the result signed with `RECEIPT_KEY` (a random key when unset). |
| `POST /batch` | YAML body `expressions: [...]`; evaluates each one. |
| `POST /formula` | JSON body `{"formula": "price * qty", "vars": {...}}`; evaluates a formula with variables. |
| `GET /history.pb` | Past `/eval` and `/batch` results as a protobuf `google.protobuf.ListValue`. |
