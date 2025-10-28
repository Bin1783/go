// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package uuid provides functionality for generating and working with UUIDs
// as defined in RFC 4122.
package uuid

import (
    "crypto/sha1"
    "encoding/hex"
    "fmt"
    "strconv"
)

// UUID represents a UUID as a 16-byte array.
type UUID [16]byte

// String returns the string representation of the UUID in the format
// "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx".
func (u UUID) String() string {
    buf := make([]byte, 36)
    encodeHex(buf, u)
    return string(buf)
}

func encodeHex(dst []byte, uuid UUID) {
    hex.Encode(dst, uuid[:4])
    dst[8] = '-'
    hex.Encode(dst[9:13], uuid[4:6])
    dst[13] = '-'
    hex.Encode(dst[14:18], uuid[6:8])
    dst[18] = '-'
    hex.Encode(dst[19:23], uuid[8:10])
    dst[23] = '-'
    hex.Encode(dst[24:], uuid[10:])
}

// Predefined namespace UUIDs for use with NewV5.
var (
    NamespaceDNS  = UUID{0x6b, 0xa7, 0xb8, 0x10, 0x9d, 0xad, 0x11, 0xd1, 0x80, 0xb4, 0x00, 0xc0, 0x4f, 0xd4, 0x30, 0xc8}
    NamespaceURL  = UUID{0x6b, 0xa7, 0xb8, 0x11, 0x9d, 0xad, 0x11, 0xd1, 0x80, 0xb4, 0x00, 0xc0, 0x4f, 0xd4, 0x30, 0xc8}
    NamespaceOID  = UUID{0x6b, 0xa7, 0xb8, 0x12, 0x9d, 0xad, 0x11, 0xd1, 0x80, 0xb4, 0x00, 0xc0, 0x4f, 0xd4, 0x30, 0xc8}
    NamespaceX500 = UUID{0x6b, 0xa7, 0xb8, 0x14, 0x9d, 0xad, 0x11, 0xd1, 0x80, 0xb4, 0x00, 0xc0, 0x4f, 0xd4, 0x30, 0xc8}
    
    // NamespaceChat is a custom namespace for chat_id to UUID conversion.
    NamespaceChat = UUID{0x6b, 0xa7, 0xb8, 0x15, 0x9d, 0xad, 0x11, 0xd1, 0x80, 0xb4, 0x00, 0xc0, 0x4f, 0xd4, 0x30, 0xc8}
)

// NewV5 generates a version 5 UUID based on the SHA-1 hash of a namespace UUID
// and a name. This function is deterministic: the same namespace and name will
// always produce the same UUID.
//
// The namespace parameter should be one of the predefined namespace UUIDs or
// a custom UUID. The name parameter is the data to be hashed.
func NewV5(namespace UUID, name []byte) UUID {
    h := sha1.New()
    h.Write(namespace[:])
    h.Write(name)
    sum := h.Sum(nil)

    var uuid UUID
    copy(uuid[:], sum[:16])

    uuid[6] = (uuid[6] & 0x0f) | 0x50
    uuid[8] = (uuid[8] & 0x3f) | 0x80

    return uuid
}

// ChatIDToUUID converts a chat_id to a deterministic UUID using UUID version 5.
// The chat_id can be provided as either a string or an int64.
//
// This function guarantees that:
//   - The same chat_id will always produce the same UUID
//   - Different chat_ids will produce different UUIDs
//   - The output is a valid UUID v5 string
//
// Example:
//
//    uuid1 := uuid.ChatIDToUUID("12345")
//    uuid2 := uuid.ChatIDToUUID(12345)
func ChatIDToUUID(chatID interface{}) string {
    var name string
    switch v := chatID.(type) {
    case string:
        name = v
    case int:
        name = strconv.Itoa(v)
    case int64:
        name = strconv.FormatInt(v, 10)
    case int32:
        name = strconv.FormatInt(int64(v), 10)
    case uint:
        name = strconv.FormatUint(uint64(v), 10)
    case uint64:
        name = strconv.FormatUint(v, 10)
    case uint32:
        name = strconv.FormatUint(uint64(v), 10)
    default:
        name = fmt.Sprintf("%v", chatID)
    }

    uuid := NewV5(NamespaceChat, []byte(name))
    return uuid.String()
}
