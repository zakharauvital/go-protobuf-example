# go-protobuf-example

A local Protocol Buffers example in Go: a `.proto` schema, code generation, binary and JSON serialization, writing a message to a file and reading it back.

No global `protoc`, plugin or linter installation is required: `buf`, `protoc-gen-go` and `shadow` are pinned as Go tools in a separate `tools/go.mod` module and run via `go tool`.

## Layout

```
proto/user/v1/user.proto   schema: enum, nested message, repeated, map, optional, oneof, Timestamp
gen/user/v1/user.pb.go     generated code (committed)
internal/userfile          write/read User in protobuf binary format
cmd/example                demo: write -> read -> compare binary and JSON sizes
buf.yaml, buf.gen.yaml     buf configuration
tools/go.mod               pinned buf, protoc-gen-go and shadow versions
```

## Commands

Run `make` to list all targets.

| Command         | Description                                                   |
|-----------------|---------------------------------------------------------------|
| `make tools`    | download buf, protoc-gen-go and shadow                        |
| `make generate` | regenerate `gen/` from `proto/`                               |
| `make lint`     | lint the schema with buf                                      |
| `make format`   | format proto files                                            |
| `make breaking` | check schema backward compatibility against `master`          |
| `make fmt`      | format Go code                                                |
| `make vet`      | run go vet                                                    |
| `make shadow`   | detect shadowed variables                                     |
| `make test`     | run tests                                                     |
| `make run`      | run the demo                                                  |
| `make check`    | lint + generate + vet + shadow + test, fail if `gen/` is stale |
| `make clean`    | remove generated code                                         |

## What `make run` does

`make run` executes `go run ./cmd/example`, which walks through the full protobuf round trip:

1. **Builds a `User` message**, a regular Go struct generated from `proto/user/v1/user.proto`.
2. **Writes it to a file** in a temp directory via `userfile.Write`: `proto.Marshal` turns the struct into bytes, which are saved to `user.bin`.
3. **Reads the file back** via `userfile.Read`: the bytes are loaded and `proto.Unmarshal` rebuilds the struct.
4. **Prints the result** and removes the temp directory.

### Output explained

```
restored equals original: true
```

The message read from the file is identical to the original, so nothing was lost during serialization.

```
binary size: 107 bytes, json size: 253 bytes
```

The same data takes about 2.5 times less space in protobuf binary format than in JSON. The exact JSON size may vary slightly between runs: `protojson` intentionally randomizes whitespace so that nobody relies on its byte-exact output.

```
binary file user.bin:
00000000  08 2a 12 04 49 76 61 6e  1a 10 69 76 61 6e 40 65  |.*..Ivan..ivan@e|
00000010  78 61 6d 70 6c 65 2e 63  6f 6d 20 02 2a 03 76 69  |xample.com .*.vi|
00000020  70 2a 04 62 65 74 61 32  0a 0a 04 6c 61 6e 67 12  |p*.beta2...lang.|
00000030  02 72 75 3a 18 0a 05 4d  69 6e 73 6b 12 0f 4e 65  |.ru:...Minsk..Ne|
00000040  7a 61 76 69 73 69 6d 6f  73 74 69 20 31 42 06 08  |zavisimosti 1B..|
00000050  b2 c4 ac d8 06 4a 0d 2b  33 37 35 32 39 31 32 33  |.....J.+37529123|
00000060  34 35 36 37 52 05 40 69  76 61 6e                 |4567R.@ivan|
```

#### How to read the dump

This is the raw content of `user.bin` (107 bytes), printed like `hexdump -C`:

```
00000000  08 2a 12 04 49 76 61 6e  1a 10 69 76 61 6e 40 65  |.*..Ivan..ivan@e|
└ offset  └──────────────── 16 bytes in hex ───────────────┘  └ same bytes as text ┘
```

- **Left**: the offset of the first byte in the line, in hex: `00000010` = 16, `00000020` = 32, and so on. The last line starts at `0x60` = 96 and holds 11 bytes, so the file is 107 bytes long.
- **Middle**: the bytes themselves, two hex digits per byte.
- **Right**: the same bytes as ASCII; non-printable bytes are shown as `.`.

#### How a field is encoded

Every field is written as a **tag** followed by a **value**. The tag packs two numbers:

```
tag = (field number << 3) | wire type
```

Two wire types appear in this file:

- `0` (varint): a number, the value follows the tag directly;
- `2` (length-delimited): a string or a nested message, the tag is followed by the length and then by that many bytes.

For example, `12` is `0001 0010` in binary: the last 3 bits `010` are wire type 2, the remaining bits `00010` are field 2, which is `name`.

#### Field by field

