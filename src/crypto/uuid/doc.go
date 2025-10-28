// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

/*
Package uuid provides functionality for generating and working with UUIDs
(Universally Unique Identifiers) as defined in RFC 4122.

# UUID Version 5

This package implements UUID version 5, which generates UUIDs based on SHA-1
hashing of a namespace identifier and a name. This approach ensures that the
same inputs always produce the same UUID, making it deterministic and suitable
for scenarios where reproducibility is required.

# Chat ID Conversion

The primary use case for this package is converting chat_id values to UUIDs:

	uuid := uuid.ChatIDToUUID("chat_12345")
	// Returns: c4104568-18ca-5e18-ac22-69503102d37b

The ChatIDToUUID function accepts various types including strings and integers,
and automatically converts them to a consistent string representation before
generating the UUID.

# Usage

To create a UUID v5 from a namespace and name:

	uuid := uuid.NewV5(uuid.NamespaceDNS, []byte("example.com"))
	fmt.Println(uuid.String())
	// Output: cfbff0d1-9375-5685-968c-48ce8b15ae17

To convert a chat_id to a UUID:

	uuid1 := uuid.ChatIDToUUID("12345")
	uuid2 := uuid.ChatIDToUUID(12345)
	// uuid1 and uuid2 will be identical

# Determinism

A key feature of this package is deterministic UUID generation. The same input
will always produce the same UUID:

	for i := 0; i < 100; i++ {
		uuid := uuid.ChatIDToUUID("my_chat_id")
		// Will always be the same value
	}

This makes it suitable for:
  - Generating consistent identifiers across different systems
  - Creating UUIDs that can be regenerated from known inputs
  - Mapping legacy IDs to UUID format without maintaining a lookup table
*/
package uuid
