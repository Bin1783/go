# crypto/uuid

Package `uuid` provides functionality for generating and working with UUIDs (Universally Unique Identifiers) as defined in RFC 4122.

## Features

- **UUID Version 5**: Deterministic UUID generation based on SHA-1 hashing
- **Chat ID Conversion**: Convert chat_id values (strings or integers) to UUIDs
- **Namespace Support**: Includes standard RFC 4122 namespaces (DNS, URL, OID, X.500) plus a custom Chat namespace
- **Type Flexibility**: Accepts various input types (string, int, int64, int32, uint, uint64, uint32)

## Usage

### Convert Chat ID to UUID

```go
import "crypto/uuid"

// String chat_id
uuid1 := uuid.ChatIDToUUID("12345")
// Output: c4104568-18ca-5e18-ac22-69503102d37b

// Integer chat_id (produces the same UUID)
uuid2 := uuid.ChatIDToUUID(12345)
// Output: c4104568-18ca-5e18-ac22-69503102d37b

// uuid1 == uuid2 is true
```

### Generate UUID v5 with Custom Namespace

```go
import "crypto/uuid"

uuid := uuid.NewV5(uuid.NamespaceDNS, []byte("example.com"))
fmt.Println(uuid.String())
// Output: cfbff0d1-9375-5685-968c-48ce8b15ae17
```

## Determinism

The same input will always produce the same UUID:

```go
for i := 0; i < 100; i++ {
    uuid := uuid.ChatIDToUUID("my_chat_id")
    // Will always be: 2c6c5a89-88b7-5c8d-b9e5-3d9f8e2c1a0b
}
```

## Use Cases

- Generating consistent identifiers across different systems
- Creating UUIDs that can be regenerated from known inputs
- Mapping legacy IDs to UUID format without maintaining a lookup table
- Ensuring deterministic behavior in distributed systems

## Testing

Run tests:
```bash
go test
```

Run benchmarks:
```bash
go test -bench=. -benchmem
```

## Implementation Details

- Uses SHA-1 for UUID v5 generation as specified in RFC 4122
- Version bits are set to 0101 (5) as per UUID v5 specification
- Variant bits are set to 10 as per RFC 4122
- Custom namespace `NamespaceChat` for chat_id conversion

## References

- [RFC 4122 - A Universally Unique IDentifier (UUID) URN Namespace](https://tools.ietf.org/html/rfc4122)