| Bytes                                       | Tag: field, wire type         | Value                       |
|---------------------------------------------|-------------------------------|-----------------------------|
| `08` `2a`                                   | 1 `id`, varint                | `0x2a` = **42**             |
| `12` `04` `49 76 61 6e`                     | 2 `name`, length 4            | **"Ivan"**                  |
| `1a` `10` `69 76 ... 6d`                    | 3 `email`, length 16          | **"ivan@example.com"**      |
| `20` `02`                                   | 4 `role`, varint              | 2 = **`ROLE_ADMIN`**        |
| `2a` `03` `76 69 70`                        | 5 `tags`, length 3            | **"vip"**                   |
| `2a` `04` `62 65 74 61`                     | 5 `tags`, length 4            | **"beta"**                  |
| `32` `0a` `0a 04 6c 61 6e 67 12 02 72 75`   | 6 `attributes`, length 10     | nested message, see below   |
| `3a` `18` `0a 05 4d ... 12 0f 4e ... 31`    | 7 `address`, length 24        | nested message, see below   |
| `42` `06` `08 b2 c4 ac d8 06`               | 8 `created_at`, length 6      | nested message, see below   |
| `4a` `0d` `2b 33 ... 37`                    | 9 `phone`, length 13          | **"+375291234567"**         |
| `52` `05` `40 69 76 61 6e`                  | 10 `telegram`, length 5       | **"@ivan"**                 |

A repeated field such as `tags` is simply the same tag written once per element.

#### Nested messages

Nested messages use exactly the same format inside: tags, lengths and values.

`attributes` (`map<string, string>`): each key/value pair is stored as a small message with two fields:

```
0a 04 6c 61 6e 67    field 1 (key),   "lang"
12 02 72 75          field 2 (value), "ru"
```

`address` (24 bytes = 2 + 5 + 2 + 15):

```
0a 05 4d 69 6e 73 6b          field 1 (city),   "Minsk"
12 0f 4e 65 7a ... 20 31      field 2 (street), "Nezavisimosti 1"
```

`created_at` (`google.protobuf.Timestamp`):

```
08 b2 c4 ac d8 06    field 1 (seconds), varint
```

#### How a varint is decoded

The number 42 fits into a single byte, larger numbers take several. Each byte carries 7 bits of data, and its most significant bit means "another byte follows". Groups go from the least significant to the most significant:

```
b2 -> 1|0110010 -> 50          continue
c4 -> 1|1000100 -> 68 x 2^7    continue
ac -> 1|0101100 -> 44 x 2^14   continue
d8 -> 1|1011000 -> 88 x 2^21   continue
06 -> 0|0000110 -> 6  x 2^28   stop
                 = 1795891762 seconds since 1970 = 2026-11-28 18:49:22 UTC
```

These bytes change on every run because the demo uses the current time.

#### What the ASCII column shows

- **Strings are stored as is**: `Ivan`, `ivan@example.com`, `Minsk`. Protobuf does not encode or encrypt them.
- **The odd characters between strings are tags** that happen to be printable: `*` = `0x2a` (field 5, `tags`), space = `0x20` (field 4, `role`), `2` = `0x32`, `:` = `0x3a`, `B` = `0x42`, `J` = `0x4a`, `R` = `0x52`.
- **The same byte can mean different things.** `2a` is the value 42 in the second byte of the file, but the tag of field 5 before `vip` and `beta`. Only the position tells them apart, so the file is always read sequentially from the start.

#### What is not in the file

- **Field names.** Only the field numbers from the `.proto` file (`= 1`, `= 2`, ...) are stored. That is why the binary is compact, and also why field numbers must never be changed or reused: existing data would be decoded incorrectly.
- **Default values.** `skype` is not set because `telegram` is the chosen variant of the `oneof`, and the nanoseconds of `created_at` are 0. Zero values are not written at all; a missing field is read back as its default value.

#### JSON

```json
{
  "id": "42",
  "role": "ROLE_ADMIN",
  "createdAt": "2026-11-28T18:26:30Z",
  "telegram": "@ivan"
}
```

The same message encoded as JSON with `protojson`, useful for debugging and HTTP APIs. Note the mapping rules:

- `int64` is encoded as a string (`"42"`) because JavaScript loses precision on large numbers;
- enums are encoded by name, not by number;
- `Timestamp` is encoded as an RFC 3339 date;
- field names are converted to lowerCamelCase: `created_at` becomes `createdAt`.

#### oneof

```
contact: *userv1.User_Telegram
```

Shows which variant of `oneof contact` is set. Only one of `telegram` and `skype` can be set at a time, and the Go type tells you which one.

## Changing the schema

1. Edit `proto/user/v1/user.proto`.
2. Run `make lint breaking`: never remove or reuse field numbers and never change field types.
3. Run `make generate test`.
